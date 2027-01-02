package tui

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/helvinho/clearpath/internal/fsnav"
	"github.com/helvinho/clearpath/internal/search"
	"github.com/helvinho/clearpath/internal/term"
)

const (
	ansiReset  = "\x1b[0m"
	ansiBold   = "\x1b[1m"
	ansiAccent = "\x1b[38;5;45m"
	ansiAmber  = "\x1b[38;5;220m"
	ansiRed    = "\x1b[38;5;203m"
	ansiGray   = "\x1b[38;5;245m"
	ansiGuide  = "\x1b[38;5;240m"
	ansiSelBg  = "\x1b[48;5;24m\x1b[1;97m"
)

func (m *Model) style(code, text string) string {
	if m.NoColor || code == "" || text == "" {
		return text
	}
	return code + text + ansiReset
}

// printable replaces control characters, so a file or folder name can never
// send escape sequences to the terminal.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '?'
		}
		return r
	}, s)
}

// View renders the entire screen using \r\n line endings for raw terminal compatibility.
func (m *Model) View() string {
	// One column of margin on each side.
	w := max(m.Width-2, 20)

	lines := make([]string, 0, m.Height)
	lines = append(lines, " "+m.renderHeader(w), "")
	lines = append(lines, m.renderBody(w, m.listHeight())...)
	lines = append(lines, " "+m.renderMessage(w), " "+m.renderFooter(w))
	return strings.Join(lines, "\r\n")
}

func (m *Model) renderHeader(w int) string {
	if m.Query != "" {
		count := ""
		if m.searching() {
			count = fmt.Sprintf(m.Msg.SearchCount, m.matchCount)
			if m.matchCount == 1 {
				count = m.Msg.SearchCountOne
			}
		}
		avail := w - DisplayWidth(m.Msg.SearchLabel) - DisplayWidth(count) - 4
		left := m.style(ansiBold+ansiAccent, m.Msg.SearchLabel) + " " +
			m.style(ansiBold, truncateLeft(printable(m.Query), avail)) + m.style(ansiAccent, "█")
		return joinEnds(left, m.style(ansiGray, count), w)
	}

	right := m.Msg.SearchHint
	if m.Store.State.ShowHidden {
		right = m.Msg.HiddenBadge + " · " + right
	}
	path := m.selectedPath()
	if path == "" {
		path = m.Root
	}
	avail := w - DisplayWidth(right) - 2
	if avail < 16 {
		right, avail = "", w
	}
	left := truncateLeft(printable(fsnav.DisplayPath(path, m.HomeDir)), avail)
	return joinEnds(m.style(ansiBold+ansiAccent, left), m.style(ansiGray, right), w)
}

func joinEnds(left, right string, w int) string {
	return PadRight(left, w-DisplayWidth(right)) + right
}

// truncateLeft keeps the end of s, which is the useful part of a path.
func truncateLeft(s string, maxCols int) string {
	if DisplayWidth(s) <= maxCols {
		return s
	}
	runes := []rune(s)
	for len(runes) > 0 && DisplayWidth(string(runes)) > maxCols-1 {
		runes = runes[1:]
	}
	return "…" + string(runes)
}

func (m *Model) renderBody(w, h int) []string {
	lines := make([]string, 0, h)
	switch {
	case m.ShowHelp:
		for _, k := range m.Msg.HelpKeys {
			lines = append(lines, " "+m.style(ansiBold, PadRight(k[0], 9))+m.style(ansiGray, Truncate(k[1], w-9)))
		}
	case len(m.Items) == 0:
		msg := fmt.Sprintf(m.Msg.EmptySearch, printable(strings.TrimSpace(m.Query)))
		lines = append(lines, " "+m.style(ansiGray, Truncate(msg, w)))
	default:
		end := min(m.Scroll+h, len(m.Items))
		for i := m.Scroll; i < end; i++ {
			lines = append(lines, m.renderRow(m.Items[i], i == m.Cursor, w))
		}
		if note, color := m.rootNote(); note != "" {
			lines = append(lines, " "+m.style(color, Truncate(note, w)))
		}
	}
	for len(lines) < h {
		lines = append(lines, "")
	}
	return lines[:h]
}

// rootNote explains why the tree has nothing below the current folder.
func (m *Model) rootNote() (note, color string) {
	if len(m.Items) != 1 || m.Items[0].Kind != ItemRoot || m.searching() {
		return "", ""
	}
	if err := m.listDir(m.Root).err; err != nil {
		return m.dirErrorMessage(err), ansiRed
	}
	return m.Msg.EmptyFolder, ansiGray
}

