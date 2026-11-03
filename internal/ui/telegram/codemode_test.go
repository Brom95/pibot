package telegram

import (
	"strings"
	"testing"
)

// The Master's OpenSpec change readable-codemode-tool-output holds that a script tool call stays a
// tool call, and that its documented parts are separated: what the step did, how long it ran, how
// many output parts it produced, the script, each part, the console lines, the error, and - for a
// shell call whose output was cut - where the full text is. These tests were written first and were
// red against the tree, which had no parser and no notion of a script result at all.

const oneItem = "Script completed\nWall time 1.1 seconds\nOutput:\n\nготово: слои разобраны\n"

func TestACompletedScriptNamesItsOutcomeWallTimeAndPartCount(t *testing.T) {
	res, ok := ParseScriptResult("codemode", oneItem)
	if !ok {
		t.Fatalf("ParseScriptResult did not recognise a completed codemode result it is written for: %q", oneItem)
	}
	if !res.Completed {
		t.Fatalf("a completed script was read as failed: %+v", res)
	}
	if res.WallTime != "1.1 seconds" {
		t.Fatalf("wall time read %q, wanted %q", res.WallTime, "1.1 seconds")
	}
	if len(res.Items) != 1 || !strings.Contains(res.Items[0], "готово") {
		t.Fatalf("output parts read %v, wanted the one item the result carries", res.Items)
	}
}

const twoItems = "Script completed\nWall time 0.4 seconds\nOutput:\n\n==> text 1/2 <==\nпервая часть\n==> text 2/2 <==\nвторая часть\n"

func TestSeparatorMarkersAreConsumedAndNeverShown(t *testing.T) {
	res, ok := ParseScriptResult("codemode", twoItems)
	if !ok {
		t.Fatalf("a two-item codemode result was not recognised: %q", twoItems)
	}
	if len(res.Items) != 2 {
		t.Fatalf("parts read %v, wanted two separate items", res.Items)
	}
	for _, item := range res.Items {
		if strings.Contains(item, "==> text") {
			t.Fatalf("a separator marker from the result text reached the reader: %q", item)
		}
	}
	if res.Items[0] != "первая часть" || res.Items[1] != "вторая часть" {
		t.Fatalf("parts read %v, wanted the payload of each marker section", res.Items)
	}
}

const withConsole = "Script completed\nWall time 2.0 seconds\nOutput:\n\n==> console_output <==\nconsole line one\nconsole line two\n==> text 1/1 <==\nответ\n"

func TestConsoleLinesAreSeparatedFromAnswerItems(t *testing.T) {
	res, ok := ParseScriptResult("codemode", withConsole)
	if !ok {
		t.Fatalf("a codemode result carrying a console block was not recognised: %q", withConsole)
	}
	if !strings.Contains(res.Console, "console line one") || !strings.Contains(res.Console, "console line two") {
		t.Fatalf("console lines read %q, wanted both lines the result carries", res.Console)
	}
	if len(res.Items) != 1 || res.Items[0] != "ответ" {
		t.Fatalf("the console block was mixed into the output parts: %v", res.Items)
	}
}

const failedScript = "Script failed\nWall time 0.0 seconds\nOutput:\n\nScript error:\nSyntaxError: Unexpected token\n\nNo tool calls were made.\n"

func TestAFailedScriptReadsAsAFailureWithItsErrorApart(t *testing.T) {
	res, ok := ParseScriptResult("codemode", failedScript)
	if !ok {
		t.Fatalf("a failed codemode result was not recognised: %q", failedScript)
	}
	if res.Completed {
		t.Fatalf("a failed script was read as completed: %+v", res)
	}
	if !strings.Contains(res.Error, "SyntaxError") {
		t.Fatalf("the error read %q, wanted the script error the result names", res.Error)
	}
}

const cutBash = "{\n  \"exit_code\": 0,\n  \"full_output_path\": \"/tmp/pi-out-1234\",\n  \"output\": \"last lines\",\n  \"truncated\": true\n}\n"

func TestAShellCallThatWasCutNamesTheFileHoldingTheFullText(t *testing.T) {
	res, ok := ParseScriptResult("bash", cutBash)
	if !ok {
		t.Fatalf("a truncated bash result was not recognised: %q", cutBash)
	}
	if !res.OutputFileSet || res.OutputFile != "/tmp/pi-out-1234" {
		t.Fatalf("the file holding the full text read %q (present=%v), wanted /tmp/pi-out-1234", res.OutputFile, res.OutputFileSet)
	}
	if !strings.Contains(res.Items[0], "last lines") {
		t.Fatalf("the kept output read %v", res.Items)
	}
}

func TestAToolThisPresentationDoesNotKnowIsLeftAlone(t *testing.T) {
	if _, ok := ParseScriptResult("read", "some text a parser has no rule for"); ok {
		t.Fatalf("ParseScriptResult claimed a tool it is not written for; an unrecognised shape must keep today's presentation rather than guess")
	}
	if _, ok := ParseScriptResult("codemode", "a sentence with none of the documented parts"); ok {
		t.Fatalf("ParseScriptResult invented structure a documented result does not carry: %q", "a sentence with none of the documented parts")
	}
}
