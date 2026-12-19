package pi

// What a tool call reaches the rest of the bridge as: the tool and every argument the call carried.
//
// The adapter used to answer this question with a hint of its own - one argument picked out of a fixed
// list of names, its whitespace flattened, the line cut at 120 runes, and for a program the agent had
// written the names of the tools that program mentions in place of the program. That rendering is
// what the reader refused on 2026-11-10 (openspec change show-tool-calls-whole-while-they-run,
// Decision 1), and these cases are the shape of the refusal: a call is carried, not summarized.

import (
	"strings"
	"testing"
)

// TestToolCallCarriesEveryArgument: a call is shown with all of its arguments, not the one the
// adapter happens to recognise. The sample is the shape a live `bash` call arrived with
// (probes/sample-bash-2026-11-10.jsonl): the command, and beside it a timeout this adapter used to
// drop without saying that it had.
func TestToolCallCarriesEveryArgument(t *testing.T) {
	got := FormatToolAction(ToolAction{Name: "bash", Raw: `{"command":"go test ./...","timeout":90}`})
	want := "bash\ncommand = go test ./...\ntimeout = 90"
	if got != want {
		t.Fatalf("FormatToolAction =\n%q\nwant\n%q", got, want)
	}
}

// TestToolCallCarriesTheProgramTheAgentWrote: a script call is the program it ran. Naming the tools
// the program mentions was once thought enough; measured in the chat it left the reader with a line
// he could not check against anything, and with no way to tell a script call from a call that had
// merely mentioned scripts.
func TestToolCallCarriesTheProgramTheAgentWrote(t *testing.T) {
	raw := `{"code":"const a = await tools.bash({ command: 'echo probe-shell-line' })\nreturn text(a)"}`
	got := FormatToolAction(ToolAction{Name: "codemode", Raw: raw})
	if !strings.Contains(got, "const a = await tools.bash({ command: 'echo probe-shell-line' })") {
		t.Fatalf("the program the agent wrote did not reach the reader: %q", got)
	}
	if !strings.Contains(got, "\nreturn text(a)") {
		t.Fatalf("the program lost its own line breaks, so it reaches the reader as one long line: %q", got)
	}
	if strings.Contains(got, `\nreturn text(a)`) {
		t.Fatalf("the program travelled as escaped JSON text rather than as a program: %q", got)
	}
	if strings.Contains(got, `"code"`) {
		t.Fatalf("the argument name was left quoted as JSON rather than spoken: %q", got)
	}
}

// TestToolCallCarriesAnArgumentNoAdapterRecognises: an argument this adapter has no rule for is still
// the agent's own word about the call. The samples recorded the model handing a codemode script to
// `bash` as its command: a rendering that kept only the argument it recognised was, in the chat,
// indistinguishable from a rendering that understood the call.
//
// What a nested argument is carried as changed on 2026-11-10: it is walked into and every part named, so
// no part of it reaches the reader as JSON he has to decode with his eyes.
func TestToolCallCarriesAnArgumentNoAdapterRecognises(t *testing.T) {
	got := FormatToolAction(ToolAction{Name: "some_mcp_tool", Raw: `{"selector":{"kind":"thread","id":42},"verbose":true}`})
	want := "some_mcp_tool\nselector.id = 42\nselector.kind = thread\nverbose = true"
	if got != want {
		t.Fatalf("a nested argument was not carried part by part:\n got %q\nwant %q", got, want)
	}
}

// TestToolCallCarriesTheProgramInsideANestedArgument is the call the reader answered about on 2026-11-10
// («the escaping falls in, it is unreadable like this»): an `edit` carries its edits as a list of objects, and every
// line break of the program inside one arrives in JSON as the two characters `\` and `n`. The reader is
// given the program with its own line breaks, each part of the call named on a line of its own.
func TestToolCallCarriesTheProgramInsideANestedArgument(t *testing.T) {
	raw := `{"path":"internal/pi/manager.go","edits":[{"oldText":"a := 1\nb := 2","newText":"a := 1\nb := 3\n// note"}]}`
	got := FormatToolAction(ToolAction{Name: "edit", Raw: raw})
	if strings.Contains(got, `\n`) {
		t.Fatalf("the call reached the reader with escaped line breaks: %q", got)
	}
	for _, want := range []string{
		"edit\n",
		"edits[1].newText =\na := 1\nb := 3\n// note",
		"edits[1].oldText =\na := 1\nb := 2",
		"path = internal/pi/manager.go",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the call does not carry %q:\n%s", want, got)
		}
	}
	if strings.Count(got, "edits[1]") != 2 {
		t.Errorf("the two parts of the one edit are not each named once: %q", got)
	}
}