func (m *Model) renderRow(item ListItem, selected bool, w int) string {
	if item.Kind == ItemHeading {
		return " " + m.style(ansiGray, Truncate(item.Label, w))
	}

	// Very deep folders keep the branches closest to the name.
	guides := []rune(item.Guides)
	if limit := max(w-20, 3); len(guides) > limit {
		guides = guides[len(guides)-limit:]
	}
	avail := w - len(guides)

	marker := ""
	switch item.Kind {
	case ItemFolder, ItemContext:
		if item.Guides == "" {
			break
		}
		if item.Open {
			marker = "▾ "
		} else if m.hasSubdirs(item.Path) || (m.Store.State.ShowFiles && !m.searching() && m.listFiles(item.Path).total > 0) {
			marker = "▸ "
		}
	case ItemDrive, ItemShortcut, ItemFavorite, ItemRecent:
		marker = "  "
	}
	star := ""
	if item.Favorite && item.Kind != ItemFavorite {
		star = " ★"
	}

	label := Truncate(printable(item.Label), max(avail-DisplayWidth(marker)-DisplayWidth(star), 1))
	used := DisplayWidth(marker) + DisplayWidth(label) + DisplayWidth(star)
	sub := ""
	if room := avail - used - 2; item.Sublabel != "" && room >= 8 {
		sub = truncateLeft(printable(item.Sublabel), room)
	}
	gap := strings.Repeat(" ", max(avail-used-DisplayWidth(sub), 0))

	branches := m.style(ansiGuide, string(guides))
	if selected {
		gutter := " "
		if m.NoColor {
			gutter = ">"
		}
		return gutter + branches + m.style(ansiSelBg, marker+label+star+gap+sub)
	}

	markerColor := ansiAccent
	switch item.Kind {
	case ItemFile, ItemContext:
		markerColor = ansiGuide
		label = m.style(ansiGray, label)
	case ItemRoot:
		label = m.style(ansiBold, label)
	default:
		label = m.highlightMatch(label)
	}
	return " " + branches + m.style(markerColor, marker) + label + m.style(ansiAmber, star) + gap + m.style(ansiGray, sub)
}

// highlightMatch emphasizes the part of label that matches the search.
func (m *Model) highlightMatch(label string) string {
	if !m.searching() {
		return label
	}
	start, end, ok := matchRange(label, m.Query)
	if !ok {
		return label
	}
	return label[:start] + m.style(ansiBold+ansiAmber, label[start:end]) + label[end:]
}

// matchRange finds query inside label ignoring case and accents, returning byte offsets.
func matchRange(label, query string) (start, end int, ok bool) {
	folded := search.Fold(strings.TrimSpace(query))
	if folded == "" {
		return 0, 0, false
	}
	var text strings.Builder
	var offsets []int // byte offset in label for every byte written to text
	for i, r := range label {
		f := search.Fold(string(r))
		text.WriteString(f)
		for range len(f) {
			offsets = append(offsets, i)
		}
	}
	at := strings.Index(text.String(), folded)
	if at < 0 {
		return 0, 0, false
	}
	end = len(label)
	if next := at + len(folded); next < len(offsets) {
		end = offsets[next]
	}
	return offsets[at], end, true
}

func (m *Model) renderMessage(w int) string {
	if m.saveErr != nil {
		return m.style(ansiRed, Truncate("! "+printable(m.saveErr.Error()), w))
	}
	return m.style(ansiAmber, Truncate(m.Toast, w))
}

func (m *Model) renderFooter(w int) string {
	type hint struct{ key, text string }
	help := hint{"?", m.Msg.FooterHelp}
	if m.ShowHelp {
		help.text = m.Msg.FooterClose
	}
	other := hint{"Tab", m.Msg.FooterPlaces}
	if m.Tab == TabPlaces {
		other.text = m.Msg.FooterFolders
	}
	hints := []hint{
		{"Enter", m.Msg.FooterConfirm},
		{"→", m.Msg.FooterOpen},
		{"←", m.Msg.FooterBack},
		other,
	}
	if m.Query != "" {
		// "?" is part of the search text here, and ← has nothing to close.
		hints = []hint{{"Enter", m.Msg.FooterConfirm}, {"→", m.Msg.FooterOpen}}
		help = hint{"Esc", m.Msg.FooterBack}
	}

	const sep = "   "
	width := func(h hint) int { return DisplayWidth(h.key) + 1 + DisplayWidth(h.text) }
	room := w - width(help)
	var parts []string
	for _, h := range hints {
		need := width(h) + len(sep)
		if need > room {
			break
		}
		room -= need
		parts = append(parts, m.style(ansiBold, h.key)+" "+m.style(ansiGray, h.text))
	}
	parts = append(parts, m.style(ansiBold, help.key)+" "+m.style(ansiGray, help.text))
	return strings.Join(parts, sep)
}

// Run launches the interactive full-screen render loop and returns the final model state.
func Run(opts Options) (result *Model, err error) {
	t, err := term.Open()
	if err != nil {
		return nil, err
	}
	defer func() {
		if r := recover(); r != nil {
			_ = t.Close()
			panic(r)
		}
		_ = t.Close()
	}()
	stopSignals := watchSignals(t)
	defer stopSignals()

	w, h := t.Size()
	if opts.Width <= 0 {
		opts.Width = w
	}
	if opts.Height <= 0 {
		opts.Height = h
	}

	m := NewModel(opts)
	for {
		frame := "\x1b[H" + strings.ReplaceAll(m.View(), "\r\n", "\x1b[K\r\n") + "\x1b[K\x1b[J"
		if err := t.WriteString(frame); err != nil {
			return m, err
		}
		if m.Done {
			return m, nil
		}
		ev, err := t.ReadEvent()
		if err != nil {
			return m, err
		}
		if ev.Type == term.KeySuspend {
			if s, ok := t.(interface{ Suspend() error }); ok {
				if serr := s.Suspend(); serr != nil {
					return m, serr
				}
				continue
			}
		}
		m.Update(ev)
		if m.Done {
			return m, nil
		}
	}
}
