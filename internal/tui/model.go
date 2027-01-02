package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/helvinho/clearpath/internal/fsnav"
	"github.com/helvinho/clearpath/internal/i18n"
	"github.com/helvinho/clearpath/internal/search"
	"github.com/helvinho/clearpath/internal/store"
	"github.com/helvinho/clearpath/internal/term"
)

const (
	maxSearchResults = 50
	maxTreeFiles     = 8
	maxPlacesRecents = 10
)

// Tab selects the active screen.
type Tab int

const (
	TabBrowse Tab = iota // folder tree
	TabPlaces            // favorites, recents and shortcuts
)

// ItemKind identifies what a row represents.
type ItemKind int

const (
	ItemRoot ItemKind = iota
	ItemFolder
	ItemDrive
	ItemShortcut
	ItemFavorite
	ItemRecent

	// Rows below are informative only: the cursor skips them.
	ItemContext // ancestor of a search match
	ItemFile
	ItemHeading
)

// ListItem represents one row of the screen.
type ListItem struct {
	Kind     ItemKind
	Label    string
	Sublabel string // parent location, shown dimmed on flat lists
	Path     string
	Guides   string // tree branches drawn before the label
	Open     bool
	Favorite bool
}

// Selectable reports whether the cursor can stop on the row.
func (it ListItem) Selectable() bool {
	return it.Kind < ItemContext
}

// Options configures a Clear Path TUI session.
type Options struct {
	StartDir     string
	InitialQuery string
	LangOverride string
	Store        *store.Store
	NoColor      bool
	Width        int
	Height       int
	Drives       []string // optional override (used in tests)
	HomeDir      string   // optional override (used in tests)
}

type dirListing struct {
	entries []fsnav.DirEntry
	err     error
}

type fileListing struct {
	names []string
	total int
}

// Model holds all state for the Elm-style Clear Path TUI.
type Model struct {
	Store     *store.Store
	Msg       i18n.Messages
	HomeDir   string
	NoColor   bool
	Width     int
	Height    int
	Root      string // folder at the top of the tree
	Tab       Tab
	Query     string
	ShowDrive bool
	ShowHelp  bool
	Drives    []string

	Shortcuts []fsnav.Shortcut
	Items     []ListItem
	Cursor    int
	Scroll    int

	Toast string

	Done       bool
	Confirmed  bool
	Canceled   bool
	ResultPath string

	open         map[string]bool
	dirCache     map[string]dirListing
	fileCache    map[string]fileListing
	subdirsCache map[string]bool
	matchCount   int

	deepIndex       []fsnav.DirEntry
	deepIndexed     bool
	deepIndexRoot   string
	deepIndexHidden bool
	indexCachePath  string
	saveErr         error
}

// NewModel initializes a Model ready to render and handle KeyEvents.
func NewModel(opts Options) *Model {
	st := opts.Store
	if st == nil {
		st, _ = store.NewDefault()
		if st != nil {
			_ = st.Load()
		} else {
			st = store.New(os.TempDir())
		}
	}
	lang := st.State.Language
	if opts.LangOverride != "" {
		lang = i18n.NormalizeLang(opts.LangOverride)
	}

	home := opts.HomeDir
	if home == "" {
		home, _ = os.UserHomeDir()
	}

	startDir := opts.StartDir
	if startDir == "" {
		wd, err := os.Getwd()
		if err == nil {
			startDir = wd
		} else if home != "" {
			startDir = home
		} else {
			startDir = string(filepath.Separator)
		}
	}
	if abs, err := filepath.Abs(startDir); err == nil {
		startDir = abs
	}

	width := opts.Width
	if width <= 0 {
		width = 80
	}
	height := opts.Height
	if height <= 0 {
		height = 24
	}

	drives := opts.Drives
	if drives == nil {
		drives = fsnav.ListDrives()
	}

	m := &Model{
		Store:          st,
		Msg:            i18n.Get(lang),
		HomeDir:        home,
		NoColor:        opts.NoColor,
		Width:          width,
		Height:         height,
		Root:           filepath.Clean(startDir),
		Query:          strings.TrimSpace(opts.InitialQuery),
		Drives:         drives,
		open:           make(map[string]bool),
		indexCachePath: filepath.Join(st.Dir(), "index-cache.json"),
	}
	m.clearDirCaches()
	m.refreshShortcuts()
	// The cursor starts on the current folder, so a stray Enter never moves
	// the user somewhere they did not pick.
	m.rebuild("")
	return m
}

