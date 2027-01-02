package term

// KeyType identifies a normalized keyboard or terminal event.
type KeyType int

const (
	KeyUnknown KeyType = iota
	KeyRune
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyEnter
	KeyEsc
	KeyBackspace
	KeyTab
	KeyShiftTab
	KeyDelete
	KeyHome
	KeyEnd
	KeyPageUp
	KeyPageDown
	KeyCtrlC
	KeyCtrlF
	KeyCtrlO
	KeyCtrlL
	KeyCtrlT
	KeyCtrlU
	KeySuspend
	KeyResize
	KeyEOF
)

// KeyEvent represents a single key press or terminal resize event.
type KeyEvent struct {
	Type   KeyType
	Rune   rune
	Width  int
	Height int
}

// Terminal provides raw input, sizing, and alt-screen rendering across platforms.
type Terminal interface {
	Size() (width, height int)
	ReadEvent() (KeyEvent, error)
	Write(data []byte) (int, error)
	WriteString(s string) error
	Close() error
}

const (
	enterAltScreen = "\x1b[?1049h\x1b[?25l"
	exitAltScreen  = "\x1b[?25h\x1b[?1049l"
)
