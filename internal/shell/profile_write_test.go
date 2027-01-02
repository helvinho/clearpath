package shell

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestProfileRewriteKeepsModeSymlinkAndNoBackup(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permissions and symlinks")
	}
	home, dotfiles := t.TempDir(), t.TempDir()
	target := filepath.Join(dotfiles, "zshrc")
	const original = "export TOKEN=abc\n"
	if err := os.WriteFile(target, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(home, ".zshrc")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	opts := Options{Shell: "zsh", HomeDir: home, BinaryPath: "/tmp/clearpath"}

	check := func(step string) {
		t.Helper()
		info, err := os.Lstat(link)
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("%s: symlink was replaced (%v)", step, err)
		}
		info, err = os.Stat(target)
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("%s: mode = %v, %v", step, info.Mode().Perm(), err)
		}
		entries, err := os.ReadDir(home)
		if err != nil || len(entries) != 1 {
			t.Fatalf("%s: backup left behind: %v, %v", step, entries, err)
		}
	}

	if _, err := Setup(opts); err != nil {
		t.Fatal(err)
	}
	check("setup")
	if _, err := Uninstall(opts); err != nil {
		t.Fatal(err)
	}
	check("uninstall")
	if data, _ := os.ReadFile(target); string(data) != original {
		t.Fatalf("content = %q, want %q", data, original)
	}
}

func TestFailedProfileWriteKeepsBackup(t *testing.T) {
	// A directory in place of the profile makes the final write fail.
	path := filepath.Join(t.TempDir(), ".zshrc")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	err := writeProfile(path, "old content", "new content")
	if err == nil || !strings.Contains(err.Error(), "clearpath-backup-") {
		t.Fatalf("error should point to the backup, got %v", err)
	}
	matches, _ := filepath.Glob(path + ".clearpath-backup-*")
	if len(matches) != 1 {
		t.Fatalf("backups = %v", matches)
	}
	if data, _ := os.ReadFile(matches[0]); string(data) != "old content" {
		t.Fatalf("backup content = %q", data)
	}
}
