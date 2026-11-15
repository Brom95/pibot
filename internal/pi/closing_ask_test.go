package pi

import (
	"context"
	"github.com/brom/pibot/internal/manager"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// askTestSession builds a session the manager reports through, with the agent door stood in for: a run
// has to be able to ask the agent something without a live pi process in the way of the test.
// askRecorder records what the agent was asked. The ask is issued on its own goroutine on purpose (a
// handler that blocked on a call to the agent would hold the bus every other chat's events travel on),
// so the recording side and the asserting side are two goroutines, and an unsynchronised slice makes
// go test -race fail or pass depending on which one won - the same reason the bot side fakeTransport
// carries a lock.
type askRecorder struct {
	mu   sync.Mutex
	asks []agent.Ending
}

func newAskRecorder() *askRecorder { return &askRecorder{} }

func (r *askRecorder) record(ending agent.Ending) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.asks = append(r.asks, ending)
}

// count is how many asks have been recorded.
func (r *askRecorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.asks)
}

// all is a copy of the endings the centre handed to the ask door, in order.
func (r *askRecorder) all() []agent.Ending {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]agent.Ending{}, r.asks...)
}

func askTestSession(t *testing.T, asks *askRecorder) (*Manager, *Session, chan contract.Event) {
	t.Helper()
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetDetailStore(detailStoreWith(t, manager.DetailFull, manager.DetailFull))
	out := make(chan contract.Event, 32)
	m.OutputBus().Subscribe(out)
	t.Cleanup(func() { m.OutputBus().Unsubscribe(out) })
	s := &Session{Manager: m, ConvID: convOf(42), ctx: context.Background()}
	s.askCloser = func(_ context.Context, ending agent.Ending) error {
		asks.record(ending)
		return nil
	}
	return m, s, out
}

// The ask travels on its own goroutine on purpose: an event handler that blocks on a call to the agent
// would hold the bus that carries every other chat's events. So a test waits for what it is asserting
// instead of assuming the call already happened.
func waitForAsks(t *testing.T, asks *askRecorder, want int) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		if asks.count() >= want {
			return
		}
		select {
		case <-deadline:
			t.Fatalf("the agent was asked %d time(s) (%v), wanted %d", asks.count(), asks.all(), want)
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func assistantEnd(stop, text string) map[string]any {
	content := []any{}
	if text != "" {
		content = append(content, map[string]any{"type": "text", "text": text})
	}
	return map[string]any{"type": "agent_end", "messages": []any{map[string]any{"role": "assistant", "stopReason": stop, "content": content}}}
}

// waitRunClosing drains reports until a run-closing one appears, or the deadline says none did. Skipping
// the run_start the stream opens with is not sloppiness: the run's opening report is not what these
// assertions are about.
func waitRunClosing(t *testing.T, out chan contract.Event, want bool, what string) contract.Event {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case ev := <-out:
			if ev.Kind == contract.RunEnd || ev.Kind == contract.RunError {
				if !want {
					t.Fatalf("the run closed itself (%+v) before the closing ask had its chance; the outcome line is the fallback, not the first word", ev)
				}
				return ev
			}
		case <-deadline:
			if want {
				t.Fatalf("timed out waiting for %s", what)
			}
			return contract.Event{}
		}
	}
}

// TestARunThatLeftNoAnswerIsGivenBackToTheAgentBeforeItCloses is row 12.6 as the Master asked it: «почему
// бы … менеджеру просто не отправлять агенту \"you are finished without response\"». A run that ended the
// way a finished run ends with no answer text is asked once for the answer it did not write, and the
// closing line is held back until the ask has had its chance.
func TestARunThatLeftNoAnswerIsGivenBackToTheAgentBeforeItCloses(t *testing.T) {
	asks := newAskRecorder()
	_, s, out := askTestSession(t, asks)

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", ""))
	waitForAsks(t, asks, 1)
	// The property this centre owns: the run that ended with no words is held for an ask about that
	// ending, and the ending handed through the door is the one the record of the run says. Which sentence
	// that ending is asked in is the agent side's composition, and the Master's own wording (2026-11-03) -
	// the final message the reader never got, the question whether the run really finished - is measured
	// where it is written: TestTheAgentWordsAreStatedInEnglish in internal/agent/pi/agent_words_test.go.
	if asked := asks.all()[0]; asked.Reached != contract.RunEndingWithoutAnswerWords || asked.StoppedOn != "" {
		t.Fatalf("the ask was handed the ending %v, want the wordless ending this run ended on", asked)
	}
	waitRunClosing(t, out, false, "")

	// pi says it will continue no further. Row 12.13 (2026-11-03) moved this close onto the closing-ask
	// deadline rather than onto the settle itself, because the live daemon measured agent_end and
	// agent_settled in the same second while the continuation the ask produced opened thirteen seconds
	// later; the run still closes with the interface outcome line when its deadline passes with nothing.
	s.closingAskGrace = 200 * time.Millisecond
	s.feedHarnessEvent(map[string]any{"type": "agent_settled"})
	ev := waitRunClosing(t, out, true, "the held run_end")
	if strings.TrimSpace(ev.Text) != "" {
		t.Fatalf("the held ending invented text %q", ev.Text)
	}
}

// TestTheAnswerTheAgentWritesAfterTheAskClosesTheRun keeps the continuation inside the run the reader is
// watching: the text the agent then writes is the run's answer.
func TestTheAnswerTheAgentWritesAfterTheAskClosesTheRun(t *testing.T) {
	asks := newAskRecorder()
	_, s, out := askTestSession(t, asks)

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", ""))
	waitForAsks(t, asks, 1)

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", "Here is what I did, and what is still open."))

	ev := waitRunClosing(t, out, true, "the continuation run_end")
	if !strings.Contains(ev.Text, "Here is what I did") {
		t.Fatalf("the continuation closed as %+v, want a run_end carrying the answer the agent wrote", ev)
	}
	if asks.count() != 1 {
		t.Fatalf("the agent was asked %d times for one run: %v", asks.count(), asks.all())
	}
}

// TestTheAskIsMadeOnceForOneRun guards the loop this idea could otherwise start: a run whose ask also
// produced no words closes with the fallback rather than asking again.
func TestTheAskIsMadeOnceForOneRun(t *testing.T) {
	asks := newAskRecorder()
	_, s, out := askTestSession(t, asks)

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("stop", ""))
	waitForAsks(t, asks, 1)
	s.feedHarnessEvent(assistantEnd("stop", ""))
	if asks.count() != 1 {
		t.Fatalf("the agent was asked %d times (%v); one ask per run is the rule", asks.count(), asks.all())
	}
	waitRunClosing(t, out, true, "run_end for the run whose ask brought nothing")
}

// TestAUserStoppedRunIsNotAskedToContinue is the third scenario of the delta: a reader who stopped a run
// gets a stopped run, not an agent that resumes because the bridge wanted an answer.
func TestAUserStoppedRunIsNotAskedToContinue(t *testing.T) {
	asks := newAskRecorder()
	_, s, out := askTestSession(t, asks)

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	s.feedHarnessEvent(assistantEnd("aborted", ""))
	waitRunClosing(t, out, true, "run_end for the stopped run")
	time.Sleep(20 * time.Millisecond) // the ask is not supposed to happen at all, so give it the chance it must not take
	if asks.count() != 0 {
		t.Fatalf("a run the reader stopped was asked of the agent: %v", asks.all())
	}
}
