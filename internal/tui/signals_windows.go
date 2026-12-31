//go:build windows

package tui

import "github.com/helvinho/clearpath/internal/term"

// watchSignals is a no-op on Windows: console mode is restored by Close, and
// console close events are handled by the OS tearing down the console.
func watchSignals(term.Terminal) func() { return func() {} }