// TestToolCallNamesAnEmptyArgumentRatherThanDroppingIt keeps the walk honest about the parts of a call
// that hold nothing: an empty list or object is a fact about the call, and a line that says so is the
// least the reader can be given.
func TestToolCallNamesAnEmptyArgumentRatherThanDroppingIt(t *testing.T) {
	got := FormatToolAction(ToolAction{Name: "run", Raw: `{"args":[],"env":{},"text":""}`})
	for _, want := range []string{"args = []", "env = {}", `text = ""`} {
		if !strings.Contains(got, want) {
			t.Errorf("an empty argument is not named as %q: %q", want, got)
		}
	}
}

// TestToolCallCarriesEveryArgumentOfALiveProbeCall takes the arguments straight out of the recorded
// sample, so the rendering is checked against a call a real pi made rather than against an example
// written from the documentation.
func TestToolCallCarriesEveryArgumentOfALiveProbeCall(t *testing.T) {
	got := FormatToolAction(ToolAction{Name: "bash", Raw: `{"command":"seq 1 4000"}`})
	if got != "bash\ncommand = seq 1 4000" {
		t.Fatalf("FormatToolAction = %q, want the live call's own command", got)
	}
	got = FormatToolAction(ToolAction{Name: "read", Raw: `{"path":"/home/brom/.pi/agent/skills/plain-russian-prose/SKILL.md"}`})
	if got != "read\npath = /home/brom/.pi/agent/skills/plain-russian-prose/SKILL.md" {
		t.Fatalf("FormatToolAction = %q, want the live call's own path", got)
	}
}

// TestToolCallCarriesAnArgumentLongerThanAnyLineBoundThisAdapterUsed: the 120-rune bound is gone
// rather than raised. A script call of a few thousand runes reaches the bridge whole, and the
// interface decides what a message can carry - and says so when it cannot carry everything.
func TestToolCallCarriesAnArgumentLongerThanAnyLineBoundThisAdapterUsed(t *testing.T) {
	body := strings.Repeat("log('line'); ", 400) // ~5 200 runes of program
	got := FormatToolAction(ToolAction{Name: "codemode", Raw: `{"code":"` + body + `"}`})
	if strings.Contains(got, "…") {
		t.Fatalf("an argument is still cut short, with the ellipsis to prove it: %q", got)
	}
	if !strings.Contains(got, body) {
		t.Fatalf("a long argument did not reach the bridge whole: %d runes in, %d runes out", len([]rune(body)), len([]rune(got)))
	}
}

// TestToolCallOfSeveralArgumentsKeepsOneOrder: one call shown twice - once open, once finished - must
// not read as two different calls.
func TestToolCallOfSeveralArgumentsKeepsOneOrder(t *testing.T) {
	call := ToolAction{Name: "write", Raw: `{"content":"body","path":"openspec/x.md","overwrite":false}`}
	first := FormatToolAction(call)
	second := FormatToolAction(call)
	if first != second {
		t.Fatalf("one call rendered two ways:\n%s\n---\n%s", first, second)
	}
	if strings.Index(first, "content = body") > strings.Index(first, "overwrite = false") {
		t.Errorf("the arguments of one call came out in a different order than their names sort in: %q", first)
	}
}

// TestToolCallWithoutArgumentsIsNamedAlone: a call made with no arguments has nothing to carry, and
// naming it is the whole of what there is to show.
func TestToolCallWithoutArgumentsIsNamedAlone(t *testing.T) {
	for _, raw := range []string{"", `null`, `{}`, "  "} {
		if got := FormatToolAction(ToolAction{Name: "next_turn", Raw: raw}); got != "next_turn" {
			t.Errorf("a call with arguments %q rendered as %q, want the name alone", raw, got)
		}
	}
}

// TestToolCallCarriesArgumentsItCannotTakeApart: a payload that is not a JSON object is not thrown
// away. The bridge has no words of its own for it, so the text travels as it came.
func TestToolCallCarriesArgumentsItCannotTakeApart(t *testing.T) {
	got := FormatToolAction(ToolAction{Name: "mystery", Raw: `{"unclosed": `})
	if !strings.HasPrefix(got, "mystery\n") {
		t.Fatalf("a call this adapter cannot take apart lost its name: %q", got)
	}
	if !strings.Contains(got, `{"unclosed":`) {
		t.Fatalf("the payload was dropped rather than carried unchanged: %q", got)
	}
}