func (m *Model) clearDirCaches() {
	m.dirCache = make(map[string]dirListing)
	m.fileCache = make(map[string]fileListing)
	m.subdirsCache = make(map[string]bool)
}

func (m *Model) refreshShortcuts() {
	if m.HomeDir != "" {
		m.Shortcuts = fsnav.SystemShortcutsForHome(m.HomeDir, m.Msg.LangCode)
	} else {
		m.Shortcuts = fsnav.SystemShortcuts(m.Msg.LangCode)
	}
}

func (m *Model) listDir(path string) dirListing {
	key := pathKey(path)
	if cached, ok := m.dirCache[key]; ok {
		return cached
	}
	entries, err := fsnav.ListDirs(path, m.Store.State.ShowHidden)
	l := dirListing{entries: entries, err: err}
	m.dirCache[key] = l
	return l
}

func (m *Model) listFiles(path string) fileListing {
	key := pathKey(path)
	if cached, ok := m.fileCache[key]; ok {
		return cached
	}
	names, total, _ := fsnav.ListFiles(path, m.Store.State.ShowHidden, maxTreeFiles)
	l := fileListing{names: names, total: total}
	m.fileCache[key] = l
	return l
}

// hasSubdirs is only asked about rows that are on screen, which keeps startup
// fast in folders with many children.
func (m *Model) hasSubdirs(path string) bool {
	key := pathKey(path)
	if l, ok := m.dirCache[key]; ok {
		return len(l.entries) > 0
	}
	if has, ok := m.subdirsCache[key]; ok {
		return has
	}
	has := fsnav.MayHaveSubdirs(path, m.HomeDir, m.Store.State.ShowHidden)
	m.subdirsCache[key] = has
	return has
}

func (m *Model) searching() bool {
	return strings.TrimSpace(m.Query) != ""
}

// rebuild recomputes the visible rows. The cursor goes to selectPath when that
// folder is listed, and otherwise to the first row it can stop on.
func (m *Model) rebuild(selectPath string) {
	m.Cursor = 0
	m.Scroll = 0
	switch {
	case m.searching():
		var best string
		m.Items, best = m.buildSearchItems(strings.TrimSpace(m.Query))
		if selectPath == "" {
			selectPath = best
		}
	case m.ShowDrive:
		m.Items = m.buildDriveItems()
	case m.Tab == TabPlaces:
		m.Items = m.buildPlacesItems()
	default:
		m.Items = m.buildTreeItems()
	}
	if selectPath == "" || !m.selectPath(selectPath) {
		m.Cursor = m.nearestSelectable(0, 1)
	}
	m.ensureCursorVisible()
}

func (m *Model) selectPath(path string) bool {
	for i, item := range m.Items {
		if item.Selectable() && samePath(item.Path, path) {
			m.Cursor = i
			m.ensureCursorVisible()
			return true
		}
	}
	return false
}

// selectPathOrAncestor keeps the user's place when the selected folder itself
// is no longer listed (for example after hiding hidden folders).
func (m *Model) selectPathOrAncestor(path string) {
	for path != "" {
		if m.selectPath(path) {
			return
		}
		parent, ok := fsnav.ParentDir(path)
		if !ok {
			return
		}
		path = parent
	}
}

// nearestSelectable returns the first selectable row from i in direction dir,
// falling back to the opposite direction.
func (m *Model) nearestSelectable(i, dir int) int {
	if len(m.Items) == 0 {
		return 0
	}
	i = min(max(i, 0), len(m.Items)-1)
	for _, step := range []int{dir, -dir} {
		for j := i; j >= 0 && j < len(m.Items); j += step {
			if m.Items[j].Selectable() {
				return j
			}
		}
	}
	return i
}

func (m *Model) folderLabel(path string) string {
	if m.HomeDir != "" && samePath(path, m.HomeDir) {
		return "~"
	}
	return fsnav.BaseName(path)
}

