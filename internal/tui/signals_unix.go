//go:build linux || darwin

package tui

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/helvinho/clearpath/internal/term"
)

// watchSignals restores the terminal if the process is terminated by a signal
// (closing the terminal window sends SIGHUP; kill sends SIGTERM/SIGINT/SIGQUIT).
// Without this, raw mode and the alternate screen could be left behind.
func watchSignals(t term.Terminal) (stop func()) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT, syscall.SIGQUIT)
	done := make(chan struct{})
	go func() {
		select {
		case sig := <-ch:
			_ = t.Close()
			code := 1
			if s, ok := sig.(syscall.Signal); ok {
				code = 128 + int(s)
			}
			os.Exit(code)
		case <-done:
		}
	}()
	return func() {
		signal.Stop(ch)
		close(done)
	}
}
