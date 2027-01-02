//go:build linux || darwin

package term

import (
	"bytes"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"
	"unicode/utf8"
)

const escWaitTimeout = 25 * time.Millisecond

type byteChunk struct {
	data []byte
	err  error
}

type unixReader struct {
	in       *os.File
	chunks   chan byteChunk
	pending  []byte
	resizeCh chan os.Signal
	stopSig  func()
}

func newUnixReader(in *os.File) *unixReader {
	r := &unixReader{
		in:       in,
		chunks:   make(chan byteChunk, 32),
		resizeCh: make(chan os.Signal, 4),
	}
	signal.Notify(r.resizeCh, syscall.SIGWINCH)
	r.stopSig = func() {
		signal.Stop(r.resizeCh)
	}
	go func() {
		buf := make([]byte, 256)
		for {
			n, err := in.Read(buf)
			if n > 0 {
				cp := make([]byte, n)
				copy(cp, buf[:n])
				r.chunks <- byteChunk{data: cp}
			}
			if err != nil {
				r.chunks <- byteChunk{err: err}
				return
			}
		}
	}()
	return r
}

func (r *unixReader) close() {
	if r.stopSig != nil {
		r.stopSig()
	}
}

func (r *unixReader) fill(timeout time.Duration) (bool, error) {
	if timeout <= 0 {
		select {
		case <-r.resizeCh:
			return false, errResizeSignal
		case ch := <-r.chunks:
			if len(ch.data) > 0 {
				r.pending = append(r.pending, ch.data...)
			}
			if ch.err != nil {
				return len(ch.data) > 0, ch.err
			}
			return true, nil
		}
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-r.resizeCh:
		return false, errResizeSignal
	case ch := <-r.chunks:
		if len(ch.data) > 0 {
			r.pending = append(r.pending, ch.data...)
		}
		if ch.err != nil {
			return len(ch.data) > 0, ch.err
		}
		return true, nil
	case <-timer.C:
		return false, nil
	}
}

var errResizeSignal = bytes.ErrTooLarge // internal sentinel used only inside unixReader

func (r *unixReader) readEvent(sizeFn func() (int, int)) (KeyEvent, error) {
	for {
		if len(r.pending) == 0 {
			_, err := r.fill(0)
			if err == errResizeSignal {
				w, h := sizeFn()
				return KeyEvent{Type: KeyResize, Width: w, Height: h}, nil
			}
			if err != nil {
				if err == io.EOF && len(r.pending) == 0 {
					return KeyEvent{Type: KeyEOF}, nil
				}
				if len(r.pending) == 0 {
					return KeyEvent{Type: KeyEOF}, err
				}
			}
		}

		ev, consumed, needMore := parseKeySequence(r.pending, false)
		if needMore {
			// Wait briefly to distinguish standalone Esc or incomplete UTF-8/CSI from follow-up bytes.
			got, err := r.fill(escWaitTimeout)
			if err == errResizeSignal {
				w, h := sizeFn()
				return KeyEvent{Type: KeyResize, Width: w, Height: h}, nil
			}
			if !got || err != nil {
				ev, consumed, _ = parseKeySequence(r.pending, true)
			} else {
				continue
			}
		}

		if consumed > 0 {
			r.pending = r.pending[consumed:]
		}
		if ev.Type != KeyUnknown {
			return ev, nil
		}
	}
}

