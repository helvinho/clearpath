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

// Tab selects the active navigation pane.
type Tab int

const (
	TabBrowse Tab = iota
	TabShortcuts
	TabRecents
)

// ItemKind identifies what happens when the user activates an entry.
type ItemKind int

const (
	ItemCurrentDir ItemKind = iota
	ItemParentDir
	ItemSwitchDrive
	ItemFolder
	ItemDrive
	ItemShortcut
	ItemFavorite
	ItemRecent
)

// ListItem represents one selectable row in the TUI list.
type ListItem struct {
	Kind     ItemKind
	Label    string
	Sublabel string
	Path     string
	Hidden   bool
	Favorite bool
	Visits   int
	Score    int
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

// Model holds all state for the Elm-style Clear Path TUI.
type Model struct {
	Store     *store.Store
	Msg       i18n.Messages
	HomeDir   string
	NoColor   bool
	Width     int
	Height    int
	Cwd       string
	Tab       Tab
	Query     string
	ShowDrive bool
	Drives    []string

	Entries   []fsnav.DirEntry
	DirErr    error
	Shortcuts []fsnav.Shortcut
	Items     []ListItem
	Cursor    int
	Scroll    int

	Toast string

	Done       bool
	Confirmed  bool
	Canceled   bool
	ResultPath string

	previewCache    map[string]fsnav.DirPreview
	deepIndex       []fsnav.DirEntry
	deepIndexed     bool
	deepIndexCwd    string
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
	startDir = filepath.Clean(startDir)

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
		Cwd:            startDir,
		Tab:            TabBrowse,
		Query:          strings.TrimSpace(opts.InitialQuery),
		Drives:         drives,
		previewCache:   make(map[string]fsnav.DirPreview),
		indexCachePath: filepath.Join(st.Dir(), "index-cache.json"),
	}
	m.refreshShortcuts()
	m.loadDir(startDir, "")
	// On initial launch with no query, pre-select the first subfolder if available
	// so `cd` followed by `Enter` dives straight in.
	if m.Query == "" && m.Tab == TabBrowse {
		m.selectFirstSubfolder()
	}
	m.ensureCursorVisible()
	return m
}

func (m *Model) refreshShortcuts() {
	if m.HomeDir != "" {
		m.Shortcuts = fsnav.SystemShortcutsForHome(m.HomeDir, m.Msg.LangCode)
	} else {
		m.Shortcuts = fsnav.SystemShortcuts(m.Msg.LangCode)
	}
}

func (m *Model) loadDir(dir string, selectPath string) {
	clean := filepath.Clean(dir)
	if !samePath(m.deepIndexCwd, clean) || m.deepIndexHidden != m.Store.State.ShowHidden {
		m.deepIndexed = false
		m.deepIndex = nil
	}
	m.Cwd = clean
	m.ShowDrive = false
	entries, err := fsnav.ListDirs(clean, m.Store.State.ShowHidden)
	m.Entries = entries
	m.DirErr = err
	m.rebuildItems()

	if selectPath != "" {
		for i, item := range m.Items {
			if samePath(item.Path, selectPath) && item.Kind != ItemCurrentDir && item.Kind != ItemParentDir {
				m.Cursor = i
				m.ensureCursorVisible()
				return
			}
		}
	}
	m.Cursor = 0
	m.Scroll = 0
	m.ensureCursorVisible()
}

func (m *Model) selectFirstSubfolder() {
	for i, item := range m.Items {
		if item.Kind == ItemFolder {
			m.Cursor = i
			return
		}
	}
	m.Cursor = 0
}

func (m *Model) rebuildItems() {
	q := strings.TrimSpace(m.Query)
	if q != "" {
		m.Items = m.buildSearchItems(q)
	} else {
		switch m.Tab {
		case TabShortcuts:
			m.Items = m.buildShortcutItems()
		case TabRecents:
			m.Items = m.buildRecentItems()
		default:
			m.Items = m.buildBrowseItems()
		}
	}
	if m.Cursor >= len(m.Items) {
		m.Cursor = len(m.Items) - 1
	}
	if m.Cursor < 0 {
		m.Cursor = 0
	}
	m.ensureCursorVisible()
}

