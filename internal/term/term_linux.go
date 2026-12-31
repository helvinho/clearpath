//go:build linux

package term

import (
	"fmt"
	"os"
	"sync"
	"syscall"
	"unsafe"
)

type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

type linuxTerm struct {
	in       *os.File
	out      *os.File
	closeIn  bool
	closeOut bool
	saved    syscall.Termios
	raw      syscall.Termios
	rawSet   bool
	reader   *unixReader

	mu     sync.Mutex
	closed bool
}

// Open opens the interactive terminal (preferring /dev/tty so shell command substitution works cleanly).
func Open() (Terminal, error) {
	t := &linuxTerm{}
	if tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0); err == nil {
		t.in = tty
		t.out = tty
		t.closeIn = true
	} else {
		t.in = os.Stdin
		t.out = os.Stdout
	}

	termios, err := getTermios(t.in.Fd())
	if err != nil {
		if t.closeIn {
			_ = t.in.Close()
		}
		return nil, fmt.Errorf("terminal interativo não disponível: %w", err)
	}
	t.saved = termios

	raw := makeRaw(termios)
	t.raw = raw

	if err := setTermios(t.in.Fd(), raw); err != nil {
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

// makeRaw derives the raw-mode termios settings used while the TUI is active.
func makeRaw(termios syscall.Termios) syscall.Termios {
	raw := termios
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Oflag &^= syscall.OPOST
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	return raw
}

func getTermios(fd uintptr) (syscall.Termios, error) {
	var termios syscall.Termios
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		fd,
		uintptr(syscall.TCGETS),
		uintptr(unsafe.Pointer(&termios)),
	)
	if errno != 0 {
		return termios, errno
	}
	return termios, nil
}

func setTermios(fd uintptr, termios syscall.Termios) error {
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		fd,
		uintptr(syscall.TCSETS),
		uintptr(unsafe.Pointer(&termios)),
	)
	if errno != 0 {
		return errno
	}
	return nil
}

func (t *linuxTerm) Size() (int, int) {
	var ws winsize
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		t.out.Fd(),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&ws)),
	)
	if errno != 0 || ws.Col == 0 || ws.Row == 0 {
		return 80, 24
	}
	return int(ws.Col), int(ws.Row)
}

func (t *linuxTerm) ReadEvent() (KeyEvent, error) {
	return t.reader.readEvent(t.Size)
}

func (t *linuxTerm) Write(data []byte) (int, error) {
	return t.out.Write(data)
}

func (t *linuxTerm) WriteString(s string) error {
	_, err := t.out.WriteString(s)
	return err
}

func (t *linuxTerm) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil
	}
	t.closed = true
	if t.reader != nil {
		t.reader.close()
	}
	_, _ = t.out.WriteString(exitAltScreen)
	if t.rawSet {
		_ = setTermios(t.in.Fd(), t.saved)
		t.rawSet = false
	}
	if t.closeOut && t.out != nil {
		_ = t.out.Close()
	}
	if t.closeIn && t.in != nil {
		_ = t.in.Close()
	}
	return nil
}

// Suspend gives the terminal back to the shell, stops the process with
// SIGTSTP, and re-enters raw mode + the alternate screen after `fg`/SIGCONT.
func (t *linuxTerm) Suspend() error {
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return nil
	}
	if t.rawSet {
		_ = setTermios(t.in.Fd(), t.saved)
		t.rawSet = false
	}
	_, _ = t.out.WriteString(exitAltScreen)
	t.mu.Unlock()

	_ = syscall.Kill(os.Getpid(), syscall.SIGTSTP)

	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil
	}
	if err := setTermios(t.in.Fd(), t.raw); err != nil {
		return err
	}
	t.rawSet = true
	return t.WriteString(enterAltScreen)
}
