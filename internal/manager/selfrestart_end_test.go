package manager

// Row 5.5 of work-resumes-on-the-readers-word: an accepted self-restart ask whose host outlives the run it was
// armed in, ended by the bridge that owns the process.
//
// Measured live twice on 2026-11-17. The ask of 11:11:06 armed the marker and pi was asked to shut down at
// 11:11:35 ("self-restart: the run settled with the ask armed: pi is asked to shut down now"), and the host
// started at 10:03:52 was still answering the same chat at 11:26 - /proc/2125572 alive, etimes 4502 s, and the
// parent of the shell the session was running tools in. The ask of 11:48:24, in a host started at 11:35:26, did
// the same thing again: armed, settled, no exit line in the journal.
//
// pi explains the wait in its own words (dist/modes/rpc/rpc-mode.js:610-620): it shuts down "if an extension
// requested it and nothing still needs the process: input is attached, no command (including a prompt that has
// not settled) is being handled, and the session is idle". A chat that keeps being used never offers that
// moment; the same shape did end a host at 10:03:53, when the conversation happened to go quiet.
//
// The bridge holds the process and already knows how to end it and raise a fresh one in the same directory:
// internal/agent/pi/live.go:245 Revive, whose detach path calls Client.Stop, whose first signal is a SIGTERM to
// the child's process group (internal/agent/pi/client.go:298) with the grace pi asks for to close what it
// spawned. One signal, because pi's own handlers say a repeated signal is the forced exit.

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// selfRestartTestSession stands one live session of a conversation whose project directory is `dir`, reporting
// through the fixture agent that counts the centre's asks about a live agent.
func selfRestartTestSession(t *testing.T, dir string, conv contract.ConversationID) (*Manager, *fakeAgent, *Session) {
	t.Helper()
	m := NewManager("/bin/false", nil, dir, 2)
	m.SetDetailStore(detailStoreWith(t, DetailFull, DetailFull))
	a := newFakeAgent(m, conv)
	s := &Session{Manager: m, ConvID: conv, Dir: dir, live: true, Status: "running", ctx: context.Background()}
	return m, a, s
}

// One accepted ask ends one host: at the moment the run that carried the ask has ended and the host is still
// answering, the centre is asked to replace that process, and it is asked exactly once.
func TestTheHostTheReaderAskedToRestartIsEndedOnce(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()
	conv := contract.ConversationIDFromInt64(4311)
	writeSelfRestartMarker(t, dir, time.Now(), 10*time.Minute, "the reader tapped to load the installed extension")
	_, a, s := selfRestartTestSession(t, dir, conv)

	if !s.endHostForSelfRestartAsk(time.Now()) {
		t.Fatal("the bridge let the host of an accepted self-restart ask keep answering: the ask is standing in the marker and the session is live")
	}
	if a.revives != 1 {
		t.Fatalf("the centre was asked to replace the host %d times, want exactly 1: %v", a.revives, a.revived)
	}

	// The same ask must not be answered again. A second signal is what pi's own handlers call a forced exit
	// ("Only a repeated signal forces exit during shutdown"), and the marker says nothing new.
	if s.endHostForSelfRestartAsk(time.Now()) {
		t.Fatal("one accepted ask ended the host twice")
	}
	if a.revives != 1 {
		t.Fatalf("the same ask was answered again: %d revives, want 1", a.revives)
	}
}

