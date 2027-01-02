package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/helvinho/clearpath/internal/shell"
	"github.com/helvinho/clearpath/internal/store"
)

// setupPurge builds a throwaway home with Clear Path installed, so the tests
// never touch the real profile, settings or binary.
func setupPurge(t *testing.T, answer string) (profile, cfg, exe string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "AppData", "Local"))
	t.Setenv("OneDrive", "")
	cfg = filepath.Join(home, "config", "clearpath")
	t.Setenv(store.ConfigDirEnv, cfg)

	st := store.New(cfg)
	if err := st.Update(func(fresh *store.Store) { fresh.SetLanguage("en") }); err != nil {
		t.Fatal(err)
	}
	exe = filepath.Join(home, "bin", "clearpath")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	res, err := shell.Setup(shell.Options{BinaryPath: exe})
	if err != nil || len(res.Updated) == 0 {
		t.Fatalf("setup = %+v, %v", res, err)
	}
	profile = res.Updated[0].Path

	oldIn, oldExe := stdin, executablePath
	stdin = strings.NewReader(answer)
	executablePath = func() (string, error) { return exe, nil }
	t.Cleanup(func() { stdin, executablePath = oldIn, oldExe })
	return profile, cfg, exe
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func hooked(t *testing.T, profile string) bool {
	t.Helper()
	data, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Contains(string(data), shell.MarkerStart)
}

func TestPurgeNeedsConfirmation(t *testing.T) {
	for _, answer := range []string{"", "\n", "n\n"} {
		profile, cfg, exe := setupPurge(t, answer)
		var out, errBuf bytes.Buffer
		if code := run([]string{"uninstall", "--purge"}, &out, &errBuf); code != 1 {
			t.Fatalf("answer %q: exit %d, %s", answer, code, errBuf.String())
		}
		if !hooked(t, profile) || !exists(cfg) || !exists(exe) {
			t.Fatalf("answer %q should not remove anything", answer)
		}
	}
}

func TestPurgeRemovesEverything(t *testing.T) {
	for _, args := range [][]string{{"uninstall", "--purge"}, {"uninstall", "--purge", "--yes"}} {
		answer := "y\n"
		if len(args) == 3 {
			answer = ""
		}
		profile, cfg, exe := setupPurge(t, answer)
		var out, errBuf bytes.Buffer
		if code := run(args, &out, &errBuf); code != 0 {
			t.Fatalf("%v: exit %d, %s", args, code, errBuf.String())
		}
		if hooked(t, profile) || exists(cfg) {
			t.Fatalf("%v: integration or settings left behind", args)
		}
		// Windows cannot delete a running program, so it is only mentioned.
		if exists(exe) != (runtime.GOOS == "windows") || !strings.Contains(out.String(), exe) {
			t.Fatalf("%v: unexpected binary state:\n%s", args, out.String())
		}
	}
}

func TestPurgeSparesUnknownExecutables(t *testing.T) {
	_, _, exe := setupPurge(t, "")
	other := filepath.Join(filepath.Dir(exe), "other-program")
	if err := os.Rename(exe, other); err != nil {
		t.Fatal(err)
	}
	executablePath = func() (string, error) { return other, nil }
	var out, errBuf bytes.Buffer
	if code := run([]string{"uninstall", "--purge", "-y"}, &out, &errBuf); code != 0 {
		t.Fatalf("exit %d, %s", code, errBuf.String())
	}
	if !exists(other) {
		t.Fatal("only a binary named clearpath may be deleted")
	}
}

func TestUninstallArguments(t *testing.T) {
	profile, cfg, exe := setupPurge(t, "y\n")
	for _, args := range [][]string{{"uninstall", "--purge", "--shell", "zsh"}, {"uninstall", "--purgee"}} {
		var out, errBuf bytes.Buffer
		if code := run(args, &out, &errBuf); code != 2 {
			t.Fatalf("%v: exit %d, want 2", args, code)
		}
	}
	if !hooked(t, profile) {
		t.Fatal("invalid arguments should not remove the integration")
	}
	var out, errBuf bytes.Buffer
	if code := run([]string{"uninstall"}, &out, &errBuf); code != 0 {
		t.Fatalf("plain uninstall: exit %d, %s", code, errBuf.String())
	}
	if hooked(t, profile) || !exists(cfg) || !exists(exe) {
		t.Fatal("plain uninstall should remove only the integration")
	}
}