func (m *Model) buildBrowseItems() []ListItem {
	if m.ShowDrive && len(m.Drives) > 0 {
		items := make([]ListItem, 0, len(m.Drives))
		for _, drive := range m.Drives {
			items = append(items, ListItem{
				Kind:     ItemDrive,
				Label:    drive,
				Sublabel: m.Msg.CatDrive,
				Path:     drive,
				Favorite: m.Store.IsFavorite(drive),
			})
		}
		return items
	}

	items := make([]ListItem, 0, len(m.Entries)+3)
	items = append(items, ListItem{
		Kind:     ItemCurrentDir,
		Label:    fmt.Sprintf("%s (%s)", m.Msg.EnterCurrentDir, fsnav.BaseName(m.Cwd)),
		Sublabel: m.Msg.CatCurrent,
		Path:     m.Cwd,
		Favorite: m.Store.IsFavorite(m.Cwd),
	})

	if parent, hasParent := fsnav.ParentDir(m.Cwd); hasParent {
		items = append(items, ListItem{
			Kind:     ItemParentDir,
			Label:    m.Msg.GoParentDir,
			Sublabel: m.Msg.CatParent,
			Path:     parent,
		})
	} else if len(m.Drives) > 1 {
		items = append(items, ListItem{
			Kind:     ItemSwitchDrive,
			Label:    m.Msg.SwitchDrive,
			Sublabel: m.Msg.CatDrive,
		})
	}

	for _, e := range m.Entries {
		items = append(items, ListItem{
			Kind:     ItemFolder,
			Label:    e.Name,
			Sublabel: m.Msg.CatFolder,
			Path:     e.Path,
			Hidden:   e.Hidden,
			Favorite: m.Store.IsFavorite(e.Path),
		})
	}
	return items
}

func (m *Model) buildShortcutItems() []ListItem {
	seen := make(map[string]bool)
	var items []ListItem

	for _, fav := range m.Store.State.Favorites {
		key := pathKey(fav)
		if seen[key] {
			continue
		}
		seen[key] = true
		items = append(items, ListItem{
			Kind:     ItemFavorite,
			Label:    fsnav.BaseName(fav),
			Sublabel: m.Msg.CatFavorite,
			Path:     fav,
			Favorite: true,
		})
	}

	for _, sc := range m.Shortcuts {
		key := pathKey(sc.Path)
		if seen[key] {
			continue
		}
		seen[key] = true
		items = append(items, ListItem{
			Kind:     ItemShortcut,
			Label:    sc.Name,
			Sublabel: m.Msg.CatShortcut,
			Path:     sc.Path,
			Favorite: m.Store.IsFavorite(sc.Path),
		})
	}
	return items
}

func (m *Model) buildRecentItems() []ListItem {
	items := make([]ListItem, 0, len(m.Store.State.Recents))
	for _, rec := range m.Store.State.Recents {
		items = append(items, ListItem{
			Kind:     ItemRecent,
			Label:    fsnav.BaseName(rec.Path),
			Sublabel: m.Msg.CatRecent,
			Path:     rec.Path,
			Favorite: m.Store.IsFavorite(rec.Path),
			Visits:   rec.Visits,
		})
	}
	return items
}

func (m *Model) ensureDeepIndex() {
	if m.deepIndexed && samePath(m.deepIndexCwd, m.Cwd) && m.deepIndexHidden == m.Store.State.ShowHidden {
		return
	}
	roots := []fsnav.IndexRoot{{Path: m.Cwd, MaxDepth: 4}}
	// Also index common user shortcuts (Documents, Desktop, Downloads, Projects)
	// so nested folders are found even when searching from a different directory.
	for _, sc := range m.Shortcuts {
		if m.HomeDir != "" && samePath(sc.Path, m.HomeDir) {
			continue
		}
		if samePath(sc.Path, m.Cwd) {
			continue
		}
		roots = append(roots, fsnav.IndexRoot{Path: sc.Path, MaxDepth: 3})
	}
	m.deepIndex = fsnav.IndexSubdirsCached(m.indexCachePath, roots, m.HomeDir, m.Store.State.ShowHidden, fsnav.DefaultMaxIndexDirs)
	m.deepIndexed = true
	m.deepIndexCwd = m.Cwd
	m.deepIndexHidden = m.Store.State.ShowHidden
}

