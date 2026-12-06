//go:build windows

package app

import "os"

// terminationSignals names the signals that end this process. Windows has no SIGTERM: the stop the
// console can deliver is Ctrl+C, which Go spells os.Interrupt.
func terminationSignals() []os.Signal {
	return []os.Signal{os.Interrupt}
}
