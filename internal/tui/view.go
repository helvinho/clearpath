package tui

import (
	"fmt"
	"strings"

	"github.com/helvinho/clearpath/internal/fsnav"
	"github.com/helvinho/clearpath/internal/term"
)

const (
	ansiReset   = "\x1b[0m"
	ansiBold    = "\x1b[1m"
	ansiDim     = "\x1b[2m"
	ansiCyan    = "\x1b[38;5;45m"
	ansiTeal    = "\x1b[38;5;51m"
	ansiGreen   = "\x1b[38;5;114m"
	ansiAmber   = "\x1b[38;5;220m"
	ansiRed     = "\x1b[38;5;203m"
	ansiGray    = "\x1b[38;5;245m"
	ansiBorder  = "\x1b[38;5;240m"
	ansiSelBg   = "\x1b[48;5;24m\x1b[1;97m"
	ansiTabAct  = "\x1b[48;5;31m\x1b[1;97m"
	ansiBadgeBg = "\x1b[48;5;238m\x1b[38;5;252m"
	ansiHideBg  = "\x1b[48;5;130m\x1b[1;97m"
)

func (m *Model) style(code, text string) string {
	if m.NoColor || code == "" {
		return text
	}
	return code + text + ansiReset
}

// View renders the entire screen using \r\n line endings for raw terminal compatibility.
func (m *Model) View() string {
	w := m.Width
	if w < 30 {
		w = 30
	}

	var lines []string
	lines = append(lines, m.renderHeader(w))
	lines = append(lines, m.renderBreadcrumb(w))
	lines = append(lines, m.renderSearch(w))
	lines = append(lines, m.renderTabs(w))
	lines = append(lines, m.style(ansiBorder, strings.Repeat("─", w)))

	bodyLines := m.renderBody(w, m.listHeight())
	lines = append(lines, bodyLines...)

	lines = append(lines, m.renderStatusLine(w))
	lines = append(lines, m.renderFooter(w))

	return strings.Join(lines, "\r\n")
}

func (m *Model) renderHeader(w int) string {
	title := m.style(ansiBold+ansiTeal, "▸ Clear Path")
	tagline := m.style(ansiGray, " · "+m.Msg.AppTagline)

	var badges []string
	if m.Store.State.ShowHidden {
		badges = append(badges, m.style(ansiHideBg, " "+m.Msg.HiddenBadge+" "))
	}
	langBadge := strings.ToUpper(m.Msg.LangCode)
	badges = append(badges, m.style(ansiBadgeBg, " "+langBadge+" "))
	right := strings.Join(badges, " ")

	left := title + tagline
	rightW := DisplayWidth(right)
	availLeft := w - rightW - 1
	if availLeft < 10 {
		left = title
		availLeft = w - rightW - 1
	}
	if DisplayWidth(left) > availLeft && availLeft > 0 {
		left = m.style(ansiBold+ansiTeal, Truncate(StripANSI(left), availLeft))
	}
	gap := w - DisplayWidth(left) - rightW
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m *Model) renderBreadcrumb(w int) string {
	crumb := fsnav.FormatBreadcrumb(m.Cwd, m.HomeDir, w)
	if m.ShowDrive {
		crumb = m.Msg.DrivesHeader
	}
	return m.style(ansiCyan, PadRight(Truncate(crumb, w), w))
}

func (m *Model) renderSearch(w int) string {
	prefix := m.style(ansiBold+ansiTeal, m.Msg.SearchLabel) + " "
	prefixW := DisplayWidth(prefix)
	avail := w - prefixW - 1
	if avail < 6 {
		avail = 6
	}

	if m.Query == "" {
		cursor := m.style(ansiCyan, "█")
		hint := m.style(ansiGray, Truncate(" "+m.Msg.SearchHint, avail))
		return PadRight(prefix+cursor+hint, w)
	}
	q := Truncate(m.Query, avail)
	cursor := m.style(ansiTeal, "█")
	return PadRight(prefix+m.style(ansiBold, q)+cursor, w)
}

func (m *Model) renderTabs(w int) string {
	if strings.TrimSpace(m.Query) != "" {
		label := fmt.Sprintf(" %s (%d) ", m.Msg.ResultsFor, len(m.Items))
		return PadRight(m.style(ansiTabAct, Truncate(label, w)), w)
	}

	tabs := []struct {
		tab   Tab
		label string
	}{
		{TabBrowse, fmt.Sprintf("%s (%d)", m.Msg.TabBrowse, len(m.Entries))},
		{TabShortcuts, fmt.Sprintf("%s (%d)", m.Msg.TabShortcuts, len(m.buildShortcutItems()))},
		{TabRecents, fmt.Sprintf("%s (%d)", m.Msg.TabRecents, len(m.Store.State.Recents))},
	}

	var parts []string
	for _, t := range tabs {
		text := " " + t.label + " "
		if t.tab == m.Tab {
			parts = append(parts, m.style(ansiTabAct, text))
		} else {
			parts = append(parts, m.style(ansiGray, text))
		}
	}
	line := strings.Join(parts, m.style(ansiBorder, "·"))
	if DisplayWidth(line) > w {
		plain := StripANSI(line)
		return Truncate(plain, w)
	}
	return PadRight(line, w)
}

