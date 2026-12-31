//go:build linux || darwin

package shell

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestPOSIXIntegrationDrivesRealShells sources the generated cd() wrapper in
// real bash/zsh processes (inside a pseudo-terminal, so the TTY guard passes)
// and drives it against a fake clearpath binary.
func TestPOSIXIntegrationDrivesRealShells(t *testing.T) {
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("script(1) not available to allocate a pseudo-terminal")
	}
	for _, shellName := range []string{"bash", "zsh"} {
		shellPath, err := exec.LookPath(shellName)
		if err != nil {
			t.Logf("%s not installed; skipping", shellName)
			continue
		}
		t.Run(shellName, func(t *testing.T) {
			runPOSIXIntegration(t, shellName, shellPath)
		})
	}
}

func runPOSIXIntegration(t *testing.T, shellName, shellPath string) {
	t.Helper()
	work := t.TempDir()
	// Keep the fake binary outside work so it is not confused with user folders.
	tools := t.TempDir()

	fakeBin := filepath.Join(tools, "clearpath")
	fake := `#!/bin/sh
printf '%s\n' "$*" >> "$FAKE_LOG"
if [ "$1" = "--record" ]; then
  exit 0
fi
if [ "$1" = "--out-file" ]; then
  printf '%s\n' "$FAKE_TARGET" > "$2"
  exit 0
fi
exit 1
`
	if err := os.WriteFile(fakeBin, []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}

	script, err := RenderScript(shellName, fakeBin)
	if err != nil {
		t.Fatalf("RenderScript(%s): %v", shellName, err)
	}
	integration := filepath.Join(tools, "integration.sh")
	if err := os.WriteFile(integration, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, rel := range []string{"base", "deep", "my projects", filepath.Join("deep", "target")} {
		if err := os.MkdirAll(filepath.Join(work, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	resultFile := filepath.Join(tools, "result.txt")
	logFile := filepath.Join(tools, "fake.log")
	runner := fmt.Sprintf(`set -e
. %s
cd %s
cd %s
printf 'A=%%s\n' "$PWD" >> %s
cd %s
cd my projects
printf 'B=%%s\n' "$PWD" >> %s
cd -
printf 'C=%%s\n' "$PWD" >> %s
cd "nao existe"
printf 'D=%%s\n' "$PWD" >> %s
printf 'DONE\n' >> %s
`,
		shSingleQuote(integration),
		shSingleQuote(filepath.Join(work, "base")),
		shSingleQuote(filepath.Join(work, "deep")),
		shSingleQuote(resultFile),
		shSingleQuote(work),
		shSingleQuote(resultFile),
		shSingleQuote(resultFile),
		shSingleQuote(resultFile),
		shSingleQuote(resultFile),
	)
	runnerPath := filepath.Join(tools, "runner.sh")
	if err := os.WriteFile(runnerPath, []byte(runner), 0o644); err != nil {
		t.Fatal(err)
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("script", "-q", "/dev/null", shellPath, runnerPath)
	} else {
		cmd = exec.Command("script", "-q", "-e", "-c", shSingleQuote(shellPath)+" "+shSingleQuote(runnerPath), "/dev/null")
	}
	cmd.Env = append(os.Environ(),
		"FAKE_LOG="+logFile,
		"FAKE_TARGET="+filepath.Join(work, "deep", "target"),
		"TERM=xterm-256color",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("shell integration run failed: %v\noutput:\n%s\nresult:\n%s", err, out, readFileOrEmpty(resultFile))
	}

	got := readFileOrEmpty(resultFile)
	want := strings.Join([]string{
		"A=" + filepath.Join(work, "deep"),
		"B=" + filepath.Join(work, "my projects"),
		"C=" + work,
		"D=" + filepath.Join(work, "deep", "target"),
		"DONE",
	}, "\n") + "\n"
	if got != want {
		t.Fatalf("unexpected cd results:\ngot:\n%s\nwant:\n%s", got, want)
	}

	log := readFileOrEmpty(logFile)
	lines := strings.Split(strings.TrimSpace(log), "\n")
	var records []string
	var outFileCalls []string
	for _, line := range lines {
		switch {
		case strings.HasPrefix(line, "--record "):
			records = append(records, strings.TrimPrefix(line, "--record "))
		case strings.HasPrefix(line, "--out-file "):
			outFileCalls = append(outFileCalls, line)
		}
	}
	wantRecords := []string{
		filepath.Join(work, "base"), // the runner's own `cd base` also goes through the wrapper
		filepath.Join(work, "deep"),
		work,
		filepath.Join(work, "my projects"),
		work, // `cd -` back to the previous directory
	}
	if strings.Join(records, "\n") != strings.Join(wantRecords, "\n") {
		t.Fatalf("unexpected --record calls:\ngot:  %q\nwant: %q", records, wantRecords)
	}
	if len(outFileCalls) != 1 || !strings.Contains(outFileCalls[0], "--query nao existe") {
		t.Fatalf("expected one TUI --out-file call with the query, got %q", outFileCalls)
	}
}

func readFileOrEmpty(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func shSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}
