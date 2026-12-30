package main

import (
	"bytes"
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