func (m *Model) renderBody(w, h int) []string {
	split := w >= 76
	if !split {
		return m.renderListColumn(w, h)
	}
	leftW := (w * 56) / 100
	if leftW < 34 {
		leftW = 34
	}
	rightW := w - leftW - 3 // " │ "
	if rightW < 24 {
		return m.renderListColumn(w, h)
	}

	left := m.renderListColumn(leftW, h)
	right := m.renderPreviewColumn(rightW, h)
	sep := m.style(ansiBorder, " │ ")

	out := make([]string, h)
	for i := 0; i < h; i++ {
		out[i] = PadRight(left[i], leftW) + sep + PadRight(right[i], rightW)
	}
	return out
}

func (m *Model) renderListColumn(w, h int) []string {
	lines := make([]string, 0, h)

	if len(m.Items) == 0 {
		msg := m.emptyStateMessage()
		lines = append(lines, m.style(ansiGray, PadRight(Truncate(msg, w), w)))
	} else {
		end := m.Scroll + h
		if end > len(m.Items) {
			end = len(m.Items)
		}
		for i := m.Scroll; i < end; i++ {
			lines = append(lines, m.renderItemRow(m.Items[i], i == m.Cursor, w))
		}
	}

	if m.DirErr != nil && m.Tab == TabBrowse && strings.TrimSpace(m.Query) == "" && len(lines) < h {
		errText := m.dirErrorMessage(m.DirErr)
		lines = append(lines, m.style(ansiRed, PadRight(Truncate("! "+errText, w), w)))
	}

	for len(lines) < h {
		lines = append(lines, strings.Repeat(" ", w))
	}
	return lines[:h]
}

func (m *Model) emptyStateMessage() string {
	if q := strings.TrimSpace(m.Query); q != "" {
		return fmt.Sprintf(m.Msg.EmptySearch, q)
	}
	switch m.Tab {
	case TabShortcuts:
		return m.Msg.EmptyShortcuts
	case TabRecents:
		return m.Msg.EmptyRecents
	default:
		if m.DirErr != nil {
			return m.dirErrorMessage(m.DirErr)
		}
		return m.Msg.EmptyFolder
	}
}

func (m *Model) renderItemRow(item ListItem, selected bool, w int) string {
	prefix := "  "
	if selected {
		prefix = "▸ "
	}

	icon := "· "
	iconColor := ansiCyan
	switch item.Kind {
	case ItemCurrentDir:
		icon = "✓ "
		iconColor = ansiGreen
	case ItemParentDir:
		icon = "↩ "
		iconColor = ansiAmber
	case ItemSwitchDrive, ItemDrive:
		icon = "⊞ "
		iconColor = ansiAmber
	case ItemRecent:
		icon = "↺ "
		iconColor = ansiGray
	default:
		if item.Favorite {
			icon = "★ "
			iconColor = ansiAmber
		} else if item.Hidden {
			icon = "· "
			iconColor = ansiGray
		} else {
			icon = "● "
			iconColor = ansiCyan
		}
	}

	tag := ""
	showTag := strings.TrimSpace(m.Query) != "" || m.Tab == TabShortcuts || m.Tab == TabRecents
	if showTag && item.Sublabel != "" && w >= 38 {
		tag = " " + item.Sublabel
	}

	tagW := DisplayWidth(tag)
	labelAvail := w - DisplayWidth(prefix) - DisplayWidth(icon) - tagW
	if labelAvail < 6 {
		tag = ""
		tagW = 0
		labelAvail = w - DisplayWidth(prefix) - DisplayWidth(icon)
	}
	label := Truncate(item.Label, labelAvail)
	pad := w - DisplayWidth(prefix) - DisplayWidth(icon) - DisplayWidth(label) - tagW
	if pad < 0 {
		pad = 0
	}

	if selected {
		plain := prefix + icon + label + strings.Repeat(" ", pad) + tag
		return m.style(ansiSelBg, Truncate(plain, w))
	}

	labelColor := ""
	if item.Hidden {
		labelColor = ansiGray
	} else if item.Kind == ItemCurrentDir {
		labelColor = ansiGreen
	}
	tagStyled := ""
	if tag != "" {
		tagStyled = m.style(ansiGray, tag)
	}
	return prefix + m.style(iconColor, icon) + m.style(labelColor, label) + strings.Repeat(" ", pad) + tagStyled
}

