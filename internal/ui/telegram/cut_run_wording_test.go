package telegram

import (
	"strings"
	"testing"
)

// Row 3.1 of openspec/changes/a-cut-run-comes-back-on-its-own: three facts about a run this bridge cut or
// carried, said in three different sentences, and not one of them asking the reader to send his message
// again. The bridge is the one that cut the run; a resend it wants is its own errand.
func TestTheThreeCutRunSentencesSayThreeDifferentThings(t *testing.T) {
	resumed := CutRunWords(CutRunResumed, 2, "")
	stopped := CutRunWords(CutRunStoppedByReader, 0, "")
	unknown := CutRunWords(CutRunUnknownCause, 0, "the run left no session reference to return to")

	for _, pair := range [][2]string{{"resumed/stopped", resumed + "|" + stopped}, {"resumed/unknown", resumed + "|" + unknown}, {"stopped/unknown", stopped + "|" + unknown}} {
		parts := strings.SplitN(pair[1], "|", 2)
		if parts[0] == parts[1] {
			t.Errorf("the sentences for %s are the same words: %q", pair[0], parts[0])
		}
	}
	if !strings.Contains(unknown, "no session reference") {
		t.Errorf("the cause clause is not carried into the sentence: %q", unknown)
	}
	if !strings.Contains(resumed, "2") {
		t.Errorf("the attempts left are not stated: %q", resumed)
	}
}

// TestNoCutRunSentenceAsksTheReaderToSendAnythingAgain is the line row 3.1 draws: the reader is never the one
// who re-sends because this bridge dropped a run.
func TestNoCutRunSentenceAsksTheReaderToSendAnythingAgain(t *testing.T) {
	for _, sentence := range []string{
		CutRunWords(CutRunResumed, 3, ""),
		CutRunWords(CutRunStoppedByReader, 0, ""),
		CutRunWords(CutRunUnknownCause, 0, "the harness is gone"),
	} {
		low := strings.ToLower(sentence)
		for _, forbidden := range []string{"again", "resend", "send your message", "send it again", "try once more"} {
			if strings.Contains(low, forbidden) {
				t.Fatalf("a cut-run sentence asks the reader for %q: %q", forbidden, sentence)
			}
		}
	}
}
