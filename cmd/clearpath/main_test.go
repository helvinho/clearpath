package main

import (
	"bytes"
	"runtime"
	"strings"
	"testing"

	"github.com/helvinho/clearpath/internal/store"
)

func TestCLIVersionHelpConfigAndRecord(t *testing.T) {
	t.Setenv(store.ConfigDirEnv, t.TempDir())

	var out, errBuf bytes.Buffer
	if code := run([]string{"--version"}, &out, &errBuf); code != 0 {
		t.Fatalf("version failed: %d %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "clearpath ") {
		t.Fatalf("unexpected version output: %q", out.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"config", "lang", "en"}, &out, &errBuf); code != 0 {
		t.Fatalf("config lang en failed: %d %s", code, errBuf.String())
	}
	if code := run([]string{"config", "hidden", "on"}, &out, &errBuf); code != 0 {
		t.Fatalf("config hidden on failed: %d %s", code, errBuf.String())
	}
	if code := run([]string{"--record", "/tmp/meu-projeto"}, &out, &errBuf); code != 0 {
		t.Fatalf("--record failed: %d %s", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"status"}, &out, &errBuf); code != 0 {
		t.Fatalf("status failed: %d %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "EN") {
		t.Fatalf("expected status to show EN language, got:\n%s", out.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"init", "zsh"}, &out, &errBuf); code != 0 {
		t.Fatalf("init zsh failed: %d %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "cd()") {
		t.Fatalf("expected init zsh to print cd() wrapper")
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"init", "invalid"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on invalid shell, got %d", code)
	}
}

func TestHelpFollowsConfiguredLanguage(t *testing.T) {
	t.Setenv(store.ConfigDirEnv, t.TempDir())
	var out, errBuf bytes.Buffer

	if code := run([]string{"config", "lang", "pt"}, &out, &errBuf); code != 0 {
		t.Fatalf("config lang pt failed: %d %s", code, errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--help"}, &out, &errBuf); code != 0 {
		t.Fatalf("help (pt) failed: %d %s", code, errBuf.String())
	}
	ptHelp := out.String()
	if !strings.Contains(ptHelp, "Uso:") || !strings.Contains(ptHelp, "Instala no comando cd") {
		t.Fatalf("expected Portuguese help, got:\n%s", ptHelp)
	}
	if strings.Contains(ptHelp, "Usage:") {
		t.Fatalf("Portuguese help should not contain English headers:\n%s", ptHelp)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"config", "lang", "en"}, &out, &errBuf); code != 0 {
		t.Fatalf("config lang en failed: %d %s", code, errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--help"}, &out, &errBuf); code != 0 {
		t.Fatalf("help (en) failed: %d %s", code, errBuf.String())
	}
	enHelp := out.String()
	if !strings.Contains(enHelp, "Usage:") || !strings.Contains(enHelp, "Embeds Clear Path into cd") {
		t.Fatalf("expected English help, got:\n%s", enHelp)
	}
	if strings.Contains(enHelp, "Uso:") {
		t.Fatalf("English help should not contain Portuguese headers:\n%s", enHelp)
	}
}

func TestFreshInstallUsesSystemLanguage(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("system language on Windows comes from the user locale API")
	}
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")

	t.Setenv(store.ConfigDirEnv, t.TempDir())
	t.Setenv("LANG", "en_US.UTF-8")
	var out, errBuf bytes.Buffer
	if code := run([]string{"status"}, &out, &errBuf); code != 0 {
		t.Fatalf("status failed: %d %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "Language: EN") {
		t.Fatalf("expected English default on en_US locale, got:\n%s", out.String())
	}

	t.Setenv(store.ConfigDirEnv, t.TempDir())
	t.Setenv("LANG", "pt_BR.UTF-8")
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"status"}, &out, &errBuf); code != 0 {
		t.Fatalf("status failed: %d %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "Idioma: PT-BR") {
		t.Fatalf("expected Portuguese default on pt_BR locale, got:\n%s", out.String())
	}
}