func (m *Model) renderPreviewColumn(w, h int) []string {
	lines := make([]string, 0, h)
	lines = append(lines, m.style(ansiBold+ansiTeal, PadRight(Truncate(m.Msg.PreviewTitle, w), w)))

	item, ok := m.selectedItem()
	if !ok {
		lines = append(lines, m.style(ansiGray, PadRight(Truncate(m.Msg.PreviewSelectHint, w), w)))
		for len(lines) < h {
			lines = append(lines, strings.Repeat(" ", w))
		}
		return lines[:h]
	}

	switch item.Kind {
	case ItemSwitchDrive:
		lines = append(lines, m.style(ansiGray, PadRight(Truncate(m.Msg.PreviewDriveHint, w), w)))
		for _, drive := range m.Drives {
			if len(lines) >= h {
				break
			}
			lines = append(lines, m.style(ansiAmber, PadRight(Truncate("⊞ "+drive, w), w)))
		}
	default:
		if item.Path != "" {
			crumb := fsnav.FormatBreadcrumb(item.Path, m.HomeDir, w)
			lines = append(lines, m.style(ansiGray, PadRight(Truncate(crumb, w), w)))
		}
		switch item.Kind {
		case ItemCurrentDir:
			lines = append(lines, m.style(ansiGreen, PadRight(Truncate(m.Msg.PreviewCurrentHint, w), w)))
		case ItemParentDir:
			lines = append(lines, m.style(ansiAmber, PadRight(Truncate(m.Msg.PreviewParentHint, w), w)))
		}
		if item.Visits == 1 {
			lines = append(lines, m.style(ansiGray, PadRight(Truncate(m.Msg.PreviewVisitOne, w), w)))
		} else if item.Visits > 1 {
			lines = append(lines, m.style(ansiGray, PadRight(Truncate(fmt.Sprintf(m.Msg.PreviewVisits, item.Visits), w), w)))
		}

		if item.Path != "" && len(lines) < h {
			prev := m.getPreview(item.Path)
			if prev.Err != nil {
				lines = append(lines, m.style(ansiRed, PadRight(Truncate(m.Msg.PreviewUnreadable, w), w)))
			} else if prev.DirCount == 0 && prev.FileCount == 0 {
				lines = append(lines, m.style(ansiGray, PadRight(Truncate(m.Msg.PreviewEmpty, w), w)))
			} else {
				summary := fmt.Sprintf(m.Msg.PreviewSummary, prev.DirCount, prev.FileCount)
				if prev.Truncated {
					summary = fmt.Sprintf(m.Msg.PreviewSummaryMore, prev.DirCount, prev.FileCount)
				}
				lines = append(lines, m.style(ansiCyan, PadRight(Truncate(summary, w), w)))
				for _, entry := range prev.Items {
					if len(lines) >= h {
						break
					}
					if entry.IsDir {
						lines = append(lines, m.style(ansiCyan, "● ")+Truncate(entry.Name, w-2))
					} else {
						lines = append(lines, m.style(ansiGray, "· "+Truncate(entry.Name, w-2)))
					}
				}
			}
		}
	}

	for len(lines) < h {
		lines = append(lines, strings.Repeat(" ", w))
	}
	return lines[:h]
}

func (m *Model) renderStatusLine(w int) string {
	if m.Toast != "" {
		return m.style(ansiAmber, PadRight(Truncate("● "+m.Toast, w), w))
	}
	if m.saveErr != nil {
		return m.style(ansiRed, PadRight(Truncate("! "+m.saveErr.Error(), w), w))
	}
	return m.style(ansiBorder, strings.Repeat("─", w))
}

func (m *Model) renderFooter(w int) string {
	items := []string{
		"↑↓ " + m.Msg.FooterMove,
		"→ " + m.Msg.FooterOpen,
		"← " + m.Msg.FooterBack,
		"Enter " + m.Msg.FooterConfirm,
		"Tab " + m.Msg.FooterTabs,
		"Ctrl+F " + m.Msg.FooterFav,
		"Ctrl+O " + m.Msg.FooterHidden,
		"Ctrl+L " + m.Msg.FooterLang,
		"Esc " + m.Msg.FooterQuit,
	}
	sep := " · "
	var built strings.Builder
	for i, it := range items {
		add := it
		if i > 0 {
			add = sep + it
		}
		if DisplayWidth(built.String())+DisplayWidth(add) > w {
			break
		}
		built.WriteString(add)
	}
	return m.style(ansiGray, PadRight(built.String(), w))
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
		frame := "\x1b[H" + m.View() + "\x1b[J"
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