func (m *Model) buildSearchItems(query string) []ListItem {
	m.ensureDeepIndex()

	type scored struct {
		item     ListItem
		priority int
	}
	byPath := make(map[string]scored)

	consider := func(item ListItem, priority int) {
		okLabel, sLabel := search.Match(query, item.Label)
		base := fsnav.BaseName(item.Path)
		okBase, sBase := search.Match(query, base)
		ok := okLabel || okBase
		score := sLabel
		if sBase > score {
			score = sBase
		}
		if !ok {
			// Also allow matching on the last two path segments for disambiguation.
			short := fsnav.FormatBreadcrumb(item.Path, m.HomeDir, 80)
			if okPath, sPath := search.Match(query, short); okPath {
				ok = true
				score = sPath / 2
				if score < 1 {
					score = 1
				}
			}
		}
		if !ok {
			return
		}
		item.Score = score
		key := pathKey(item.Path)
		if existing, exists := byPath[key]; exists {
			if score > existing.item.Score || (score == existing.item.Score && priority > existing.priority) {
				if existing.item.Favorite {
					item.Favorite = true
				}
				byPath[key] = scored{item: item, priority: priority}
			} else if item.Favorite {
				existing.item.Favorite = true
				byPath[key] = existing
			}
			return
		}
		byPath[key] = scored{item: item, priority: priority}
	}

	for _, e := range m.Entries {
		consider(ListItem{
			Kind:     ItemFolder,
			Label:    e.Name,
			Sublabel: m.Msg.CatFolder,
			Path:     e.Path,
			Hidden:   e.Hidden,
			Favorite: m.Store.IsFavorite(e.Path),
		}, 4)
	}
	for _, fav := range m.Store.State.Favorites {
		consider(ListItem{
			Kind:     ItemFavorite,
			Label:    fsnav.BaseName(fav),
			Sublabel: m.Msg.CatFavorite,
			Path:     fav,
			Favorite: true,
		}, 3)
	}
	for _, sc := range m.Shortcuts {
		consider(ListItem{
			Kind:     ItemShortcut,
			Label:    sc.Name,
			Sublabel: m.Msg.CatShortcut,
			Path:     sc.Path,
			Favorite: m.Store.IsFavorite(sc.Path),
		}, 2)
	}
	for _, rec := range m.Store.State.Recents {
		consider(ListItem{
			Kind:     ItemRecent,
			Label:    fsnav.BaseName(rec.Path),
			Sublabel: m.Msg.CatRecent,
			Path:     rec.Path,
			Favorite: m.Store.IsFavorite(rec.Path),
			Visits:   rec.Visits,
		}, 1)
	}
	for _, sub := range m.deepIndex {
		parentLabel := m.Msg.CatFolder
		if parent, hasParent := fsnav.ParentDir(sub.Path); hasParent {
			parentLabel = fsnav.BaseName(parent)
		}
		consider(ListItem{
			Kind:     ItemFolder,
			Label:    sub.Name,
			Sublabel: parentLabel,
			Path:     sub.Path,
			Hidden:   sub.Hidden,
			Favorite: m.Store.IsFavorite(sub.Path),
		}, 0)
	}

	results := make([]scored, 0, len(byPath))
	for _, sc := range byPath {
		results = append(results, sc)
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].item.Score != results[j].item.Score {
			return results[i].item.Score > results[j].item.Score
		}
		if results[i].priority != results[j].priority {
			return results[i].priority > results[j].priority
		}
		return strings.ToLower(results[i].item.Label) < strings.ToLower(results[j].item.Label)
	})

	const maxSearchResults = 200
	if len(results) > maxSearchResults {
		results = results[:maxSearchResults]
	}

	items := make([]ListItem, 0, len(results))
	for _, sc := range results {
		items = append(items, sc.item)
	}
	return items
}

