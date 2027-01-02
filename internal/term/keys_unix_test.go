//go:build linux || darwin

package term

import "testing"

func TestParseKeySequence(t *testing.T) {
	cases := []struct {
		name     string
		in       []byte
		flush    bool
		wantType KeyType
		wantRune rune
		wantNeed bool
		wantCons int
	}{
		{"up arrow", []byte("\x1b[A"), false, KeyUp, 0, false, 3},
		{"down arrow", []byte("\x1b[B"), false, KeyDown, 0, false, 3},
		{"right arrow", []byte("\x1b[C"), false, KeyRight, 0, false, 3},
		{"left arrow", []byte("\x1b[D"), false, KeyLeft, 0, false, 3},
		{"ss3 up", []byte("\x1bOA"), false, KeyUp, 0, false, 3},
		{"shift tab", []byte("\x1b[Z"), false, KeyShiftTab, 0, false, 3},
		{"page up", []byte("\x1b[5~"), false, KeyPageUp, 0, false, 4},
		{"page down", []byte("\x1b[6~"), false, KeyPageDown, 0, false, 4},
		{"delete", []byte("\x1b[3~"), false, KeyDelete, 0, false, 4},
		{"standalone esc waits", []byte{0x1b}, false, KeyUnknown, 0, true, 0},
		{"standalone esc flushes", []byte{0x1b}, true, KeyEsc, 0, false, 1},
		{"partial csi waits", []byte("\x1b["), false, KeyUnknown, 0, true, 0},
		{"enter cr", []byte{'\r'}, false, KeyEnter, 0, false, 1},
		{"backspace del", []byte{0x7f}, false, KeyBackspace, 0, false, 1},
		{"tab", []byte{'\t'}, false, KeyTab, 0, false, 1},
		{"ctrl+f", []byte{0x06}, false, KeyCtrlF, 0, false, 1},
		{"ctrl+o", []byte{0x0f}, false, KeyCtrlO, 0, false, 1},
		{"ctrl+l", []byte{0x0c}, false, KeyCtrlL, 0, false, 1},
		{"ctrl+t", []byte{0x14}, false, KeyCtrlT, 0, false, 1},
		{"ctrl+u", []byte{0x15}, false, KeyCtrlU, 0, false, 1},
		{"ctrl+c", []byte{0x03}, false, KeyCtrlC, 0, false, 1},
		{"ctrl+z", []byte{0x1a}, false, KeySuspend, 0, false, 1},
		{"ascii rune", []byte("a"), false, KeyRune, 'a', false, 1},
		{"utf8 portuguese ç", []byte("ç"), false, KeyRune, 'ç', false, 2},
		{"utf8 portuguese á", []byte("á"), false, KeyRune, 'á', false, 2},
		{"space", []byte(" "), false, KeyRune, ' ', false, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev, cons, need := parseKeySequence(tc.in, tc.flush)
			if need != tc.wantNeed {
				t.Fatalf("needMore = %v, want %v", need, tc.wantNeed)
			}
			if need {
				return
			}
			if ev.Type != tc.wantType || ev.Rune != tc.wantRune || cons != tc.wantCons {
				t.Fatalf("got (%v, %q, consumed=%d), want (%v, %q, consumed=%d)",
					ev.Type, ev.Rune, cons, tc.wantType, tc.wantRune, tc.wantCons)
			}
		})
	}
}
