package manager

import (
	"github.com/brom/pibot/internal/agent"
	agentpi "github.com/brom/pibot/internal/agent/pi"
	"sync"
)

// The two doors a test of this package speaks through, and why they are two.
//
// feedHarnessEvent is the seam for a live agent's own words: the raw event is read by the adapter's reader,
// exactly as the live subscription reads it in a running daemon, and the notices that come out reach the
// centre's handler. A test that speaks this way measures the whole path this centre uses, reading included,
// and it is the door a test reaches for when the point of the test is what one agent's event became.
//
// feedNotice is the seam for a fact already translated: a test that is about what the centre decides — which
// run a notice belongs to, whether an ending is held for an ask, what a reader is owed — hands the notice
// over directly, in this project's words, and says nothing about which agent wrote it.

// feedHarnessEvent hands one of the live agent's own events through the reading this session was given, and
// delivers the notices it says. An event the reading says nothing about reaches the centre as nothing, which
// is the same answer the live bus gives.
// A test that feeds raw pi events still needs one reading per session, because the reconstruction of a
// run spans events: the pieces of one block, the result paired onto one call. Row 16.2 moved the
// reading to the side that raises the agent, so the reader a test holds is kept here, outside the
// Session, rather than as a field of it.
var testReaders = struct {
	mu sync.Mutex
	m  map[*Session]*agentpi.RunReader
}{m: map[*Session]*agentpi.RunReader{}}

func (s *Session) feedHarnessEvent(ev map[string]any) {
	testReaders.mu.Lock()
	reader := testReaders.m[s]
	if reader == nil {
		reader = agentpi.NewRunReader()
		testReaders.m[s] = reader
	}
	testReaders.mu.Unlock()
	for _, notice := range reader.Read(ev) {
		s.handleNotice(notice)
	}
}

// feedHarnessEvents hands a run's worth of events over in the order a live agent said them.
func (s *Session) feedHarnessEvents(evs ...map[string]any) {
	for _, ev := range evs {
		s.feedHarnessEvent(ev)
	}
}

// feedNotice delivers one thing a live agent said about its work, in the generalized agent's words, without
// any reading in between.
func (s *Session) feedNotice(n agent.Notice) {
	s.handleNotice(n)
}

// agentBegins and the rest are the short spellings tests of this package use when the notice is what the
// test is about. A test that needs an ending builds it itself: the ending is the fact under measurement.
func agentBegins() agent.Notice { return agent.Notice{Kind: agent.NoticeBegins} }

func agentSettled() agent.Notice { return agent.Notice{Kind: agent.NoticeSettled} }

func agentExitedNotice() agent.Notice { return agent.Notice{Kind: agent.NoticeExited} }

// endingOfHarnessEvent reads one agent_end event through the same reading the live path uses, and hands back the
// ending that reading says. A test about what this centre decides about an ending still starts from the event the
// agent sent, because that is where an ending comes from — what it hands to the centre is the ending, not the map
// it travelled in, and a centre that read the map would be the entanglement row 16.1 of
// layered-module-architecture removes.
func endingOfHarnessEvent(ev map[string]any) *agent.Ending {
	for _, notice := range agentpi.NewRunReader().Read(ev) {
		if notice.Kind == agent.NoticeEnds {
			return notice.Ending
		}
	}
	return nil
}
