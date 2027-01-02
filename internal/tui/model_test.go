package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/helvinho/clearpath/internal/store"
	"github.com/helvinho/clearpath/internal/term"
)

func setupTestTree(t *testing.T) (home string, cfgDir string) {
	t.Helper()
	home = t.TempDir()
	cfgDir = t.TempDir()
	for _, rel := range []string{
		"Downloads",
		"Músicas",
		"Área de Trabalho",
		"Projetos/Clear Path",
		"Projetos/Web",
		".config",
	} {
		if err := os.MkdirAll(filepath.Join(home, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return home, cfgDir
}

func newTestModel(start, home, cfgDir string) *Model {
	return NewModel(Options{
		StartDir: start,
		HomeDir:  home,
		Store:    store.New(cfgDir),
		NoColor:  true,
		Width:    100,
		Height:   24,
		Drives:   []string{},
	})
}

func press(m *Model, keys ...term.KeyType) {
	for _, k := range keys {
		m.Update(term.KeyEvent{Type: k})
	}
}

func typeText(m *Model, text string) {
	for _, r := range text {
		m.Update(term.KeyEvent{Type: term.KeyRune, Rune: r})
	}
}

func mustSelect(t *testing.T, m *Model, path string) {
	t.Helper()
	if !m.selectPath(path) {
		t.Fatalf("%s is not listed: %+v", path, m.Items)
	}
}

func wantSelected(t *testing.T, m *Model, path string) {
	t.Helper()
	if got := m.selectedPath(); !samePath(got, path) {
		t.Fatalf("selected %q, want %q", got, path)
	}
}

func writeFiles(t *testing.T, dir string, n int) {
	t.Helper()
	for i := range n {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("file%02d.txt", i)), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStartsOnCurrentFolder(t *testing.T) {
	home, cfg := setupTestTree(t)
	m := newTestModel(home, home, cfg)
	wantSelected(t, m, home)
	press(m, term.KeyEnter)
	if !m.Confirmed || m.ResultPath != home {
		t.Fatalf("Enter right after opening should stay in %s, got %q", home, m.ResultPath)
	}
}

func TestTreeExpandCollapseAndConfirm(t *testing.T) {
	home, cfg := setupTestTree(t)
	m := newTestModel(home, home, cfg)
	projects := filepath.Join(home, "Projetos")
	rows := len(m.Items)

	mustSelect(t, m, projects)
	press(m, term.KeyRight)
	if len(m.Items) != rows+2 || m.Root != home {
		t.Fatalf("→ should expand in place: root=%s items=%+v", m.Root, m.Items)
	}
	wantSelected(t, m, projects)

	press(m, term.KeyRight)
	wantSelected(t, m, filepath.Join(projects, "Clear Path"))
	press(m, term.KeyLeft)
	wantSelected(t, m, projects)
	press(m, term.KeyLeft)
	if len(m.Items) != rows {
		t.Fatalf("← should collapse the open folder, got %+v", m.Items)
	}
	wantSelected(t, m, projects)

	press(m, term.KeyEnter)
	if !m.Done || !m.Confirmed || m.ResultPath != projects {
		t.Fatalf("unexpected confirm state: %v %v %q", m.Done, m.Confirmed, m.ResultPath)
	}
}

func TestLeftOnRootGoesUp(t *testing.T) {
	home, cfg := setupTestTree(t)
	projects := filepath.Join(home, "Projetos")
	m := newTestModel(projects, home, cfg)
	press(m, term.KeyLeft)
	if !samePath(m.Root, home) {
		t.Fatalf("root = %s, want %s", m.Root, home)
	}
	wantSelected(t, m, projects)
}

func TestLeafFolderDoesNotOpen(t *testing.T) {
	home, cfg := setupTestTree(t)
	m := newTestModel(home, home, cfg)
	downloads := filepath.Join(home, "Downloads")
	mustSelect(t, m, downloads)
	press(m, term.KeyRight)
	if m.Toast != m.Msg.ToastNoSubfolders || m.Root != home {
		t.Fatalf("expected a hint on a leaf folder, got toast=%q root=%s", m.Toast, m.Root)
	}
	wantSelected(t, m, downloads)
}

func TestDriveRootOffersDrives(t *testing.T) {
	home, cfg := setupTestTree(t)
	root := filepath.VolumeName(home) + string(filepath.Separator)
	other := t.TempDir()
	m := NewModel(Options{StartDir: root, HomeDir: home, Store: store.New(cfg), Drives: []string{root, other}})
	press(m, term.KeyLeft)
	if !m.ShowDrive {
		t.Fatal("← at the filesystem root should list the drives")
	}
	wantSelected(t, m, root)
	press(m, term.KeyDown, term.KeyRight)
	if m.ShowDrive || !samePath(m.Root, other) {
		t.Fatalf("→ should open the drive, got root=%s", m.Root)
	}
}

func TestSearchIgnoresAccentsAndEscClears(t *testing.T) {
	home, cfg := setupTestTree(t)
	m := newTestModel(home, home, cfg)
	typeText(m, "musica")
	wantSelected(t, m, filepath.Join(home, "Músicas"))

	press(m, term.KeyEsc)
	if m.Done || m.Query != "" {
		t.Fatal("first Esc should clear the search without exiting")
	}
	press(m, term.KeyEsc)
	if !m.Done || !m.Canceled {
		t.Fatal("second Esc should cancel and exit")
	}
}

func TestSearchKeepsTreeContext(t *testing.T) {
	home, cfg := setupTestTree(t)
	m := newTestModel(home, home, cfg)
	typeText(m, "web")
	web := filepath.Join(home, "Projetos", "Web")
	wantSelected(t, m, web)

	var kinds []ItemKind
	for _, it := range m.Items {
		kinds = append(kinds, it.Kind)
	}
	if fmt.Sprint(kinds) != fmt.Sprint([]ItemKind{ItemContext, ItemContext, ItemFolder}) {
		t.Fatalf("expected home › Projetos › Web, got %+v", m.Items)
	}
	// The cursor never stops on context rows.
	press(m, term.KeyUp)
	wantSelected(t, m, web)

	// → leaves the search with the match revealed in the full tree.
	press(m, term.KeyRight)
	if m.Query != "" || m.Root != home {
		t.Fatalf("expected full tree at %s, got query=%q root=%s", home, m.Query, m.Root)
	}
	wantSelected(t, m, web)
}

func TestSearchReachesOtherPlaces(t *testing.T) {
	home, cfg := setupTestTree(t)
	nested := filepath.Join(home, "Documentos", "Trabalho", "Contratos")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	m := newTestModel(t.TempDir(), home, cfg)
	typeText(m, "contratos")
	wantSelected(t, m, nested)
	item, _ := m.selectedItem()
	if want := filepath.Join("~", "Documentos", "Trabalho"); item.Sublabel != want {
		t.Fatalf("location = %q, want %q", item.Sublabel, want)
	}
}

func TestSearchWithoutMatches(t *testing.T) {
	home, cfg := setupTestTree(t)
	m := newTestModel(home, home, cfg)
	typeText(m, "zzzzqqq")
	if !strings.Contains(m.View(), "zzzzqqq") || m.matchCount != 0 {
		t.Fatalf("expected an empty search message, got:\n%s", m.View())
	}
	press(m, term.KeyEnter, term.KeyRight, term.KeyUp, term.KeyDown, term.KeyEnd, term.KeyCtrlF)
	if m.Done {
		t.Fatal("Enter with no match should not exit")
	}
}

func TestPlacesGroupsFavoritesRecentsAndShortcuts(t *testing.T) {
	home, cfg := setupTestTree(t)
	m := newTestModel(home, home, cfg)
	web := filepath.Join(home, "Projetos", "Web")
	clear := filepath.Join(home, "Projetos", "Clear Path")
	m.Store.ToggleFavorite(web)
	m.Store.RecordVisit(web)
	m.Store.RecordVisit(clear)

	press(m, term.KeyTab)
	var got []string
	for _, it := range m.Items {
		if it.Kind == ItemHeading {
			got = append(got, it.Label)
		}
	}
	want := []string{m.Msg.PlacesFavorites, m.Msg.PlacesRecents, m.Msg.PlacesShortcuts}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("headings = %v, want %v", got, want)
	}
	wantSelected(t, m, web)
	// The favorite is not repeated among the recents.
	press(m, term.KeyDown)
	wantSelected(t, m, clear)

	press(m, term.KeyTab)
	if m.Tab != TabBrowse {
		t.Fatal("Tab should return to the tree")
	}
}

func TestHiddenToggleKeepsSelection(t *testing.T) {
	home, cfg := setupTestTree(t)
	m := newTestModel(home, home, cfg)
	projects := filepath.Join(home, "Projetos")
	mustSelect(t, m, projects)
	press(m, term.KeyCtrlO)
	wantSelected(t, m, projects)

	// Hiding the selected folder falls back to its parent.
	mustSelect(t, m, filepath.Join(home, ".config"))
	press(m, term.KeyCtrlO)
	wantSelected(t, m, home)
}

func TestFilesAreListedButNotSelectable(t *testing.T) {
	home, cfg := setupTestTree(t)
	downloads := filepath.Join(home, "Downloads")
	writeFiles(t, downloads, maxTreeFiles+3)
	m := newTestModel(home, home, cfg)
	press(m, term.KeyCtrlT)
	if !m.Store.State.ShowFiles {
		t.Fatal("Ctrl+T should turn files on")
	}
	mustSelect(t, m, downloads)
	press(m, term.KeyRight)
	view := m.View()
	if !strings.Contains(view, "file00.txt") || !strings.Contains(view, fmt.Sprintf(m.Msg.MoreFiles, 3)) {
		t.Fatalf("expected capped file list, got:\n%s", view)
	}
	press(m, term.KeyDown)
	if item, ok := m.selectedItem(); !ok || item.Kind != ItemFolder {
		t.Fatalf("cursor should skip files, got %+v", item)
	}
}

func TestTrailingFilesScrollIntoView(t *testing.T) {
	home, cfg := setupTestTree(t)
	writeFiles(t, home, 4)
	m := newTestModel(home, home, cfg)
	m.Update(term.KeyEvent{Type: term.KeyResize, Width: 60, Height: 10})
	press(m, term.KeyCtrlT, term.KeyEnd)
	if !strings.Contains(m.View(), "file03.txt") {
		t.Fatalf("last file is unreachable:\n%s", m.View())
	}
	press(m, term.KeyHome)
	wantSelected(t, m, home)
}

func TestFavoriteAndLanguage(t *testing.T) {
	home, cfg := setupTestTree(t)
	m := newTestModel(home, home, cfg)
	projects := filepath.Join(home, "Projetos")
	mustSelect(t, m, projects)
	press(m, term.KeyCtrlF)
	if !m.Store.IsFavorite(projects) || !strings.Contains(m.View(), "Projetos ★") {
		t.Fatalf("expected a favorite star:\n%s", m.View())
	}
	press(m, term.KeyCtrlL)
	if m.Msg.LangCode != "en" || m.Store.State.Language != "en" {
		t.Fatalf("expected English, got %q/%q", m.Msg.LangCode, m.Store.State.Language)
	}
	wantSelected(t, m, projects)
}

func TestHelpScreen(t *testing.T) {
	home, cfg := setupTestTree(t)
	m := newTestModel(home, home, cfg)
	typeText(m, "?")
	if !m.ShowHelp || !strings.Contains(m.View(), "Ctrl+T") {
		t.Fatalf("? should open the help screen:\n%s", m.View())
	}
	press(m, term.KeyEsc)
	if m.ShowHelp || m.Done {
		t.Fatal("any key should only close the help screen")
	}
}

func TestViewFitsTheTerminal(t *testing.T) {
	home, cfg := setupTestTree(t)
	deep := filepath.Join(home, "Projetos", strings.Repeat("nome-comprido-", 6), "b", "c", "d", "e", "f", "g", "h")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	m := newTestModel(home, home, cfg)
	for p := filepath.Dir(deep); !samePath(p, home); p = filepath.Dir(p) {
		m.open[pathKey(p)] = true
	}
	m.rebuild("")
	check := func(what string) {
		t.Helper()
		lines := strings.Split(m.View(), "\r\n")
		if len(lines) != m.Height {
			t.Errorf("%s %dx%d: %d lines", what, m.Width, m.Height, len(lines))
		}
		for _, line := range lines {
			if DisplayWidth(line) >= m.Width {
				t.Errorf("%s %dx%d: line too wide (%d): %q", what, m.Width, m.Height, DisplayWidth(line), line)
			}
		}
	}
	for _, size := range [][2]int{{120, 40}, {80, 24}, {46, 20}, {30, 8}} {
		m.Update(term.KeyEvent{Type: term.KeyResize, Width: size[0], Height: size[1]})
		check("tree")
		typeText(m, "h")
		check("search")
		press(m, term.KeyEsc, term.KeyTab)
		check("places")
		press(m, term.KeyTab)
		typeText(m, "?")
		check("help")
		press(m, term.KeyEsc)
	}
}

func TestNamesCannotInjectEscapes(t *testing.T) {
	if got := printable("a\x1b[2Jb\xc2\x9bc"); got != "a?[2Jb?c" {
		t.Fatalf("printable = %q", got)
	}
}

func TestMatchRange(t *testing.T) {
	label := "Minhas Músicas"
	start, end, ok := matchRange(label, "musi")
	if !ok || label[start:end] != "Músi" {
		t.Fatalf("matchRange = %d:%d %v", start, end, ok)
	}
	if _, _, ok := matchRange(label, "xyz"); ok {
		t.Fatal("unexpected match")
	}
}
