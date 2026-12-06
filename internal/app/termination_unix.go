//go:build !windows

package app

import (
	"os"
	"syscall"
)

// terminationSignals names the signals that end this process: the ones the init system and a terminal
// both know how to deliver. The first one asks for the drain, the second exits without waiting.
func terminationSignals() []os.Signal {
	return []os.Signal{syscall.SIGINT, syscall.SIGTERM}
}