// parentLocation returns where a folder lives, to tell apart equal names.
func (m *Model) parentLocation(path string) string {
	parent, ok := fsnav.ParentDir(path)
	if !ok {
		return ""
	}
	return fsnav.DisplayPath(parent, m.HomeDir)
}

func branch(last bool) (own, children string) {
	if last {
		return "└─ ", "   "
	}
	return "├─ ", "│  "
}

func (m *Model) buildTreeItems() []ListItem {
	items := []ListItem{{
		Kind:     ItemRoot,
		Label:    m.folderLabel(m.Root),
		Path:     m.Root,
		Open:     true,
		Favorite: m.Store.IsFavorite(m.Root),
	}}

	var walk func(dir, guides string)
	walk = func(dir, guides string) {
		entries := m.listDir(dir).entries
		var files fileListing
		if m.Store.State.ShowFiles {
			files = m.listFiles(dir)
		}
		hiddenFiles := files.total - len(files.names)
		total := len(entries) + len(files.names)
		if hiddenFiles > 0 {
			total++
		}

		row := 0
		for _, e := range entries {
			row++
			own, children := branch(row == total)
			isOpen := m.open[pathKey(e.Path)]
			items = append(items, ListItem{
				Kind:     ItemFolder,
				Label:    e.Name,
				Path:     e.Path,
				Guides:   guides + own,
				Open:     isOpen,
				Favorite: m.Store.IsFavorite(e.Path),
			})
			if isOpen {
				walk(e.Path, guides+children)
			}
		}
		for _, name := range files.names {
			row++
			own, _ := branch(row == total)
			items = append(items, ListItem{Kind: ItemFile, Label: name, Guides: guides + own})
		}
		if hiddenFiles > 0 {
			label := m.Msg.MoreFilesOne
			if hiddenFiles > 1 {
				label = fmt.Sprintf(m.Msg.MoreFiles, hiddenFiles)
			}
			own, _ := branch(true)
			items = append(items, ListItem{Kind: ItemFile, Label: label, Guides: guides + own})
		}
	}
	walk(m.Root, "")
	return items
}

func (m *Model) buildDriveItems() []ListItem {
	items := []ListItem{{Kind: ItemHeading, Label: m.Msg.DrivesHeader}}
	for _, drive := range m.Drives {
		items = append(items, ListItem{
			Kind:     ItemDrive,
			Label:    drive,
			Path:     drive,
			Favorite: m.Store.IsFavorite(drive),
		})
	}
	return items
}

func (m *Model) buildPlacesItems() []ListItem {
	seen := make(map[string]bool)
	var items []ListItem
	addGroup := func(title string, group []ListItem) {
		if len(group) == 0 {
			return
		}
		items = append(items, ListItem{Kind: ItemHeading, Label: title})
		items = append(items, group...)
	}

	var favorites, recents, shortcuts []ListItem
	for _, fav := range m.Store.State.Favorites {
		if seen[pathKey(fav)] {
			continue
		}
		seen[pathKey(fav)] = true
		favorites = append(favorites, ListItem{
			Kind:     ItemFavorite,
			Label:    m.folderLabel(fav),
			Sublabel: m.parentLocation(fav),
			Path:     fav,
			Favorite: true,
		})
	}
	for _, sc := range m.Shortcuts {
		if seen[pathKey(sc.Path)] {
			continue
		}
		seen[pathKey(sc.Path)] = true
		shortcuts = append(shortcuts, ListItem{
			Kind:     ItemShortcut,
			Label:    sc.Name,
			Sublabel: fsnav.DisplayPath(sc.Path, m.HomeDir),
			Path:     sc.Path,
		})
	}
	for _, rec := range m.Store.State.Recents {
		if len(recents) >= maxPlacesRecents {
			break
		}
		if seen[pathKey(rec.Path)] {
			continue
		}
		seen[pathKey(rec.Path)] = true
		recents = append(recents, ListItem{
			Kind:     ItemRecent,
			Label:    m.folderLabel(rec.Path),
			Sublabel: m.parentLocation(rec.Path),
			Path:     rec.Path,
		})
	}

	addGroup(m.Msg.PlacesFavorites, favorites)
	addGroup(m.Msg.PlacesRecents, recents)
	addGroup(m.Msg.PlacesShortcuts, shortcuts)
	return items
}