// Update applies a single terminal event to the model.
func (m *Model) Update(ev term.KeyEvent) {
	if ev.Type == term.KeyResize {
		if ev.Width > 0 {
			m.Width = ev.Width
		}
		if ev.Height > 0 {
			m.Height = ev.Height
		}
		m.ensureCursorVisible()
		return
	}

	// Clear transient toast on next meaningful interaction.
	if ev.Type != term.KeyUnknown {
		m.Toast = ""
	}

	switch ev.Type {
	case term.KeyCtrlC, term.KeyEOF:
		m.Canceled = true
		m.Done = true
		return

	case term.KeyEsc:
		if m.ShowDrive {
			m.ShowDrive = false
			m.rebuildItems()
			return
		}
		if m.Query != "" {
			m.Query = ""
			m.Cursor = 0
			m.Scroll = 0
			m.rebuildItems()
			m.Toast = m.Msg.ToastSearchCleared
			return
		}
		m.Canceled = true
		m.Done = true
		return

	case term.KeyCtrlU:
		if m.Query != "" {
			m.Query = ""
			m.Cursor = 0
			m.Scroll = 0
			m.rebuildItems()
			m.Toast = m.Msg.ToastSearchCleared
		}
		return

	case term.KeyTab:
		m.Query = ""
		m.ShowDrive = false
		m.Tab = (m.Tab + 1) % 3
		m.Cursor = 0
		m.Scroll = 0
		m.rebuildItems()
		return

	case term.KeyShiftTab:
		m.Query = ""
		m.ShowDrive = false
		m.Tab = (m.Tab + 2) % 3
		m.Cursor = 0
		m.Scroll = 0
		m.rebuildItems()
		return

	case term.KeyUp:
		if m.Cursor > 0 {
			m.Cursor--
			m.ensureCursorVisible()
		}
		return

	case term.KeyDown:
		if m.Cursor < len(m.Items)-1 {
			m.Cursor++
			m.ensureCursorVisible()
		}
		return

	case term.KeyHome:
		m.Cursor = 0
		m.ensureCursorVisible()
		return

	case term.KeyEnd:
		if len(m.Items) > 0 {
			m.Cursor = len(m.Items) - 1
			m.ensureCursorVisible()
		}
		return

	case term.KeyPageUp:
		step := m.listHeight()
		m.Cursor -= step
		if m.Cursor < 0 {
			m.Cursor = 0
		}
		m.ensureCursorVisible()
		return

	case term.KeyPageDown:
		step := m.listHeight()
		m.Cursor += step
		if m.Cursor >= len(m.Items) {
			m.Cursor = len(m.Items) - 1
		}
		if m.Cursor < 0 {
			m.Cursor = 0
		}
		m.ensureCursorVisible()
		return

	case term.KeyRight:
		m.handleDive()
		return

	case term.KeyLeft:
		m.handleGoUp()
		return

	case term.KeyEnter:
		m.handleEnter()
		return

	case term.KeyBackspace:
		if m.Query != "" {
			runes := []rune(m.Query)
			m.Query = string(runes[:len(runes)-1])
			m.Cursor = 0
			m.Scroll = 0
			m.rebuildItems()
			return
		}
		if m.Tab == TabBrowse {
			m.handleGoUp()
		}
		return

	case term.KeyDelete:
		if m.Query != "" {
			m.Query = ""
			m.Cursor = 0
			m.Scroll = 0
			m.rebuildItems()
		}
		return

	case term.KeyCtrlF:
		m.toggleFavorite()
		return

	case term.KeyCtrlO:
		m.toggleHidden()
		return

	case term.KeyCtrlL:
		m.toggleLanguage()
		return

	case term.KeyRune:
		if ev.Rune >= 0x20 {
			m.Query += string(ev.Rune)
			m.Cursor = 0
			m.Scroll = 0
			m.rebuildItems()
		}
		return
	}
}

func (m *Model) selectedItem() (ListItem, bool) {
	if len(m.Items) == 0 || m.Cursor < 0 || m.Cursor >= len(m.Items) {
		return ListItem{}, false
	}
	return m.Items[m.Cursor], true
}

