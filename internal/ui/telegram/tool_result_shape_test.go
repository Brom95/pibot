package telegram

// What a finished call reports about itself, read from the live samples beside this change
// (probes/README.md states how they were taken). These four claims are the difference between a
// collapsed line that tells the truth and one that repeats a documented field the result does not
// actually fill: the samples are what a run carried, and they disagree with the prose.

import (
	"strings"
	"testing"
)

func TestParserReadsTheLiveResultShapeOfACleanShellCall(t *testing.T) {
	shape, ok := ReadToolResultShape("bash", liveBashClean)
	if !ok {
		t.Fatalf("a live result the run reported was refused: %s", liveBashClean)
	}
	if !shape.Completed {
		t.Errorf("a call whose exit_code is 0 is reported as having failed: %+v", shape)
	}
	if shape.Truncated || shape.OutputFileSet {
		t.Errorf("a call that reported all of its output is reported as a window: %+v", shape)
	}
	if !strings.Contains(shape.Text, "probe-shell-line") {
		t.Errorf("the text of the result was not taken out of the object that carried it: %q", shape.Text)
	}
}

func TestParserReadsTheLiveResultShapeOfAFailedShellCall(t *testing.T) {
	shape, ok := ReadToolResultShape("bash", liveBashExited2)
	if !ok {
		t.Fatalf("a live failing result was refused: %s", liveBashExited2)
	}
	if shape.Completed {
		t.Error("a call whose exit_code is 2 is reported as having completed")
	}
}

// TestParserReadsTheLiveCutWhereTheLiveResultKeepsIt is the measured heart of this file. In this very
// result structuredContent.truncated says false and no full_output_path key exists, while
// structuredContent.output holds all 18 893 bytes and the content item holds only the 9 999-byte window
// the agent was given. The cut is recorded in details.truncation.truncated and the whole text in
// details.fullOutputPath.
func TestParserReadsTheLiveCutWhereTheLiveResultKeepsIt(t *testing.T) {
	if !strings.Contains(liveBashTruncated, `"truncated":false`) {
		t.Fatal("the sample is no longer the one the probe recorded: it has to be the result whose documented truncated flag reads false")
	}
	shape, ok := ReadToolResultShape("bash", liveBashTruncated)
	if !ok {
		t.Fatalf("a live truncated result was refused: %s", liveBashTruncated)
	}
	if !shape.Truncated {
		t.Error("a result whose output was cut is reported as complete: the reader would read a 2 000-line window as the whole answer")
	}
	if !shape.OutputFileSet || shape.OutputFile != "/tmp/pi-bash-1cdd7363bd0384e9.log" {
		t.Errorf("whole-text file = %q (set=%v), want the path the result names in details.fullOutputPath", shape.OutputFile, shape.OutputFileSet)
	}
}

// TestParserReadsTheLiveScriptThatThrew: a script result reports its own failure in the header of its
// content items, and the flag beside it agrees.
func TestParserReadsTheLiveScriptThatThrew(t *testing.T) {
	shape, ok := ReadToolResultShape("codemode", liveCodemodeFailed)
	if !ok {
		t.Fatalf("a live failed script result was refused: %s", liveCodemodeFailed)
	}
	if shape.Completed {
		t.Errorf("a result naming «Script failed» is reported as completed: %s", liveCodemodeFailed)
	}
	if !strings.Contains(shape.Text, "Script error:") || !strings.Contains(shape.Text, "probe-failure") {
		t.Errorf("the error the script threw is not in the text the reader is given: %q", shape.Text)
	}
	if shape.WallTime == "" {
		t.Error("the step wrote its own wall time into its header and this reader did not see it")
	}
}

// TestParserReadsTheTextOfALiveScriptWhole: the parts, the console markup and the outcome header are
// the step's own words, so they all reach the text - and none of them is reworded here.
func TestParserReadsTheTextOfALiveScriptWhole(t *testing.T) {
	shape, ok := ReadToolResultShape("codemode", liveCodemodeNestedCall)
	if !ok {
		t.Fatalf("a live codemode result was refused: %s", liveCodemodeNestedCall)
	}
	if !shape.Completed || !shape.TextFromEnvelope {
		t.Fatalf("a completed script result is misread: %+v", shape)
	}
	for _, want := range []string{"Script completed", "Wall time 0.1 seconds", "first item", "<console_output>", "probe-console-line"} {
		if !strings.Contains(shape.Text, want) {
			t.Errorf("the text of the result lost %q:\n%s", want, shape.Text)
		}
	}
}

// TestParserSaysSoWhenAResultReportsNothingAboutItself: a result that carries no report of its own is
// still shown whole by the block, and this function declines rather than inventing facts for the
// collapsed line to repeat.
func TestParserSaysSoWhenAResultReportsNothingAboutItself(t *testing.T) {
	if _, ok := ReadToolResultShape("mcp__elsewhere__thing", "words, no shape at all"); ok {
		t.Error("a result carrying no report was given one")
	}
	shape, ok := ReadToolResultShape("bash", "exit code 3\nsome prose the tool wrote")
	if !ok {
		t.Fatal("the documented plain-text shape of a shell result stopped being read")
	}
	if shape.Completed {
		t.Error("a plain-text shell result reporting a non-zero exit is reported as completed")
	}
}
