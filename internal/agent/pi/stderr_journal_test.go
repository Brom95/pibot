package pi

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// journalSink collects what the daemon logs while a test runs. The adapter's own log calls come from
// the goroutine that drains the child's streams, so the buffer is written under a lock - a race here
// would be the test's own defect, not the adapter's.
type journalSink struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (j *journalSink) Write(p []byte) (int, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.buf.Write(p)
}

func (j *journalSink) String() string {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.buf.String()
}

// captureJournal points the standard logger at a sink for the duration of the test, the way the
// interface side's own tests do it (drain_handoff_test.go in that package is the idiom).
func captureJournal(t *testing.T) *journalSink {
	t.Helper()
	sink := &journalSink{}
	old := log.Writer()
	log.SetOutput(sink)
	t.Cleanup(func() { log.SetOutput(old) })
	return sink
}

// waitForJournal gives a real child the time to write - the bound is on the wait, not on a production
// number, and the sleep is in milliseconds (AGENTS.md, "No real time in tests").
func waitForJournal(t *testing.T, sink *journalSink, needle string) string {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		got := sink.String()
		if strings.Contains(got, needle) {
			return got
		}
		time.Sleep(5 * time.Millisecond)
	}
	return sink.String()
}

// TestTheAgentProcessOwnErrorStreamReachesTheDaemonJournalWhileItStillLives holds the requirement
// "the journal carries what the agent process writes to its error stream" (change
// what-an-extension-writes-arrives-in-the-journal). The child writes two lines and then lives on: a
// healthy process is exactly where an extension's one-line message matters, and exactly when nothing
// exits, so a buffer that is only read at exit is the defect.
func TestTheAgentProcessOwnErrorStreamReachesTheDaemonJournalWhileItStillLives(t *testing.T) {
	sink := captureJournal(t)
	dir := t.TempDir()
	script := filepath.Join(dir, "talkative-agent.sh")
	body := "#!/bin/sh\necho 'openspec-pointer: block line' >&2\necho 'openspec-pointer: pass line' >&2\nsleep 5\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatalf("could not write the talkative child: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c, err := Start(ctx, script, nil, dir)
	if err != nil {
		t.Fatalf("the adapter could not start its child: %v", err)
	}
	// The child sleeps on purpose, so it has to be put down here: a sleeper left running writes into
	// whichever test happens to be capturing the journal next.
	t.Cleanup(func() { _ = c.Stop(context.Background()) })

	got := waitForJournal(t, sink, "pass line")
	if !strings.Contains(got, "block line") || !strings.Contains(got, "pass line") {
		t.Fatalf("the child wrote two lines to its error stream while it stayed alive, and the daemon journal holds: %q", got)
	}
	if !strings.Contains(got, "pi stderr") || !strings.Contains(got, "pid="+itoa(c.cmd.Process.Pid)) {
		t.Fatalf("every line must name the process it came from; the journal holds: %q", got)
	}
}