func (m *Model) ensureDeepIndex() {
	if m.deepIndexed && samePath(m.deepIndexRoot, m.Root) && m.deepIndexHidden == m.Store.State.ShowHidden {
		return
	}
	roots := []fsnav.IndexRoot{{Path: m.Root, MaxDepth: 4}}
	// Also index common user shortcuts (Documents, Desktop, Downloads, Projects)
	// so nested folders are found even when searching from a different directory.
	for _, sc := range m.Shortcuts {
		if m.HomeDir != "" && samePath(sc.Path, m.HomeDir) {
			continue
		}
		if samePath(sc.Path, m.Root) {
			continue
		}
		roots = append(roots, fsnav.IndexRoot{Path: sc.Path, MaxDepth: 3})
	}
	m.deepIndex = fsnav.IndexSubdirsCached(m.indexCachePath, roots, m.HomeDir, m.Store.State.ShowHidden, fsnav.DefaultMaxIndexDirs)
	m.deepIndexed = true
	m.deepIndexRoot = m.Root
	m.deepIndexHidden = m.Store.State.ShowHidden
}

type searchHit struct {
	path     string
	label    string
	score    int
	priority int
	direct   bool // the query appears literally in the folder name
}

// findHits scores every known folder against query, best match first.
func (m *Model) findHits(query string) []searchHit {
	m.ensureDeepIndex()
	folded := search.Fold(query)
	byPath := make(map[string]searchHit)

	consider := func(path, label string, priority int) {
		base := fsnav.BaseName(path)
		okLabel, score := search.Match(query, label)
		okBase, baseScore := search.Match(query, base)
		score = max(score, baseScore)
		if !okLabel && !okBase {
			// Also allow matching on the whole path ("projects web").
			okPath, pathScore := search.Match(query, fsnav.FormatBreadcrumb(path, m.HomeDir, 80))
			if !okPath {
				return
			}
			score = max(pathScore/2, 1)
		}
		hit := searchHit{
			path:     path,
			label:    label,
			score:    score,
			priority: priority,
			direct:   strings.Contains(search.Fold(label), folded) || strings.Contains(search.Fold(base), folded),
		}
		key := pathKey(path)
		old, exists := byPath[key]
		if !exists || hit.score > old.score || (hit.score == old.score && hit.priority > old.priority) {
			byPath[key] = hit
		}
	}

	for _, e := range m.listDir(m.Root).entries {
		consider(e.Path, e.Name, 4)
	}
	for _, fav := range m.Store.State.Favorites {
		consider(fav, fsnav.BaseName(fav), 3)
	}
	for _, sc := range m.Shortcuts {
		consider(sc.Path, sc.Name, 2)
	}
	for _, rec := range m.Store.State.Recents {
		consider(rec.Path, fsnav.BaseName(rec.Path), 1)
	}
	for _, sub := range m.deepIndex {
		consider(sub.Path, sub.Name, 0)
	}

	hits := make([]searchHit, 0, len(byPath))
	anyDirect := false
	for _, hit := range byPath {
		hits = append(hits, hit)
		anyDirect = anyDirect || hit.direct
	}
	// Loose matches (scattered letters) only help when nothing matches literally.
	if anyDirect {
		kept := hits[:0]
		for _, hit := range hits {
			if hit.direct {
				kept = append(kept, hit)
			}
		}
		hits = kept
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		if hits[i].priority != hits[j].priority {
			return hits[i].priority > hits[j].priority
		}
		return hits[i].path < hits[j].path
	})
	if len(hits) > maxSearchResults {
		hits = hits[:maxSearchResults]
	}
	return hits
}