// A conversation nobody asked to restart, and an ask whose window has closed, are ordinary endings: the bridge
// ends nothing and says nothing - the same answer selfRestartAsk already gives when the exit is seen.
func TestAnOrdinaryEndingEndsNoHostAndSoDoesAClosedAsk(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	quiet := t.TempDir()
	_, aQuiet, sQuiet := selfRestartTestSession(t, quiet, contract.ConversationIDFromInt64(4312))
	if sQuiet.endHostForSelfRestartAsk(time.Now()) {
		t.Fatal("a conversation with no marker of its own was treated as a restart the reader asked for")
	}
	if aQuiet.revives != 0 {
		t.Fatalf("the host of a conversation nobody asked to restart was replaced: %v", aQuiet.revived)
	}

	closed := t.TempDir()
	// An ask of 20:38:43 whose window is ten minutes is not an act still owed at 20:52 - the marker's own
	// window is the bound, and the bridge does not invent a longer one.
	writeSelfRestartMarker(t, closed, time.Now().Add(-20*time.Minute), 10*time.Minute, "an ask whose window closed")
	_, aClosed, sClosed := selfRestartTestSession(t, closed, contract.ConversationIDFromInt64(4313))
	if sClosed.endHostForSelfRestartAsk(time.Now()) {
		t.Fatal("an ask whose window has closed was answered again")
	}
	if aClosed.revives != 0 {
		t.Fatalf("a closed ask replaced a host: %v", aClosed.revived)
	}
}

// The two states in which the process this bridge owns is not its to end: a session mid-compaction holds
// minutes of local work nothing can resume (AGENTS.md, and the cut valve already answers this question), and a
// detached session is a process whose lifetime the reader, not the centre, is holding.
func TestACompactionAndADetachedSessionKeepTheirHost(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	compacting := t.TempDir()
	writeSelfRestartMarker(t, compacting, time.Now(), 10*time.Minute, "the reader tapped while a compaction was running")
	_, aCompacting, sCompacting := selfRestartTestSession(t, compacting, contract.ConversationIDFromInt64(4314))
	sCompacting.mu.Lock()
	sCompacting.compactionStarted = time.Now()
	sCompacting.mu.Unlock()
	if sCompacting.endHostForSelfRestartAsk(time.Now()) {
		t.Fatal("a session inside its compaction clock was allowed to lose the process holding that work")
	}
	if aCompacting.revives != 0 {
		t.Fatalf("the host of a compacting session was replaced: %v", aCompacting.revived)
	}

	detached := t.TempDir()
	writeSelfRestartMarker(t, detached, time.Now(), 10*time.Minute, "the reader tapped in a detached session")
	_, aDetached, sDetached := selfRestartTestSession(t, detached, contract.ConversationIDFromInt64(4315))
	sDetached.mu.Lock()
	sDetached.detached = true
	sDetached.mu.Unlock()
	if sDetached.endHostForSelfRestartAsk(time.Now()) {
		t.Fatal("a detached session, whose process the reader is holding, was treated as the centre's to end")
	}
	if aDetached.revives != 0 {
		t.Fatalf("the host of a detached session was replaced: %v", aDetached.revived)
	}
}

// The marker of the conversation that asked is the only fact read, and it is read by the name the asking
// process derived: a directory with no marker of its own must not be answered from another conversation's ask.
func TestTheAskIsReadFromThisConversationsDirectoryOnly(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	asked := t.TempDir()
	other := t.TempDir()
	writeSelfRestartMarker(t, asked, time.Now(), 10*time.Minute, "the ask belongs to another chat")
	_, a, s := selfRestartTestSession(t, other, contract.ConversationIDFromInt64(4316))
	if s.endHostForSelfRestartAsk(time.Now()) {
		t.Fatal("a conversation whose directory holds no marker was ended on another conversation's ask")
	}
	// The marker the ask did land on is where the wake-up debt lives for the conversation that asked, and the
	// name the bridge reads is the one the extension wrote: this is the pair the machine already holds.
	if _, err := os.Stat(filepath.Join(filepath.Dir(selfRestartMarkerFile(asked)), filepath.Base(selfRestartMarkerFile(asked)))); err != nil {
		t.Fatalf("the marker helper itself cannot see the ask it was given: %v", err)
	}
	if a.revives != 0 {
		t.Fatalf("the host was replaced on another conversation's ask: %v", a.revived)
	}
}
