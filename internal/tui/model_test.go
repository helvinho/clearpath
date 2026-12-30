package tui

import (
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

func TestModelNavigationAndConfirm(t *testing.T) {
	home, cfgDir := setupTestTree(t)
	st := store.New(cfgDir)
	m := NewModel(Options{
		StartDir: home,
		HomeDir:  home,
		Store:    st,
		NoColor:  true,
		Width:    100,
		Height:   24,
	})

	// First visible subfolder should be pre-selected ("Área de Trabalho").
	item, ok := m.selectedItem()
	if !ok || item.Kind != ItemFolder {
		t.Fatalf("expected initial selection to be a folder, got %+v", item)
	}

	// Move to Projetos and dive inside with Right arrow.
	for i, it := range m.Items {
		if it.Label == "Projetos" {
			m.Cursor = i
			break
		}
	}
	m.Update(term.KeyEvent{Type: term.KeyRight})
	if m.Cwd != filepath.Join(home, "Projetos") {
		t.Fatalf("expected cwd Projetos, got %s", m.Cwd)
	}
	// After diving deeper, cursor resets to "Entrar nesta pasta".
	cur, _ := m.selectedItem()
	if cur.Kind != ItemCurrentDir {
		t.Fatalf("expected cursor on ItemCurrentDir after dive, got %+v", cur)
	}

	// Pressing Left goes back up and selects Projetos.
	m.Update(term.KeyEvent{Type: term.KeyLeft})
	if m.Cwd != home {
		t.Fatalf("expected cwd home after Left, got %s", m.Cwd)
	}
	sel, _ := m.selectedItem()
	if sel.Label != "Projetos" {
		t.Fatalf("expected Projetos re-selected after going up, got %q", sel.Label)
	}

	// Pressing Enter immediately confirms the selected folder.
	m.Update(term.KeyEvent{Type: term.KeyEnter})
	if !m.Done || !m.Confirmed || m.ResultPath != filepath.Join(home, "Projetos") {
		t.Fatalf("unexpected confirm state: done=%v confirmed=%v path=%q", m.Done, m.Confirmed, m.ResultPath)
	}
}

func TestModelUnifiedAccentInsensitiveSearch(t *testing.T) {
	home, cfgDir := setupTestTree(t)
	st := store.New(cfgDir)
	m := NewModel(Options{
		StartDir: home,
		HomeDir:  home,
		Store:    st,
		NoColor:  true,
		Width:    100,
		Height:   24,
	})

	for _, r := range "musica" {
		m.Update(term.KeyEvent{Type: term.KeyRune, Rune: r})
	}
	sel, ok := m.selectedItem()
	if !ok || sel.Path != filepath.Join(home, "Músicas") {
		t.Fatalf("expected Músicas match for 'musica', got %+v (all=%+v)", sel, m.Items)
	}

	// First Esc clears query; second Esc cancels.
	m.Update(term.KeyEvent{Type: term.KeyEsc})
	if m.Done || m.Query != "" {
		t.Fatalf("first Esc should clear query without exiting")
	}
	m.Update(term.KeyEvent{Type: term.KeyEsc})
	if !m.Done || !m.Canceled {
		t.Fatalf("second Esc should cancel and exit")
	}
}

func TestModelFavoritesHiddenLanguageAndView(t *testing.T) {
	home, cfgDir := setupTestTree(t)
	st := store.New(cfgDir)
	m := NewModel(Options{
		StartDir: home,
		HomeDir:  home,
		Store:    st,
		NoColor:  true,
		Width:    100,
		Height:   24,
	})

	// Favorite current selection.
	m.Update(term.KeyEvent{Type: term.KeyCtrlF})
	if len(st.State.Favorites) != 1 {
		t.Fatalf("expected 1 favorite after Ctrl+F, got %+v", st.State.Favorites)
	}

	// Toggle hidden folders on.
	m.Update(term.KeyEvent{Type: term.KeyCtrlO})
	if !st.State.ShowHidden {
		t.Fatalf("expected ShowHidden true after Ctrl+O")
	}
	foundConfig := false
	for _, it := range m.Items {
		if it.Label == ".config" {
			foundConfig = true
			break
		}
	}
	if !foundConfig {
		t.Fatalf("expected .config visible after Ctrl+O")
	}

	// Toggle language PT -> EN.
	m.Update(term.KeyEvent{Type: term.KeyCtrlL})
	if m.Msg.LangCode != "en" || st.State.Language != "en" {
		t.Fatalf("expected language switched to en, got %q/%q", m.Msg.LangCode, st.State.Language)
	}

	// Render wide and narrow views and verify \r\n endings and non-empty output.
	wide := m.View()
	if !strings.Contains(wide, "\r\n") || !strings.Contains(wide, "│") {
		t.Fatalf("expected split view with CRLF line endings")
	}
	m.Update(term.KeyEvent{Type: term.KeyResize, Width: 60, Height: 20})
	narrow := m.View()
	if strings.Contains(narrow, "│") {
		t.Fatalf("expected single-column view on narrow terminal")
	}
}

func TestModelRecursiveSubfolderSearch(t *testing.T) {
	home, cfgDir := setupTestTree(t)
	nested := filepath.Join(home, "Documentos", "Trabalho", "Contratos")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	otherDir := t.TempDir()

	st := store.New(cfgDir)
	m := NewModel(Options{
		StartDir: otherDir,
		HomeDir:  home,
		Store:    st,
		NoColor:  true,
		Width:    100,
		Height:   24,
	})

	for _, r := range "contratos" {
		m.Update(term.KeyEvent{Type: term.KeyRune, Rune: r})
	}
	sel, ok := m.selectedItem()
	if !ok || sel.Path != nested {
		t.Fatalf("expected nested folder %s to be found from %s, got %+v (all=%+v)", nested, otherDir, sel, m.Items)
	}
	if sel.Sublabel != "Trabalho" {
		t.Fatalf("expected parent label 'Trabalho', got %q", sel.Sublabel)
	}
}