// buildSearchItems shows matches below the current folder as a pruned tree and
// everything else as a flat list. It also returns the path of the best match.
func (m *Model) buildSearchItems(query string) (items []ListItem, best string) {
	hits := m.findHits(query)
	m.matchCount = len(hits)
	if len(hits) == 0 {
		return nil, ""
	}

	type node struct {
		path     string
		children map[string]bool
		hit      bool
	}
	nodes := make(map[string]*node)
	nodeFor := func(path string) *node {
		key := pathKey(path)
		n, ok := nodes[key]
		if !ok {
			n = &node{path: path, children: make(map[string]bool)}
			nodes[key] = n
		}
		return n
	}

	var outside []searchHit
	for _, hit := range hits {
		if !isWithin(hit.path, m.Root) {
			outside = append(outside, hit)
			continue
		}
		nodeFor(hit.path).hit = true
		for p := hit.path; !samePath(p, m.Root); {
			parent, ok := fsnav.ParentDir(p)
			if !ok {
				break
			}
			nodeFor(parent).children[pathKey(p)] = true
			p = parent
		}
	}

	var walk func(n *node, guides, children string)
	walk = func(n *node, guides, children string) {
		item := ListItem{
			Kind:     ItemContext,
			Label:    fsnav.BaseName(n.path),
			Path:     n.path,
			Guides:   guides,
			Open:     len(n.children) > 0,
			Favorite: m.Store.IsFavorite(n.path),
		}
		if n.hit {
			item.Kind = ItemFolder
		}
		if samePath(n.path, m.Root) {
			item.Label = m.folderLabel(n.path)
			if n.hit {
				item.Kind = ItemRoot
			}
		}
		items = append(items, item)

		keys := make([]string, 0, len(n.children))
		for key := range n.children {
			keys = append(keys, key)
		}
		sort.Slice(keys, func(i, j int) bool {
			li, lj := strings.ToLower(keys[i]), strings.ToLower(keys[j])
			if li != lj {
				return li < lj
			}
			return keys[i] < keys[j]
		})
		for i, key := range keys {
			own, below := branch(i == len(keys)-1)
			walk(nodes[key], children+own, children+below)
		}
	}
	if root, ok := nodes[pathKey(m.Root)]; ok {
		walk(root, "", "")
	}

	if len(outside) > 0 && len(items) > 0 {
		items = append(items, ListItem{Kind: ItemHeading, Label: m.Msg.SearchElsewhere})
	}
	for _, hit := range outside {
		items = append(items, ListItem{
			Kind:     ItemRecent,
			Label:    hit.label,
			Sublabel: m.parentLocation(hit.path),
			Path:     hit.path,
			Favorite: m.Store.IsFavorite(hit.path),
		})
	}
	return items, hits[0].path
}

// Update applies a single terminal event to the model.
func (m *Model) Update(ev term.KeyEvent) {
	switch ev.Type {
	case term.KeyUnknown:
		return
	case term.KeyResize:
		if ev.Width > 0 {
			m.Width = ev.Width
		}
		if ev.Height > 0 {
			m.Height = ev.Height
		}
		m.ensureCursorVisible()
		return
	case term.KeyCtrlC, term.KeyEOF:
		m.Canceled = true
		m.Done = true
		return
	}

	m.Toast = ""
	if m.ShowHelp {
		// Any key closes the help screen.
		m.ShowHelp = false
		return
	}

	switch ev.Type {
	case term.KeyEsc:
		switch {
		case m.Query != "":
			m.setQuery("")
		case m.ShowDrive:
			m.ShowDrive = false
			m.rebuild("")
		default:
			m.Canceled = true
			m.Done = true
		}
	case term.KeyCtrlU, term.KeyDelete:
		if m.Query != "" {
			m.setQuery("")
		}
	case term.KeyTab, term.KeyShiftTab:
		m.Query = ""
		m.ShowDrive = false
		if m.Tab == TabBrowse {
			m.Tab = TabPlaces
		} else {
			m.Tab = TabBrowse
		}
		m.rebuild("")
	case term.KeyUp:
		m.moveCursor(m.Cursor-1, -1)
	case term.KeyDown:
		m.moveCursor(m.Cursor+1, 1)
	case term.KeyHome:
		m.moveCursor(0, 1)
	case term.KeyEnd:
		m.moveCursor(len(m.Items)-1, -1)
	case term.KeyPageUp:
		m.moveCursor(m.Cursor-m.listHeight(), -1)
	case term.KeyPageDown:
		m.moveCursor(m.Cursor+m.listHeight(), 1)
	case term.KeyRight:
		m.handleOpen()
	case term.KeyLeft:
		m.handleBack()
	case term.KeyEnter:
		if item, ok := m.selectedItem(); ok {
			m.confirm(item.Path)
		}
	case term.KeyBackspace:
		if m.Query != "" {
			runes := []rune(m.Query)
			m.setQuery(string(runes[:len(runes)-1]))
			return
		}
		m.handleBack()
	case term.KeyCtrlF:
		m.toggleFavorite()
	case term.KeyCtrlO:
		m.toggleHidden()
	case term.KeyCtrlT:
		m.toggleFiles()
	case term.KeyCtrlL:
		m.toggleLanguage()
	case term.KeyRune:
		switch {
		case m.Query == "" && ev.Rune == '?':
			m.ShowHelp = true
		case m.Query == "" && ev.Rune == ' ':
			// A leading space never starts a useful search.
		case ev.Rune >= 0x20:
			m.setQuery(m.Query + string(ev.Rune))
		}
	}
}