// parseKeySequence parses the first key event from buf.
// If needMore is true (and flush is false), caller should wait briefly for more bytes and retry.
func parseKeySequence(buf []byte, flush bool) (KeyEvent, int, bool) {
	if len(buf) == 0 {
		return KeyEvent{Type: KeyUnknown}, 0, !flush
	}

	b := buf[0]

	// Escape or escape sequence.
	if b == 0x1b {
		if len(buf) == 1 {
			if !flush {
				return KeyEvent{}, 0, true
			}
			return KeyEvent{Type: KeyEsc}, 1, false
		}
		next := buf[1]
		if next == '[' {
			return parseCSI(buf, flush)
		}
		if next == 'O' {
			if len(buf) < 3 {
				if !flush {
					return KeyEvent{}, 0, true
				}
				return KeyEvent{Type: KeyEsc}, 1, false
			}
			switch buf[2] {
			case 'A':
				return KeyEvent{Type: KeyUp}, 3, false
			case 'B':
				return KeyEvent{Type: KeyDown}, 3, false
			case 'C':
				return KeyEvent{Type: KeyRight}, 3, false
			case 'D':
				return KeyEvent{Type: KeyLeft}, 3, false
			case 'H':
				return KeyEvent{Type: KeyHome}, 3, false
			case 'F':
				return KeyEvent{Type: KeyEnd}, 3, false
			default:
				return KeyEvent{Type: KeyUnknown}, 3, false
			}
		}
		// Alt+Enter or unknown Alt sequence: treat Esc cleanly on flush or ignore second byte.
		return KeyEvent{Type: KeyEsc}, 1, false
	}

	// Control characters and common single-byte keys.
	switch b {
	case '\r', '\n':
		return KeyEvent{Type: KeyEnter}, 1, false
	case 0x7f, 0x08:
		return KeyEvent{Type: KeyBackspace}, 1, false
	case '\t':
		return KeyEvent{Type: KeyTab}, 1, false
	case 0x03:
		return KeyEvent{Type: KeyCtrlC}, 1, false
	case 0x06:
		return KeyEvent{Type: KeyCtrlF}, 1, false
	case 0x0c:
		return KeyEvent{Type: KeyCtrlL}, 1, false
	case 0x0f:
		return KeyEvent{Type: KeyCtrlO}, 1, false
	case 0x14:
		return KeyEvent{Type: KeyCtrlT}, 1, false
	case 0x15:
		return KeyEvent{Type: KeyCtrlU}, 1, false
	case 0x1a:
		// Raw mode has ISIG disabled, so Ctrl+Z arrives as a plain byte.
		return KeyEvent{Type: KeySuspend}, 1, false
	}

	if b < 0x20 {
		// Unbound control character.
		return KeyEvent{Type: KeyUnknown}, 1, false
	}

	// UTF-8 rune (supports Portuguese accents and multi-byte characters).
	if !utf8.FullRune(buf) && !flush {
		return KeyEvent{}, 0, true
	}
	r, size := utf8.DecodeRune(buf)
	if r == utf8.RuneError && size == 1 {
		return KeyEvent{Type: KeyUnknown}, 1, false
	}
	return KeyEvent{Type: KeyRune, Rune: r}, size, false
}

func parseCSI(buf []byte, flush bool) (KeyEvent, int, bool) {
	// buf starts with "\x1b["
	if len(buf) < 3 {
		if !flush {
			return KeyEvent{}, 0, true
		}
		return KeyEvent{Type: KeyEsc}, 1, false
	}
	// Find CSI final byte in 0x40..0x7E.
	end := -1
	for i := 2; i < len(buf); i++ {
		if buf[i] >= 0x40 && buf[i] <= 0x7e {
			end = i
			break
		}
		if i > 16 {
			// Guard against malformed long sequences.
			return KeyEvent{Type: KeyUnknown}, i + 1, false
		}
	}
	if end == -1 {
		if !flush {
			return KeyEvent{}, 0, true
		}
		return KeyEvent{Type: KeyEsc}, 1, false
	}

	params := string(buf[2:end])
	final := buf[end]
	consumed := end + 1

	switch final {
	case 'A':
		return KeyEvent{Type: KeyUp}, consumed, false
	case 'B':
		return KeyEvent{Type: KeyDown}, consumed, false
	case 'C':
		return KeyEvent{Type: KeyRight}, consumed, false
	case 'D':
		return KeyEvent{Type: KeyLeft}, consumed, false
	case 'H':
		return KeyEvent{Type: KeyHome}, consumed, false
	case 'F':
		return KeyEvent{Type: KeyEnd}, consumed, false
	case 'Z':
		return KeyEvent{Type: KeyShiftTab}, consumed, false
	case '~':
		switch params {
		case "1", "7":
			return KeyEvent{Type: KeyHome}, consumed, false
		case "3":
			return KeyEvent{Type: KeyDelete}, consumed, false
		case "4", "8":
			return KeyEvent{Type: KeyEnd}, consumed, false
		case "5":
			return KeyEvent{Type: KeyPageUp}, consumed, false
		case "6":
			return KeyEvent{Type: KeyPageDown}, consumed, false
		}
	}
	return KeyEvent{Type: KeyUnknown}, consumed, false
}
