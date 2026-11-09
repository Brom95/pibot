package pi

import (
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// Row 1.1 of openspec/changes/a-cut-run-comes-back-on-its-own.
//
// The journal of 2026-11-09 carries run_error with the text "This operation was aborted" at 16:08:36,
// 16:30:46 and 16:34:09 - each one seconds after a restart this bridge asked for. Until this row an
// errored ending named nothing at all, so the centre printed "Agent error: " plus pi's sentence and the
// reader was left to work out whether he caused it, the bridge caused it, or the model did.
//
// The name belongs to the adapter, the only side that watched the run. It is deliberately NOT the
// vocabulary of EndingKind: that one answers "does this run owe the reader its final words", and a run
// stopped mid-work owes a resume rather than a request for words. Two tests below hold that line.

func TestARunCutByASignalCarriesItsOwnEndingName(t *testing.T) {
	if got := CutRunEnding("aborted", ""); got != contract.RunEndingAborted {
		t.Errorf("CutRunEnding(aborted, no text) = %q, want %q: a cut is an ending of its own, not an unnamed error", got, contract.RunEndingAborted)
	}
	if got := CutRunEnding("aborted", "   "); got != contract.RunEndingAborted {
		t.Errorf("CutRunEnding with blank text = %q, want the cut name", got)
	}
	if got := CutRunEnding("stop", ""); got != "" {
		t.Errorf("CutRunEnding(stop, ...) = %q, want the empty string: a finished run is not a cut", got)
	}
	if got := CutRunEnding("aborted", "the answer the reader is waiting for"); got != "" {
		t.Errorf("CutRunEnding with answer words = %q, want the empty string: words are words", got)
	}
}

// TestTheCutNameDoesNotEnterTheOwedWordsVocabulary keeps the two vocabularies apart. The first pair of
// assertions is the one the store's owed-notice rule and the reader-stopped case depend on (turn_ending_test
// .go, run_ending_cause_test.go); the second says an ordinary model failure stays unnamed either way.
func TestTheCutNameDoesNotEnterTheOwedWordsVocabulary(t *testing.T) {
	if got := EndingKind("aborted", "This operation was aborted", ""); got != "" {
		t.Errorf("EndingKind(aborted, abort sentence, no text) = %q, want the empty string: a cut run does not owe final words, it owes a resume", got)
	}
	if got := EndedWithNoWords("aborted", "This operation was aborted", ""); got {
		t.Errorf("EndedWithNoWords read a cut run as the agent having nothing to say")
	}
	if got := EndingKind("error", "the model failed", ""); got != "" {
		t.Errorf("EndingKind(error, ...) = %q, want the empty string: an errored run is not a cut", got)
	}
	if got := CutRunEnding("error", "the model failed"); got != "" {
		t.Errorf("CutRunEnding(error, ...) = %q, want the empty string: a model failure is not a cut either", got)
	}
	if !EndedWithNoWords("stop", "", "") {
		t.Errorf("the no-words ending this function was written for stopped being it")
	}
}