// TestTheQuietProcessAddsNothingToTheJournal is the "the stream says nothing" scenario: the plumbing
// itself must not become a line in the log.
func TestTheQuietProcessAddsNothingToTheJournal(t *testing.T) {
	sink := captureJournal(t)
	dir := t.TempDir()
	script := filepath.Join(dir, "quiet-agent.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nsleep 5\n"), 0o755); err != nil {
		t.Fatalf("could not write the quiet child: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c, err := Start(ctx, script, nil, dir)
	if err != nil {
		t.Fatalf("the adapter could not start its child: %v", err)
	}
	t.Cleanup(func() { _ = c.Stop(context.Background()) })
	time.Sleep(15 * time.Millisecond)
	// Asked about this child, not about the journal in general: another test's process may be on its way
	// out and write while this one is being watched.
	mine := "pid=" + strconv.Itoa(c.cmd.Process.Pid)
	if strings.Contains(sink.String(), mine) {
		t.Fatalf("a process that wrote nothing added a line to the journal: %q", sink.String())
	}
}

// TestTheTailOfTheErrorStreamRidesInTheAnswerThatReportsTheProcessGone is the "the process dies"
// scenario: whoever reports the gone process still gets the tail of its error stream, capped at the
// bound the change wrote down.
func TestTheTailOfTheErrorStreamRidesInTheAnswerThatReportsTheProcessGone(t *testing.T) {
	sink := captureJournal(t)
	_ = sink
	dir := t.TempDir()
	script := filepath.Join(dir, "dying-agent.sh")
	body := "#!/bin/sh\nfor i in 1 2 3 4 5 6 7 8 9 10; do echo \"line $i of the tail\" >&2; done\nsleep 0.2\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatalf("could not write the dying child: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c, err := Start(ctx, script, nil, dir)
	if err != nil {
		t.Fatalf("the adapter could not start its child: %v", err)
	}
	exited := make(chan struct{})
	c.SetOnExit(func() { close(exited) })
	select {
	case <-exited:
	case <-time.After(10 * time.Second):
		t.Fatal("the child never reported its own exit")
	}
	journal := waitForJournal(t, sink, "ended")
	if n := strings.Count(journal, "line 10 of the tail"); n != 1 {
		t.Fatalf("the record that the process is gone must not re-print a line the sink already logged: %q stands %d times, the journal holds: %q", "line 10 of the tail", n, journal)
	}
	tail := c.StderrTail()
	if !strings.Contains(tail, "line 10 of the tail") {
		t.Fatalf("the answer that reports the process gone must carry the tail of its error stream, got %q", tail)
	}
	if len(tail) > 4096 {
		t.Fatalf("the tail is kept inside 4 KiB, got %d bytes", len(tail))
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

// TestOneErrorStreamLineStandsOnceInTheJournalWhenTheProcessEnds holds the rule row 6.12 of
// the-bridge-says-everything-in-english-and-says-less-on-a-restart writes: the record that a harness
// process is gone names that process and does not re-print the lines its sink already logged while the
// process lived. Row 6.11 measured the doubling over an accepted self-restart act on 2026-12-04 - the
// extension's self-restart: armed line stood twice in the daemon journal, once as it arrived on the
// child's error stream and once inside the tail the exit record re-printed - and the lines of that tail
// after the first reach journald without the daemon's prefix and without a stamp, which is what read as
// a second writer of one sentence. The tail stays available to the owner (StderrTail), which is where the
// message that reports the gone process reads it from; the journal is not the place it is printed twice.
func TestOneErrorStreamLineStandsOnceInTheJournalWhenTheProcessEnds(t *testing.T) {
	sink := captureJournal(t)
	dir := t.TempDir()
	script := filepath.Join(dir, "armed-then-gone.sh")
	body := "#!/bin/sh\necho 'self-restart: armed: the marker is written' >&2\necho 'run-ending: stated: the run said what it reached' >&2\nsleep 0.2\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatalf("could not write the child: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c, err := Start(ctx, script, nil, dir)
	if err != nil {
		t.Fatalf("the adapter could not start its child: %v", err)
	}
	exited := make(chan struct{})
	c.SetOnExit(func() { close(exited) })
	select {
	case <-exited:
	case <-time.After(10 * time.Second):
		t.Fatal("the child never reported its own exit")
	}

	armed := "self-restart: armed: the marker is written"
	stated := "run-ending: stated: the run said what it reached"
	journal := waitForJournal(t, sink, "ended")

	for _, line := range []string{armed, stated} {
		if n := strings.Count(journal, line); n != 1 {
			t.Errorf("%q stands %d times in the journal, want once; the journal holds: %q", line, n, journal)
		}
	}
	if !strings.Contains(journal, "pi stderr pid="+itoa(c.cmd.Process.Pid)+" ended") {
		t.Errorf("the record that the process is gone has to name the process it came from; the journal holds: %q", journal)
	}
	if tail := c.StderrTail(); !strings.Contains(tail, stated) {
		t.Errorf("the tail stays available to the owner that reports the gone process, got %q", tail)
	}
}
