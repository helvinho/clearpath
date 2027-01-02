//go:build windows

package term

import (
	"fmt"
	"os"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	enableProcessedInput            = 0x0001
	enableLineInput                 = 0x0002
	enableEchoInput                 = 0x0004
	enableWindowInput               = 0x0008
	enableProcessedOutput           = 0x0001
	enableVirtualTerminalProcessing = 0x0004

	keyEventType              = 0x0001
	windowBufferSizeEventType = 0x0004

	rightAltPressed  = 0x0001
	leftAltPressed   = 0x0002
	rightCtrlPressed = 0x0004
	leftCtrlPressed  = 0x0008
	shiftPressed     = 0x0010

	vkBack   = 0x08
	vkTab    = 0x09
	vkReturn = 0x0D
	vkEscape = 0x1B
	vkPrior  = 0x21
	vkNext   = 0x22
	vkEnd    = 0x23
	vkHome   = 0x24
	vkLeft   = 0x25
	vkUp     = 0x26
	vkRight  = 0x27
	vkDown   = 0x28
	vkDelete = 0x2E
)

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode       = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode       = kernel32.NewProc("SetConsoleMode")
	procGetConsoleScreenInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
	procReadConsoleInputW    = kernel32.NewProc("ReadConsoleInputW")
)

type coord struct {
	X int16
	Y int16
}

type smallRect struct {
	Left   int16
	Top    int16
	Right  int16
	Bottom int16
}

type consoleScreenBufferInfo struct {
	Size              coord
	CursorPosition    coord
	Attributes        uint16
	Window            smallRect
	MaximumWindowSize coord
}

type inputRecord struct {
	EventType uint16
	_         uint16
	Event     [16]byte
}

type keyEventRecord struct {
	KeyDown         int32
	RepeatCount     uint16
	VirtualKeyCode  uint16
	VirtualScanCode uint16
	UnicodeChar     uint16
	ControlKeyState uint32
}

type windowBufferSizeRecord struct {
	Size coord
}

type windowsTerm struct {
	in       *os.File
	out      *os.File
	closeIn  bool
	closeOut bool
	savedIn  uint32
	savedOut uint32
	modeSet  bool
	closed   bool
	highSurr rune
}

// Open opens the Windows Console (preferring CONIN$/CONOUT$ so redirection doesn't break the UI).
func Open() (Terminal, error) {
	t := &windowsTerm{}
	if in, err := os.OpenFile("CONIN$", os.O_RDWR, 0); err == nil {
		t.in = in
		t.closeIn = true
	} else {
		t.in = os.Stdin
	}
	if out, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
		t.out = out
		t.closeOut = true
	} else {
		t.out = os.Stdout
	}

	if err := getConsoleMode(t.in.Fd(), &t.savedIn); err != nil {
		t.closeFiles()
		return nil, fmt.Errorf("terminal interativo não disponível: %w", err)
	}
	if err := getConsoleMode(t.out.Fd(), &t.savedOut); err != nil {
		t.closeFiles()
		return nil, fmt.Errorf("terminal interativo não disponível: %w", err)
	}

	newIn := (t.savedIn &^ (enableProcessedInput | enableLineInput | enableEchoInput)) | enableWindowInput
	newOut := t.savedOut | enableProcessedOutput | enableVirtualTerminalProcessing
	if err := setConsoleMode(t.in.Fd(), newIn); err != nil {
		t.closeFiles()
		return nil, err
	}
	if err := setConsoleMode(t.out.Fd(), newOut); err != nil {
		_ = setConsoleMode(t.in.Fd(), t.savedIn)
		t.closeFiles()
		return nil, err
	}
	t.modeSet = true

	if err := t.WriteString(enterAltScreen); err != nil {
		_ = t.Close()
		return nil, err
	}
	return t, nil
}

func getConsoleMode(fd uintptr, mode *uint32) error {
	r1, _, err := procGetConsoleMode.Call(fd, uintptr(unsafe.Pointer(mode)))
	if r1 == 0 {
		return err
	}
	return nil
}

func setConsoleMode(fd uintptr, mode uint32) error {
	r1, _, err := procSetConsoleMode.Call(fd, uintptr(mode))
	if r1 == 0 {
		return err
	}
	return nil
}

func (t *windowsTerm) Size() (int, int) {
	var info consoleScreenBufferInfo
	r1, _, _ := procGetConsoleScreenInfo.Call(t.out.Fd(), uintptr(unsafe.Pointer(&info)))
	if r1 == 0 {
		return 80, 24
	}
	cols := int(info.Window.Right - info.Window.Left + 1)
	rows := int(info.Window.Bottom - info.Window.Top + 1)
	if cols <= 0 || rows <= 0 {
		return 80, 24
	}
	return cols, rows
}

