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
)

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
