package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/contract"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// Row 8.1 of openspec/changes/carry-agent-questions-to-the-interface.
//
// Rows 2.4 and 3.4 left two places naming the same ending: the adapter classifier
// (agentpi.EndingKind, internal/agent/pi/protocol.go) and this package's own markup rule
// (harnessCallIsWhole). AGENTS.md allows one place. The kind the adapter measured travels on the cause the
// run-end event already carries - design.md decision D8 keeps the door signature as it is, and the centre
// does not hand the bridge a new parameter to grow.
//
// What these tests pin is where the outcome comes from: the name the centre passed, never this package's
// second reading of the text that happens to sit in the door. The markup rule keeps its use for stripping
// markup out of what the reader is served; it stops being evidence about which ending happened.

// endingKindBridge builds a bridge with one live draft, the state StreamFinaliseHandler reads.
func endingKindBridge() (*Bot, *fakeTransport) {
	ft := &fakeTransport{}
	b := &Bot{
		cfg:          &config.Config{WorkingDir: "/home/user/project"},
		tg:           ft,
		drafts:       map[int64]*tui.Draft{},
		bufferStates: map[int64]*tui.BufferWindow{},
		batches:      map[int64]*tui.BatchRun{},
		stoppedChats: map[int64]bool{},
	}
	wireAllPorts(b, &stubAgent{})
	b.draftMu.Lock()
	b.drafts[42] = &tui.Draft{DraftID: "d42"}
	b.draftMu.Unlock()
	return b, ft
}

// oneClosingLine returns the run's single notifying line, and names every delivery when the run sent some
// other number of them: an ending is told once, so a second notifying line is the defect, not a detail.
func oneClosingLine(t *testing.T, ft *fakeTransport) string {
	t.Helper()
	notify := notifyingDeliveries(ft)
	if len(notify) != 1 {
		t.Fatalf("the closing delivery sent %d notifying message(s), want exactly one: %s",
			len(notify), describeDeliveries(append(plainDeliveries(ft), richDeliveries(ft)...)))
	}
	return notify[0].text
}

// sentenceAsDelivered is a wording-table sentence the way the door hands it to Telegram: SendNotifying
// escapes it first, so a test that compares the table's own string would compare two different renderings
// of one sentence.
func sentenceAsDelivered(code tui.Code) string {
	return tui.ToTelegram(tui.Sentence(code))
}

// TestTheCallNotExecutedLineComesFromTheKindTheCentrePassed is the ending the Master reported on
// 2026-11-05 (Telegram message 18822): the run wrote its request to the reader as text, so nothing was
// asked and no answer could come. The adapter measured that ending and names it; the door has to write the
// line that says so. Read from the cause, not from the bridge's second guess at the text.
func TestTheCallNotExecutedLineComesFromTheKindTheCentrePassed(t *testing.T) {
	b, ft := endingKindBridge()

	b.StreamFinaliseHandler(context.Background(), 42, closingMarkupFixture, contract.RunEndingCallNotExecuted)

	if got, want := oneClosingLine(t, ft), tui.ToTelegram(tui.CallNotExecutedNotice("ask_user_question")); got != want {
		t.Errorf("the door wrote %q, want the line of an unexecuted call %q: the kind the centre passed did not decide the outcome", got, want)
	}
}

// TestTheKindTheCentrePassedOutranksTheBridgeOwnMarkupGuess is the same ending seen from the other kind:
// the centre says the run wrote no words, and the text sitting in the door looks like a call the harness
// never ran. Two readers of one shape is what AGENTS.md refuses, so the name the centre passed decides and
// the bridge keeps its hands off the meaning of the markup.
func TestTheKindTheCentrePassedOutranksTheBridgeOwnMarkupGuess(t *testing.T) {
	b, ft := endingKindBridge()

	b.StreamFinaliseHandler(context.Background(), 42, closingMarkupFixture, contract.RunEndingWithoutAnswerWords)

	line := oneClosingLine(t, ft)
	if want := sentenceAsDelivered(tui.RunClosedWithoutAnswer); line != want {
		t.Errorf("the door wrote %q, want the no-words line %q: the bridge re-read the markup and answered for the ending the centre already named", line, want)
	}
	if call := sentenceAsDelivered(tui.RunClosedCallNotExecuted); line == call {
		t.Fatalf("the door wrote the unexecuted-call line although the centre named the no-words ending")
	}
}

// TestAnEndingKindNeverArrivesAsAnInterruption keeps the third line out of the reach of both kinds: an
// ending the adapter measured is an ending the run reached on its own, and ⚠️ belongs to a stream that
// ended before its answer did - a thing no kind here claims.
func TestAnEndingKindNeverArrivesAsAnInterruption(t *testing.T) {
	for _, kind := range []string{contract.RunEndingCallNotExecuted, contract.RunEndingWithoutAnswerWords} {
		b, ft := endingKindBridge()

		b.StreamFinaliseHandler(context.Background(), 42, closingMarkupFixture, kind)

		line := oneClosingLine(t, ft)
		if interrupt := sentenceAsDelivered(tui.RunInterrupted); line == interrupt {
			t.Errorf("kind %q closed with the interruption line: the adapter measured an ending, not a stream that died", kind)
		}
		if strings.Contains(strings.ToLower(line), "interrupted before its answer") {
			t.Errorf("kind %q closed with the interruption line %q: the adapter measured an ending, not a stream that died", kind, line)
		}
	}
}
