package fsnav

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestListDirsAndFiles(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"Beta", "alpha", ".hidden", "Músicas"} {
		if err := os.Mkdir(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "readme.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Symlink to a directory should be listed too.
	target := filepath.Join(root, "alpha")
	if err := os.Symlink(target, filepath.Join(root, "link-alpha")); err != nil {
		t.Fatalf("symlink failed: %v", err)
	}

	dirs, err := ListDirs(root, false)
	if err != nil {
		t.Fatalf("ListDirs failed: %v", err)
	}
	if len(dirs) != 4 {
		t.Fatalf("expected 4 visible dirs (alpha, Beta, link-alpha, Músicas), got %d: %+v", len(dirs), dirs)
	}
	if dirs[0].Name != "alpha" || dirs[1].Name != "Beta" {
		t.Fatalf("expected case-insensitive sort, got %+v", dirs)
	}

	allDirs, err := ListDirs(root, true)
	if err != nil {
		t.Fatalf("ListDirs(showHidden=true) failed: %v", err)
	}
	if len(allDirs) != 5 {
		t.Fatalf("expected 5 dirs including .hidden, got %d", len(allDirs))
	}

	if err := os.WriteFile(filepath.Join(root, "Agenda.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	files, total, err := ListFiles(root, false, 1)
	if err != nil || total != 2 || len(files) != 1 || files[0] != "Agenda.txt" {
		t.Fatalf("ListFiles = %v, %d, %v", files, total, err)
	}
}

func TestMayHaveSubdirs(t *testing.T) {
	root := t.TempDir()
	if MayHaveSubdirs(root, "", false) {
		t.Fatal("empty folder should not look expandable")
	}
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if MayHaveSubdirs(root, "", false) {
			t.Fatal("hidden subfolders should not count while they are hidden")
		}
	}
	if !MayHaveSubdirs(root, "", true) {
		t.Fatal("hidden subfolders should count when shown")
	}
}

func TestDisplayPath(t *testing.T) {
	home := filepath.Join(t.TempDir(), "ana")
	cases := map[string]string{
		home:                        "~",
		filepath.Join(home, "Docs"): filepath.Join("~", "Docs"),
		home + "-old":               home + "-old",
	}
	for in, want := range cases {
		if got := DisplayPath(in, home); got != want {
			t.Errorf("DisplayPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSystemShortcutsAndBreadcrumb(t *testing.T) {
	home := t.TempDir()
	for _, sub := range []string{"Desktop", "Downloads", "Documentos", "Projetos"} {
		if err := os.Mkdir(filepath.Join(home, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	shortcuts := SystemShortcutsForHome(home, "pt")
	if len(shortcuts) != 5 {
		t.Fatalf("expected 5 shortcuts (Home + 4 folders), got %d: %+v", len(shortcuts), shortcuts)
	}

	crumb := FormatBreadcrumb(filepath.Join(home, "Projetos", "Clear Path"), home, 80)
	if crumb != "~ › Projetos › Clear Path" {
		t.Fatalf("unexpected breadcrumb: %q", crumb)
	}
	short := FormatBreadcrumb(filepath.Join(home, "MuitoLongo", "Projetos", "Clear Path"), home, 22)
	if len([]rune(short)) > 22 {
		t.Fatalf("truncated breadcrumb exceeded width 22: %q (%d runes)", short, len([]rune(short)))
	}
}

func TestParentDir(t *testing.T) {
	dir := filepath.Join("a", "b", "c")
	want := filepath.Join("a", "b")
	parent, has := ParentDir(dir)
	if !has || parent != want {
		t.Fatalf("ParentDir(%s) = (%q, %v), want (%s, true)", dir, parent, has, want)
	}
	root := "/"
	if runtime.GOOS == "windows" {
		root = `C:\`
	}
	if _, hasRoot := ParentDir(root); hasRoot {
		t.Fatalf("ParentDir(%s) should have no parent", root)
	}
}
