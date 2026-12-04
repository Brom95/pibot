package telegram

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// Row 4.1 of run-ending-policy-belongs-to-the-extension: the cause the centre sends for a process that died
// without the agent side ever saying how its run ended has to be said out loud as that death. Two sightings
// own the shape: 2026-11-14 19:27:54, where the draft of a gone process replayed every 30 s for 4 min 3 s,
// and 2026-11-17 13:26:06, where the closing carried stop="" kind="" over a run that had written 2 410 runes
// a second earlier. In both the reader was left with a line that announced nothing about what happened to
// the run.

// The outcome kind does not move: classifyRunStop already answers an unrecognised cause as an interruption,
// so the draft machine keeps the shape it has and only the words change (the row says it changes nothing
// else). This case holds that fact, so a later reader cannot "fix" the death by making it a new outcome.
func TestTheUndeclaredDeathIsAnInterruptionAndNotAFinishedRun(t *testing.T) {
	if got := classifyRunStop(contract.RunEndingUndeclaredDeath, ""); got != outcomeInterrupted {
		t.Fatalf("classifyRunStop(process_death_without_statement, \"\") = %v, want %v: a death nobody stated is never a finished answer", got, outcomeInterrupted)
	}
}

// The door has to write the death as a death. The kind the centre passed decides which sentence the chat
// gets, and the generic interruption line is not enough here: it says the stream ended before its answer
// did, which is true but not the fact the reader acts on. What he is owed is that the agent process died
// and never said how its run ended.
func TestTheUndeclaredDeathGetsASentenceThatNamesTheDeath(t *testing.T) {
	b, ft := endingKindBridge()
	b.StreamFinaliseHandler(context.Background(), 42, "", contract.RunEndingUndeclaredDeath)
	line := oneClosingLine(t, ft)
	if want := sentenceAsDelivered(RunDiedWithoutStatement); line != want {
		t.Fatalf("the door wrote %q, want the sentence of an undeclared death %q: the cause the centre passed did not decide the words. The run sent: %s", line, want, describeDeliveries(append(plainDeliveries(ft), richDeliveries(ft)...)))
	}
	if generic := sentenceAsDelivered(RunInterrupted); line == generic {
		t.Fatalf("an undeclared death closed with the generic interruption line %q: that sentence says the stream ended early, not that the agent process died without naming its end", generic)
	}
	said := strings.ToLower(Sentence(RunDiedWithoutStatement))
	for _, fact := range []string{"agent process", "without saying", "how its run ended"} {
		if !strings.Contains(said, fact) {
			t.Fatalf("the sentence of an undeclared death (%q) does not name %q", Sentence(RunDiedWithoutStatement), fact)
		}
	}
	// Nothing in it may read as a run that finished: that is the mistake the old empty cause let the reader
	// make at 10:58:44 on 2026-11-17, when he wrote «закрывайся» instead of sending his message again.
	for _, wrong := range []string{"finished", "completed", "done"} {
		if strings.Contains(said, wrong) {
			t.Fatalf("the sentence of an undeclared death reads as a finished run (%q names %q)", Sentence(RunDiedWithoutStatement), wrong)
		}
	}
}