func (m *Model) setQuery(q string) {
	m.Query = q
	m.rebuild("")
}

func (m *Model) moveCursor(to, dir int) {
	if len(m.Items) == 0 {
		return
	}
	m.Cursor = m.nearestSelectable(to, dir)
	m.ensureCursorVisible()
}

func (m *Model) selectedItem() (ListItem, bool) {
	if m.Cursor < 0 || m.Cursor >= len(m.Items) || !m.Items[m.Cursor].Selectable() {
		return ListItem{}, false
	}
	return m.Items[m.Cursor], true
}

func (m *Model) selectedPath() string {
	item, _ := m.selectedItem()
	return item.Path
}

// setRoot shows dir at the top of the tree.
func (m *Model) setRoot(dir, selectPath string) {
	m.Root = filepath.Clean(dir)
	m.Tab = TabBrowse
	m.Query = ""
	m.ShowDrive = false
	m.rebuild(selectPath)
}

// handleOpen expands the selected folder in place.
func (m *Model) handleOpen() {
	item, ok := m.selectedItem()
	if !ok {
		return
	}
	if m.searching() && isWithin(item.Path, m.Root) {
		// Leave the search with the match revealed in the full tree.
		for p := item.Path; !samePath(p, m.Root); {
			parent, hasParent := fsnav.ParentDir(p)
			if !hasParent {
				break
			}
			m.open[pathKey(parent)] = true
			p = parent
		}
		m.Query = ""
		m.Tab = TabBrowse
		m.rebuild("")
		m.selectPathOrAncestor(item.Path)
		m.expand(item.Path)
		return
	}
	if m.searching() || m.ShowDrive || m.Tab == TabPlaces {
		m.setRoot(item.Path, "")
		return
	}
	if item.Open {
		// Already open: step into the first child.
		if next := m.Cursor + 1; next < len(m.Items) && m.Items[next].Selectable() &&
			len(m.Items[next].Guides) > len(item.Guides) {
			m.moveCursor(next, 1)
		}
		return
	}
	m.expand(item.Path)
}

func (m *Model) expand(path string) {
	if samePath(path, m.Root) {
		return
	}
	l := m.listDir(path)
	if l.err != nil {
		m.Toast = m.dirErrorMessage(l.err)
		return
	}
	if len(l.entries) == 0 && (!m.Store.State.ShowFiles || m.listFiles(path).total == 0) {
		m.Toast = m.Msg.ToastNoSubfolders
		return
	}
	m.open[pathKey(path)] = true
	m.rebuildKeepingView(path)
}

// rebuildKeepingView avoids the list jumping when a folder opens or closes.
func (m *Model) rebuildKeepingView(path string) {
	scroll := m.Scroll
	m.rebuild(path)
	m.Scroll = scroll
	m.ensureCursorVisible()
}

// handleBack closes the selected folder, or walks one level up.
func (m *Model) handleBack() {
	switch {
	case m.Query != "":
		return
	case m.ShowDrive:
		m.Toast = m.Msg.ToastAtRoot
		return
	case m.Tab == TabPlaces:
		m.Tab = TabBrowse
		m.rebuild("")
		return
	}

	item, ok := m.selectedItem()
	if !ok {
		return
	}
	if item.Kind != ItemRoot {
		if item.Open {
			delete(m.open, pathKey(item.Path))
			m.rebuildKeepingView(item.Path)
			return
		}
		if parent, hasParent := fsnav.ParentDir(item.Path); hasParent {
			m.selectPath(parent)
		}
		return
	}

	parent, hasParent := fsnav.ParentDir(m.Root)
	if hasParent {
		old := m.Root
		delete(m.open, pathKey(old))
		m.setRoot(parent, old)
		return
	}
	if len(m.Drives) > 1 {
		m.ShowDrive = true
		m.rebuild(m.Root)
		return
	}
	m.Toast = m.Msg.ToastAtRoot
}

