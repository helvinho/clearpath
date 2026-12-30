//go:build darwin

package term

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type darwinTerm struct {
	in      *os.File
	out     *os.File
	closeIn bool
	saved   string
	rawSet  bool
	reader  *unixReader
	closed  bool
}

// Open opens the interactive macOS terminal using /bin/stty (safe across Apple Silicon and Intel).
func Open() (Terminal, error) {
	t := &darwinTerm{}
	if tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0); err == nil {
		t.in = tty
		t.out = tty
		t.closeIn = true
	} else {
		t.in = os.Stdin
		t.out = os.Stdout
	}

	saved, err := runStty(t.in, "-g")
	if err != nil {
		if t.closeIn {
			_ = t.in.Close()
		}
		return nil, fmt.Errorf("terminal interativo não disponível: %w", err)
	}
	t.saved = saved

	if _, err := runStty(t.in, "raw", "-echo", "-isig", "min", "1", "time", "0"); err != nil {
		if t.closeIn {
			_ = t.in.Close()
		}
		return nil, err
	}
	t.rawSet = true
	t.reader = newUnixReader(t.in)

	if err := t.WriteString(enterAltScreen); err != nil {
		_ = t.Close()
		return nil, err
	}
	return t, nil
}

func runStty(tty *os.File, args ...string) (string, error) {
	cmd := exec.Command("/bin/stty", args...)
	cmd.Stdin = tty
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (t *darwinTerm) Size() (int, int) {
	out, err := runStty(t.out, "size")
	if err != nil {
		return 80, 24
	}
	fields := strings.Fields(out)
	if len(fields) != 2 {
		return 80, 24
	}
	rows, errR := strconv.Atoi(fields[0])
	cols, errC := strconv.Atoi(fields[1])
	if errR != nil || errC != nil || rows <= 0 || cols <= 0 {
		return 80, 24
	}
	return cols, rows
}

func (t *darwinTerm) ReadEvent() (KeyEvent, error) {
	return t.reader.readEvent(t.Size)
}

func (t *darwinTerm) Write(data []byte) (int, error) {
	return t.out.Write(data)
}

func (t *darwinTerm) WriteString(s string) error {
	_, err := t.out.WriteString(s)
	return err
}

func (t *darwinTerm) Close() error {
	if t.closed {
		return nil
	}
	t.closed = true
	if t.reader != nil {
		t.reader.close()
	}
	_, _ = t.out.WriteString(exitAltScreen)
	if t.rawSet && t.saved != "" {
		_, _ = runStty(t.in, t.saved)
		t.rawSet = false
	}
	if t.closeIn && t.in != nil {
		_ = t.in.Close()
	}
	return nil
}
