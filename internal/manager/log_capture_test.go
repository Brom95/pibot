package manager

// A log sink a test can read while the daemon is still writing to it.
//
// The journal this daemon keeps is the process' own log output, so a test that wants to read what was
// journalled moves `log`'s output aside and reads what it caught. A plain `bytes.Buffer` answers that
// only while the code under test stays quiet, and this daemon rarely does: a grace timer, a held ending
// or a queue drain journals from a goroutine of its own while the test reads the same buffer from its
// own. Measured under `go test -race` on 2026-11-10: the closing-ask tests reported 8 `WARNING: DATA
// RACE`, all of them a test's `Buffer.String()` against a timer's `log.Printf` - not the daemon racing
// with itself, but a test racing with the journal it listens to, which is the one thing that gate has to
// be able to tell apart.

import (
	"bytes"
	"sync"
)

// lockedBuffer catches journalled lines and lets another goroutine read them while they are arriving.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

// Write is where a journalled line lands.
func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

// String is what the test reads.
func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}