func (t *windowsTerm) ReadEvent() (KeyEvent, error) {
	var rec inputRecord
	var read uint32
	for {
		r1, _, err := procReadConsoleInputW.Call(
			t.in.Fd(),
			uintptr(unsafe.Pointer(&rec)),
			1,
			uintptr(unsafe.Pointer(&read)),
		)
		if r1 == 0 {
			return KeyEvent{Type: KeyEOF}, err
		}
		if read == 0 {
			continue
		}

		switch rec.EventType {
		case windowBufferSizeEventType:
			w, h := t.Size()
			return KeyEvent{Type: KeyResize, Width: w, Height: h}, nil
		case keyEventType:
			ev := *(*keyEventRecord)(unsafe.Pointer(&rec.Event[0]))
			if ev.KeyDown == 0 {
				continue
			}
			keyEv, ok := t.translateKeyEvent(ev)
			if ok {
				return keyEv, nil
			}
		}
	}
}

func (t *windowsTerm) translateKeyEvent(ev keyEventRecord) (KeyEvent, bool) {
	ctrl := ev.ControlKeyState&(leftCtrlPressed|rightCtrlPressed) != 0
	alt := ev.ControlKeyState&(leftAltPressed|rightAltPressed) != 0
	shift := ev.ControlKeyState&shiftPressed != 0

	// On ABNT2/international keyboards, AltGr sets BOTH LeftCtrl and RightAlt.
	// Treat AltGr chords as regular printable characters rather than Ctrl shortcuts.
	isAltGr := (ev.ControlKeyState&leftCtrlPressed != 0) && (ev.ControlKeyState&rightAltPressed != 0)
	if ctrl && !alt && !isAltGr {
		switch ev.VirtualKeyCode {
		case 'C':
			return KeyEvent{Type: KeyCtrlC}, true
		case 'F':
			return KeyEvent{Type: KeyCtrlF}, true
		case 'L':
			return KeyEvent{Type: KeyCtrlL}, true
		case 'O':
			return KeyEvent{Type: KeyCtrlO}, true
		case 'T':
			return KeyEvent{Type: KeyCtrlT}, true
		case 'U':
			return KeyEvent{Type: KeyCtrlU}, true
		}
		switch ev.UnicodeChar {
		case 0x03:
			return KeyEvent{Type: KeyCtrlC}, true
		case 0x06:
			return KeyEvent{Type: KeyCtrlF}, true
		case 0x0c:
			return KeyEvent{Type: KeyCtrlL}, true
		case 0x0f:
			return KeyEvent{Type: KeyCtrlO}, true
		case 0x14:
			return KeyEvent{Type: KeyCtrlT}, true
		case 0x15:
			return KeyEvent{Type: KeyCtrlU}, true
		}
	}

	switch ev.VirtualKeyCode {
	case vkUp:
		return KeyEvent{Type: KeyUp}, true
	case vkDown:
		return KeyEvent{Type: KeyDown}, true
	case vkLeft:
		return KeyEvent{Type: KeyLeft}, true
	case vkRight:
		return KeyEvent{Type: KeyRight}, true
	case vkReturn:
		return KeyEvent{Type: KeyEnter}, true
	case vkEscape:
		return KeyEvent{Type: KeyEsc}, true
	case vkBack:
		return KeyEvent{Type: KeyBackspace}, true
	case vkTab:
		if shift {
			return KeyEvent{Type: KeyShiftTab}, true
		}
		return KeyEvent{Type: KeyTab}, true
	case vkDelete:
		return KeyEvent{Type: KeyDelete}, true
	case vkHome:
		return KeyEvent{Type: KeyHome}, true
	case vkEnd:
		return KeyEvent{Type: KeyEnd}, true
	case vkPrior:
		return KeyEvent{Type: KeyPageUp}, true
	case vkNext:
		return KeyEvent{Type: KeyPageDown}, true
	}

	u := ev.UnicodeChar
	if u == 0 {
		return KeyEvent{}, false
	}
	r := rune(u)
	if utf16.IsSurrogate(r) {
		if r >= 0xD800 && r <= 0xDBFF {
			t.highSurr = r
			return KeyEvent{}, false
		}
		if t.highSurr != 0 {
			decoded := utf16.DecodeRune(t.highSurr, r)
			t.highSurr = 0
			return KeyEvent{Type: KeyRune, Rune: decoded}, true
		}
		return KeyEvent{}, false
	}
	t.highSurr = 0
	if r < 0x20 {
		return KeyEvent{}, false
	}
	return KeyEvent{Type: KeyRune, Rune: r}, true
}

func (t *windowsTerm) Write(data []byte) (int, error) {
	return t.out.Write(data)
}

func (t *windowsTerm) WriteString(s string) error {
	_, err := t.out.WriteString(s)
	return err
}

func (t *windowsTerm) closeFiles() {
	if t.closeOut && t.out != nil {
		_ = t.out.Close()
		t.out = nil
	}
	if t.closeIn && t.in != nil {
		_ = t.in.Close()
		t.in = nil
	}
}

func (t *windowsTerm) Close() error {
	if t.closed {
		return nil
	}
	t.closed = true
	_, _ = t.out.WriteString(exitAltScreen)
	if t.modeSet {
		_ = setConsoleMode(t.in.Fd(), t.savedIn)
		_ = setConsoleMode(t.out.Fd(), t.savedOut)
		t.modeSet = false
	}
	t.closeFiles()
	return nil
}
