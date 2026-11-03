package pi

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// askTestSession builds a session the manager reports through, with the agent door stood in for: a run
// has to be able to ask the agent something without a live pi process in the way of the test.
func askTestSession(t *testing.T, asks *[]string) (*Manager, *Session, chan contract.Event) {
	t.Helper()
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetDetailStore(detailStoreWith(t, DetailFull, DetailFull))
	out := make(chan contract.Event, 32)
	m.OutputBus().Subscribe(out)
	t.Cleanup(func() { m.OutputBus().Unsubscribe(out) })
	s := &Session{Manager: m, ChatID: 42, ctx: context.Background()}
	s.askCloser = func(_ context.Context, message string) error {
		*asks = append(*asks, message)
		return nil
	}
	return m, s, out
}

// The ask travels on its own goroutine on purpose: an event handler that blocks on a call to the agent
// would hold the bus that carries every other chat's events. So a test waits for what it is asserting
// instead of assuming the call already happened.
func waitForAsks(t *testing.T, asks *[]string, want int) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		if len(*asks) >= want {
			return
		}
		select {
		case <-deadline:
			t.Fatalf("the agent was asked %d time(s) (%v), wanted %d", len(*asks), *asks, want)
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
	var asks []string
	_, s, out := askTestSession(t, &asks)

	s.handleEvent(map[string]any{"type": "agent_start"})
	s.handleEvent(assistantEnd("stop", ""))
	waitForAsks(t, &asks, 1)
	// The property this asserts is the Master's own wording (2026-11-03): the ask names the final message
	// the reader never got and asks whether the run really finished. The old ask forbade a tool call; the
	// Master's question leaves the agent free to finish unfinished work, and the rule that keeps a run from
	// closing on working blocks lives in the closing delivery's prose rule, not in the ask's phrasing.
	lowered := strings.ToLower(asks[0])
	for _, needed := range []string{"without", "final message", "really finish"} {
		if !strings.Contains(lowered, needed) {
			t.Fatalf("the ask reads %q: it does not carry %q, which is the Master's sentence", asks[0], needed)
		}
	}
	waitRunClosing(t, out, false, "")

	// pi says it will continue no further: the held ending closes the run, and the interface outcome line
	// is what the bridge then delivers.
	s.handleEvent(map[string]any{"type": "agent_settled"})
	ev := waitRunClosing(t, out, true, "the held run_end")
	if strings.TrimSpace(ev.Text) != "" {
		t.Fatalf("the held ending invented text %q", ev.Text)
	}
}

// TestTheAnswerTheAgentWritesAfterTheAskClosesTheRun keeps the continuation inside the run the reader is
// watching: the text the agent then writes is the run's answer.
func TestTheAnswerTheAgentWritesAfterTheAskClosesTheRun(t *testing.T) {
	var asks []string
	_, s, out := askTestSession(t, &asks)

	s.handleEvent(map[string]any{"type": "agent_start"})
	s.handleEvent(assistantEnd("stop", ""))
	waitForAsks(t, &asks, 1)

	s.handleEvent(map[string]any{"type": "agent_start"})
	s.handleEvent(assistantEnd("stop", "Here is what I did, and what is still open."))

	ev := waitRunClosing(t, out, true, "the continuation run_end")
	if !strings.Contains(ev.Text, "Here is what I did") {
		t.Fatalf("the continuation closed as %+v, want a run_end carrying the answer the agent wrote", ev)
	}
	if len(asks) != 1 {
		t.Fatalf("the agent was asked %d times for one run: %v", len(asks), asks)
	}
}

// TestTheAskIsMadeOnceForOneRun guards the loop this idea could otherwise start: a run whose ask also
// produced no words closes with the fallback rather than asking again.
func TestTheAskIsMadeOnceForOneRun(t *testing.T) {
	var asks []string
	_, s, out := askTestSession(t, &asks)

	s.handleEvent(map[string]any{"type": "agent_start"})
	s.handleEvent(assistantEnd("stop", ""))
	waitForAsks(t, &asks, 1)
	s.handleEvent(assistantEnd("stop", ""))
	if len(asks) != 1 {
		t.Fatalf("the agent was asked %d times (%v); one ask per run is the rule", len(asks), asks)
	}
	waitRunClosing(t, out, true, "run_end for the run whose ask brought nothing")
}

// TestAUserStoppedRunIsNotAskedToContinue is the third scenario of the delta: a reader who stopped a run
// gets a stopped run, not an agent that resumes because the bridge wanted an answer.
func TestAUserStoppedRunIsNotAskedToContinue(t *testing.T) {
	var asks []string
	_, s, out := askTestSession(t, &asks)

	s.handleEvent(map[string]any{"type": "agent_start"})
	s.handleEvent(assistantEnd("aborted", ""))
	waitRunClosing(t, out, true, "run_end for the stopped run")
	time.Sleep(20 * time.Millisecond) // the ask is not supposed to happen at all, so give it the chance it must not take
	if len(asks) != 0 {
		t.Fatalf("a run the reader stopped was asked of the agent: %v", asks)
	}
}