func (m *Model) confirm(path string) {
	if path == "" {
		return
	}
	m.ResultPath = filepath.Clean(path)
	m.Confirmed = true
	m.Done = true
}

func (m *Model) toggleFavorite() {
	target := m.selectedPath()
	if target == "" {
		m.Toast = m.Msg.ToastFavInvalid
		return
	}
	var added bool
	m.saveErr = m.Store.Update(func(fresh *store.Store) { added = fresh.ToggleFavorite(target) })
	format := m.Msg.ToastFavRemoved
	if added {
		format = m.Msg.ToastFavAdded
	}
	m.Toast = fmt.Sprintf(format, printable(m.folderLabel(target)))
	m.rebuildKeepingView(target)
}

func (m *Model) toggleHidden() {
	selected := m.selectedPath()
	next := !m.Store.State.ShowHidden
	m.saveErr = m.Store.Update(func(fresh *store.Store) { fresh.SetShowHidden(next) })
	m.clearDirCaches()
	m.Toast = m.Msg.ToastHiddenOff
	if next {
		m.Toast = m.Msg.ToastHiddenOn
	}
	m.rebuildKeepingView("")
	m.selectPathOrAncestor(selected)
}

func (m *Model) toggleFiles() {
	selected := m.selectedPath()
	next := !m.Store.State.ShowFiles
	m.saveErr = m.Store.Update(func(fresh *store.Store) { fresh.SetShowFiles(next) })
	m.Toast = m.Msg.ToastFilesOff
	if next {
		m.Toast = m.Msg.ToastFilesOn
	}
	m.rebuildKeepingView(selected)
}

func (m *Model) toggleLanguage() {
	selected := m.selectedPath()
	next := i18n.NextLang(m.Msg.LangCode)
	m.Msg = i18n.Get(next)
	m.saveErr = m.Store.Update(func(fresh *store.Store) { fresh.SetLanguage(next) })
	m.refreshShortcuts()
	m.Toast = m.Msg.ToastLangChanged
	m.rebuildKeepingView(selected)
}

func (m *Model) dirErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, os.ErrPermission) {
		return m.Msg.PermissionError
	}
	return fmt.Sprintf(m.Msg.GenericDirError, err.Error())
}

// listHeight is the number of rows left for the tree.
// Chrome: header, blank line, message line and footer.
func (m *Model) listHeight() int {
	return max(m.Height-4, 1)
}

func (m *Model) ensureCursorVisible() {
	visible := m.listHeight()
	top := m.Cursor
	// Keep headings above the first selectable row reachable.
	for top > 0 && !m.Items[top-1].Selectable() && m.Cursor-top+1 < visible {
		top--
	}
	if top < m.Scroll {
		m.Scroll = top
	}
	// Same for informative rows right below it, such as trailing files.
	bottom := m.Cursor
	for bottom+1 < len(m.Items) && !m.Items[bottom+1].Selectable() && bottom+1-m.Cursor < visible {
		bottom++
	}
	if bottom >= m.Scroll+visible {
		m.Scroll = bottom - visible + 1
	}
	m.Scroll = max(min(m.Scroll, len(m.Items)-visible), 0)
}

func pathKey(p string) string {
	clean := filepath.Clean(p)
	if runtime.GOOS == "windows" {
		return strings.ToLower(clean)
	}
	return clean
}

func samePath(a, b string) bool {
	return pathKey(a) == pathKey(b)
}

// isWithin reports whether path is root itself or lives somewhere below it.
func isWithin(path, root string) bool {
	p, r := pathKey(path), pathKey(root)
	if p == r {
		return true
	}
	if !strings.HasSuffix(r, string(filepath.Separator)) {
		r += string(filepath.Separator)
	}
	return strings.HasPrefix(p, r)
}
