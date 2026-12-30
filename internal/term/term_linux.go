//go:build linux

package term

import (
	"fmt"
	"os"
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
	rawSet   bool
	reader   *unixReader
	closed   bool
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

	raw := termios
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Oflag &^= syscall.OPOST
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0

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