func (m *Model) handleDive() {
	item, ok := m.selectedItem()
	if !ok {
		return
	}
	switch item.Kind {
	case ItemCurrentDir:
		return
	case ItemParentDir:
		m.handleGoUp()
	case ItemSwitchDrive:
		m.ShowDrive = true
		m.Query = ""
		m.Cursor = 0
		m.Scroll = 0
		m.rebuildItems()
	default:
		if item.Path == "" {
			return
		}
		m.Query = ""
		m.Tab = TabBrowse
		m.loadDir(item.Path, "")
		// Cursor is 0 ("Entrar nesta pasta") after diving deeper.
	}
}

func (m *Model) handleGoUp() {
	if m.ShowDrive {
		m.ShowDrive = false
		m.rebuildItems()
		return
	}
	parent, hasParent := fsnav.ParentDir(m.Cwd)
	if !hasParent {
		m.Toast = m.Msg.ToastAtRoot
		return
	}
	prev := m.Cwd
	m.Query = ""
	m.Tab = TabBrowse
	m.loadDir(parent, prev)
}

func (m *Model) handleEnter() {
	item, ok := m.selectedItem()
	if !ok {
		return
	}
	switch item.Kind {
	case ItemCurrentDir:
		m.confirm(m.Cwd)
	case ItemParentDir:
		m.handleGoUp()
	case ItemSwitchDrive:
		m.ShowDrive = true
		m.Query = ""
		m.Cursor = 0
		m.Scroll = 0
		m.rebuildItems()
	default:
		if item.Path != "" {
			m.confirm(item.Path)
		}
	}
}

func (m *Model) confirm(path string) {
	m.ResultPath = filepath.Clean(path)
	m.Confirmed = true
	m.Done = true
}

func (m *Model) toggleFavorite() {
	item, ok := m.selectedItem()
	if !ok || item.Kind == ItemParentDir || item.Kind == ItemSwitchDrive || item.Path == "" {
		m.Toast = m.Msg.ToastFavInvalid
		return
	}
	target := item.Path
	var added bool
	m.saveErr = m.Store.Update(func(fresh *store.Store) { added = fresh.ToggleFavorite(target) })
	if added {
		m.Toast = fmt.Sprintf(m.Msg.ToastFavAdded, fsnav.BaseName(target))
	} else {
		m.Toast = fmt.Sprintf(m.Msg.ToastFavRemoved, fsnav.BaseName(target))
	}
	m.rebuildItems()
}

func (m *Model) toggleHidden() {
	next := !m.Store.State.ShowHidden
	m.saveErr = m.Store.Update(func(fresh *store.Store) { fresh.SetShowHidden(next) })
	m.previewCache = make(map[string]fsnav.DirPreview)
	if next {
		m.Toast = m.Msg.ToastHiddenOn
	} else {
		m.Toast = m.Msg.ToastHiddenOff
	}
	m.loadDir(m.Cwd, "")
}

func (m *Model) toggleLanguage() {
	next := i18n.NextLang(m.Msg.LangCode)
	m.Msg = i18n.Get(next)
	m.saveErr = m.Store.Update(func(fresh *store.Store) { fresh.SetLanguage(next) })
	m.refreshShortcuts()
	m.Toast = m.Msg.ToastLangChanged
	m.rebuildItems()
}

func (m *Model) getPreview(path string) fsnav.DirPreview {
	key := pathKey(path)
	if cached, ok := m.previewCache[key]; ok {
		return cached
	}
	prev := fsnav.PreviewDir(path, m.Store.State.ShowHidden, m.listHeight())
	m.previewCache[key] = prev
	return prev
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

// listHeight calculates how many rows fit in the scrollable list pane.
// Chrome: header (2) + search (1) + tabs (1) + divider (1) + toast/status (1) + footer (1) = 7 lines.
func (m *Model) listHeight() int {
	h := m.Height - 7
	if h < 4 {
		return 4
	}
	return h
}

func (m *Model) ensureCursorVisible() {
	vis := m.listHeight()
	if m.Cursor < m.Scroll {
		m.Scroll = m.Cursor
	}
	if m.Cursor >= m.Scroll+vis {
		m.Scroll = m.Cursor - vis + 1
	}
	maxScroll := len(m.Items) - vis
	if maxScroll < 0 {
		maxScroll = 0
	}
	if m.Scroll > maxScroll {
		m.Scroll = maxScroll
	}
	if m.Scroll < 0 {
		m.Scroll = 0
	}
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
