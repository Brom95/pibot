package contract

import (
	"regexp"
	"strings"
)

// A run can reach its end without any answer words for two different reasons, and only the
// agent side that watched the run can tell them apart. The kinds live here because three
// layers act on the difference: the agent adapter reports which one it measured, the centre
// chooses what to send from the kind alone, and the interface owns the words it shows the
// reader. One name per ending, in one place, is what keeps each layer from deciding the
// same thing on its own (openspec/changes/carry-agent-questions-to-the-interface, task 1.2;
// the Master oriented this project on pi on 2026-11-05, and the adapter reports these kinds
// about the facade entity the kernel defines for extension UI).
//
// A kind carries no sentence: the words a reader reads belong to the interface that owns
// them, and the centre reads only the kind.
const (
	// RunEndingWithoutAnswerWords is the case of a run that produced no answer text and
	// reached its end with no question of its own still open.
	RunEndingWithoutAnswerWords = "without_answer_words"

	// RunEndingCallNotExecuted is the case of a run that wrote the request for a reader
	// answer as text, so the kernel never executed it and no answer was ever awaited. The
	// kind names what the adapter measured; it does not repeat a kernel method name, which
	// stays inside the adapter package that meets the kernel.
	RunEndingCallNotExecuted = "call_not_executed"

	// RunEndingAborted is the case of a run cut by a signal - the bridge draining for a restart it
	// was asked for, or a cancel that reached the process. pi spells the stop reason "aborted" and
	// carries its own sentence in the error field (measured 2026-11-09: run_error with "This
	// operation was aborted" at 16:08:36, 16:30:46 and 16:34:09, each seconds after a restart this
	// bridge requested). It is neither of the two endings above: the agent was not finished, and it
	// was not reaching for a tool - the run was stopped mid-work, and what it owes the reader is a
	// resume, not a request for words (openspec/changes/a-cut-run-comes-back-on-its-own, row 1.1).
	RunEndingAborted = "run_aborted"

	// RunEndingUndeclaredDeath names the one ending nobody measured: the side that watched the run said nothing
	// about how it ended, and the only fact left is that its process is gone. It exists so that a centre which
	// must still close the run - every draft it holds is already travelling on that run, and an open draft is
	// replayed by the next tap on a button that looks live - says which ending it is answering with instead of
	// publishing an empty cause that reads to a reader as an ordinary finish. The name is honest about its own
	// origin: it records the absence of a statement, and not a kind of ending.
	//
	// Measured on this machine: three sessions of one chat - 07:07:05, 09:29:03 and 10:59:57 UTC on 2026-11-17 -
	// closed with a run still in flight, each on the cause of a process that exited while a run was open, and in
	// every case the reader was left with a line that announced only the fact of the exit; at 10:58:44 he wrote
	// «закрывайся» because nothing had told him what had happened to the run. The same shape sits at 2026-11-14
	// 19:27:54, where the draft of a gone process replayed every 30 s for 4 min 3 s, and at 2026-11-17 13:26:06,
	// where the closing published stop="" kind="" over a run that had written 2 410 runes a second earlier.
	//
	// One name, spelled as decision 5 of design.md spells it. The name landed as ending_not_stated in d873b86,
	// the contract half row 2.1 needed early, and row 3.3 of the same change renamed it: nothing published the
	// old spelling - it sat in the set with no one writing it - and the name belongs to the bridge closing a run
	// it can no longer ask, not to a statement the agent side wrote. A statement carrying the old spelling is a
	// word this machine does not own from here on, which is what RunEndingIsKnown is for.
	RunEndingUndeclaredDeath = "process_death_without_statement"
)

// runEndingNames is the set of ending names this machine owns, and it is the only place that set is written.
// A reader of another side's words needs it: the extension in an agent's session names the ending it reached,
// and a name that is not in this set is a version skew between two halves of one machine, not an ending.
var runEndingNames = map[string]bool{
	RunEndingWithoutAnswerWords: true,
	RunEndingCallNotExecuted:    true,
	RunEndingAborted:            true,
	RunEndingUndeclaredDeath:    true,
}

// RunEndingIsKnown answers whether a name is one of this machine's ending names. The empty string answers
// false on purpose: a run that wrote its answer states no ending at all, and that is carried as no name, not
// as a name that means "nothing happened".
func RunEndingIsKnown(name string) bool {
	return runEndingNames[name]
}

// harnessCallFuncName finds the name a run wrote for the tool it wanted. The tag spelling is the one every
// measured case used; the attribute spelling is the one the harness writes in its other dialect.
//
// The tag shapes are measured, not imagined: they are the assistant texts recorded in this machine's session
// files on 2026-11-08 - a run reaching for a tool the session does not declare (read, tools.write) and a name
// the model invented outright (code, codecode_mode). A declared name never looks like this: the harness takes
// it as a call, and no such text is written at all.
var harnessCallFuncName = regexp.MustCompile("(?i)<function\\s*(?:[=:]\\s*([A-Za-z0-9_.\\-]+)|name\\s*=\\s*\"([^\"]+)\")")

// CallAsTextToolName answers which tool a run's text asked for, and returns the empty string when the text
// carries no readable name. It reports nothing else: whether that name is declared in a given session is a
// fact about the session and not about the text, and no caller should read a guess out of this answer.
func CallAsTextToolName(text string) string {
	found := harnessCallFuncName.FindStringSubmatch(text)
	if found == nil {
		return ""
	}
	for _, group := range found[1:] {
		if name := strings.TrimSpace(group); name != "" {
			return name
		}
	}
	return ""
}
