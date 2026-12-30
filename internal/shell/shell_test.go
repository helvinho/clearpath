package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupIdempotentAndUninstall(t *testing.T) {
	home := t.TempDir()
	zshrc := filepath.Join(home, ".zshrc")
	orig := "export PATH=\"$HOME/.local/bin:$PATH\"\n"
	if err := os.WriteFile(zshrc, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	opts := Options{
		Shell:      "zsh",
		BinaryPath: "/usr/local/bin/clearpath",
		HomeDir:    home,
		OS:         "darwin",
	}

	res, err := Setup(opts)
	if err != nil {
		t.Fatalf("first Setup failed: %v", err)
	}
	if len(res.Updated) != 1 || !res.Updated[0].Installed {
		t.Fatalf("expected 1 installed zsh profile, got %+v", res.Updated)
	}

	// Running Setup twice must remain idempotent (single marker pair).
	if _, err := Setup(opts); err != nil {
		t.Fatalf("second Setup failed: %v", err)
	}
	data, _ := os.ReadFile(zshrc)
	text := string(data)
	if strings.Count(text, MarkerStart) != 1 || strings.Count(text, MarkerEnd) != 1 {
		t.Fatalf("expected exactly 1 marker pair, got:\n%s", text)
	}
	if !strings.Contains(text, orig) {
		t.Fatalf("original .zshrc content lost:\n%s", text)
	}

	// Status should report installed.
	profiles, err := DetectProfiles(opts)
	if err != nil || len(profiles) != 1 || !profiles[0].Installed {
		t.Fatalf("expected profile installed, got %+v (err=%v)", profiles, err)
	}

	// Uninstall should cleanly remove only Clear Path's block.
	removed, err := Uninstall(opts)
	if err != nil || len(removed) != 1 {
		t.Fatalf("Uninstall failed: removed=%+v err=%v", removed, err)
	}
	after, _ := os.ReadFile(zshrc)
	if strings.TrimSpace(string(after)) != strings.TrimSpace(orig) {
		t.Fatalf("expected original content restored, got:\n%q", string(after))
	}
}

func TestRenderPowerShellRemovesAlias(t *testing.T) {
	script, err := RenderScript("powershell", `C:\Users\me\AppData\Local\clearpath\clearpath.exe`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(script, "Remove-Item Alias:cd -Force -ErrorAction SilentlyContinue") {
		t.Fatalf("PowerShell script must remove Alias:cd before defining function global:cd")
	}
	if !strings.Contains(script, "function global:cd") {
		t.Fatalf("PowerShell script missing function global:cd")
	}
}

func TestCmdSetupAndUninstall(t *testing.T) {
	home := t.TempDir()
	localApp := filepath.Join(home, "LocalApp")
	opts := Options{
		Shell:      "cmd",
		BinaryPath: `C:\clearpath.exe`,
		HomeDir:    home,
		LocalApp:   localApp,
		OS:         "windows",
	}
	res, err := Setup(opts)
	if err != nil {
		t.Fatalf("CMD setup failed: %v", err)
	}
	if res.CmdInitPath == "" {
		t.Fatal("expected CmdInitPath to be populated")
	}
	if !fileExists(res.CmdInitPath) || !fileExists(filepath.Join(filepath.Dir(res.CmdInitPath), "cd.cmd")) {
		t.Fatal("expected init.cmd and cd.cmd to exist")
	}
	if _, err := Uninstall(opts); err != nil {
		t.Fatalf("CMD uninstall failed: %v", err)
	}
	if fileExists(res.CmdInitPath) {
		t.Fatal("expected init.cmd removed after uninstall")
	}
}
