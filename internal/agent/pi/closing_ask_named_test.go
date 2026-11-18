package pi

import (
	"strings"
	"testing"
)

// openspec/changes/the-run-reached-for-a-tool-it-was-not-given.
//
// The ask the bridge sends for an ending whose request never ran used to say "re-issue the call in the form
// this harness takes calls". The form was never the failure: every case measured on 2026-11-08 wrote markup
// the bridge could read and asked for a tool the session does not declare (read, tools.write, code,
// codecode_mode), and an agent told to re-issue re-issued that same name. The ask now names the name and
// says what is wrong with it, and it keeps the two facts it always carried: the run is not finished, and the
// reader has no answer.

func TestTheAskNamesTheToolTheHarnessCouldNotTake(t *testing.T) {
	ask := ClosingAskForUnexecutedCallNamed("read")
	for _, want := range []string{"'read'", "declares no tool of that name", "The run is not finished", "the reader has no answer"} {
		if !strings.Contains(ask, want) {
			t.Errorf("the ask %q does not carry %q", ask, want)
		}
	}
	if strings.Contains(ask, "Re-issue the call in the form") {
		t.Errorf("the ask still sends the agent to fix the shape of a request whose name is the failure: %q", ask)
	}
}

// 2026-11-09: four calls in one session were written as tools_bash and tools_write at the top level, and
// each cost a whole closing ask. The name is not made up in that shape - it is how a codemode script
// addresses a tool - so the ask says the script form instead of leaving the agent to rediscover it.
func TestClosingAskNamesTheScriptFormForANestedToolName(t *testing.T) {
	ask := ClosingAskForUnexecutedCallNamed("tools_write")
	for _, want := range []string{"'tools_write'", "no tool of that name", "inside a codemode script", "tools.write(", "The run is not finished", "the reader has no answer"} {
		if !strings.Contains(ask, want) {
			t.Errorf("the ask %q does not carry %q", ask, want)
		}
	}
	if strings.Contains(ask, "call a tool this session does declare") {
		t.Errorf("the nested ask still sends the agent off to find a tool by itself: %q", ask)
	}
	// A name the model made up keeps the sentence exactly as it was: no script hint, and no claim about a
	// mode the bridge did not measure. A name the harness itself owns gets the mode and the form, and that is
	// what rows 1.1 and 1.2 of this change hold.
	for _, name := range []string{"code", "code_mode_note", "tools_"} {
		got := ClosingAskForUnexecutedCallNamed(name)
		if strings.Contains(got, "codemode script") || strings.Contains(got, "tools.") {
			t.Errorf("the script hint leaked onto the name %q: %q", name, got)
		}
	}
	for _, name := range []string{"read", "write", "edit", "bash"} {
		got := ClosingAskForUnexecutedCallNamed(name)
		if !strings.Contains(got, "codemode only") || !strings.Contains(got, "tools."+name+"(") {
			t.Errorf("the ask for the harness name %q lost the mode or the script form: %q", name, got)
		}
	}
	if got := ClosingAskForUnexecutedCallNamed("tools_bash"); !strings.Contains(got, "tools.bash(") {
		t.Errorf("the nested ask lost the script form: %q", got)
	}
}

// A name is only ever spoken when it was read. No name in the text, no name in the sentence.
func TestTheAskSpeaksNoToolItDidNotRead(t *testing.T) {
	if got := ClosingAskForUnexecutedCallNamed(""); got != ClosingAskForUnexecutedCall {
		t.Errorf("an empty name reworded the ask: %q", got)
	}
	if got := ClosingAskForUnexecutedCallNamed("   "); got != ClosingAskForUnexecutedCall {
		t.Errorf("a blank name reworded the ask: %q", got)
	}
	if got := ClosingAskWithToolName(EndingCallAsText, "code"); !strings.Contains(got, "'code'") {
		t.Errorf("ClosingAskWithToolName lost the name: %q", got)
	}
}

// The other ending keeps the sentence the Master chose, byte for byte, whatever name the text carried: the
// no-words ending is not the ending that reached for a tool.
func TestTheNoWordsAskIsNotRewordedByAToolName(t *testing.T) {
	if got := ClosingAskWithToolName(EndingNoWords, "read"); got != ClosingAsk {
		t.Errorf("ClosingAskWithToolName reworded the no-words ask: %q", got)
	}
	if got := ClosingAskFor(EndingCallAsText); got != ClosingAskForUnexecutedCall {
		t.Errorf("ClosingAskFor is no longer the nameless sentence: %q", got)
	}
}

// The wake-up speaks the same sentence from the record, so a bridge that finds this ending later names the
// same tool the bridge that stood in the ending would have named.
func TestTheAskDrivenFromARecordNamesTheSameTool(t *testing.T) {
	fromRecord := ClosingAskAfterRestart(EndingCallAsText, "tools.write")
	live := ClosingAskForUnexecutedCallNamed("tools.write")
	if !strings.Contains(fromRecord, "'tools.write'") {
		t.Errorf("the ask driven from a record lost the name: %q", fromRecord)
	}
	if !strings.Contains(fromRecord, live) {
		t.Errorf("the wake-up rewords the ending it read: %q does not hold %q", fromRecord, live)
	}
	if got := ClosingAskAfterRestart("", "read"); got != "" {
		t.Errorf("an ending no ask belongs to was answered with a sentence: %q", got)
	}
}
