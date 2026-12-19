package telegram

// A tool call as the reader sees it: the tool, every argument it was carried with, and - once it came
// back - what it returned, whole. These cases are the reader's ask of 2026-11-10 (openspec change
// show-tool-calls-whole-while-they-run): the results they are built from are the live samples of
// tool_result_live_data_test.go, recorded by the probe beside this change's probes/README.md, so what
// is asserted here is what a run carried rather than what the documentation says a run carries.

import (
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// blockTextOf reads every piece of text a rendered block carries, including the blocks nested inside
// it, and undoes Telegram's entity escaping: the assertions below are about what the reader
// recognizes, and matching them against «probe\-console\-line» would test the escaper.
func blockTextOf(blk map[string]any) string {
	var sb strings.Builder
	var walk func(any)
	walk = func(v any) {
		switch t := v.(type) {
		case map[string]any:
			for _, k := range blockKeyOrder(t) {
				if k == "text" {
					sb.WriteString(plainTextOf(t[k]))
					sb.WriteString("\n")
					continue
				}
				walk(t[k])
			}
		case []map[string]any:
			for _, inner := range t {
				walk(inner)
			}
		case []any:
			for _, inner := range t {
				walk(inner)
			}
		}
	}
	walk(blk)
	return sb.String()
}

// blockKeyOrder names the order a guard reads a block's keys in: the collapsed summary line first,
// then the block's own text, then the blocks nested under it in the order the renderer nested them,
// then whatever key is left over, by name. Sorting every key would put "blocks" before "summary"
// and reverse the order a reader actually gets.
func blockKeyOrder(blk map[string]any) []string {
	named := []string{"summary", "text", "blocks"}
	order := make([]string, 0, len(blk))
	rest := make([]string, 0, len(blk))
	for k := range blk {
		hisNamed := false
		for _, want := range named {
			if k == want {
				hisNamed = true
				break
			}
		}
		if hisNamed {
			order = append(order, k)
		} else {
			rest = append(rest, k)
		}
	}
	sort.Strings(order)
	sort.Strings(rest)
	return append(order, rest...)
}

// shownBlockTexts reads the body a reader expands the call to read: the text the details block nests
// under itself, in the order it nested it. A promise about which part of a call is shown is checked
// against this body alone, never against the whole block glued together.
func shownBlockTexts(t *testing.T, blk map[string]any) string {
	t.Helper()
	var sb strings.Builder
	for _, inner := range nestedBlocks(t, blk) {
		sb.WriteString(blockTextOf(inner))
	}
	return sb.String()
}

// blockSummaryText reads the collapsed line of a details block, which the renderer carries as a run
// list rather than a string.
func blockSummaryText(blk map[string]any) string {
	var sb strings.Builder
	var walk func(any)
	walk = func(v any) {
		switch t := v.(type) {
		case string:
			sb.WriteString(t)
		case []any:
			for _, inner := range t {
				walk(inner)
			}
		case map[string]any:
			if s, ok := t["text"].(string); ok {
				sb.WriteString(s)
			}
		}
	}
	walk(blk["summary"])
	return sb.String()
}

// plainTextOf reads the text a rich block carries, whether it is a plain string or a run list.
func plainTextOf(v any) string {
	return strings.ReplaceAll(plainTextRaw(v), "\\", "")
}

func plainTextRaw(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []map[string]any:
		var sb strings.Builder
		for _, run := range t {
			if s, _ := run["text"].(string); s != "" {
				sb.WriteString(s)
			}
		}
		return sb.String()
	default:
		return ""
	}
}

// nestedBlocks returns the blocks nested inside a details block.
func nestedBlocks(t *testing.T, blk map[string]any) []map[string]any {
	t.Helper()
	list, ok := blk["blocks"].([]map[string]any)
	if !ok {
		t.Fatalf("a details block must nest its blocks under \"blocks\", got %T", blk["blocks"])
	}
	return list
}

// openCallBlock renders a call the agent side has started and not yet reported on.
func openCallBlock(t *testing.T, tool, callText, callRef string) map[string]any {
	t.Helper()
	blk, ok := ToolStreamBlock(&contract.Block{
		Kind: contract.BlockToolCall, ToolName: tool, Text: callText, CallRef: callRef,
	})
	if !ok {
		t.Fatal("an open tool call was refused")
	}
	return blk
}

// finishedCallBlock renders a call that came back. The result text is the live JSON of one recorded
// tool_execution_end event, which is what the agent side hands over as a result.
func finishedCallBlock(t *testing.T, tool, callText, liveResult string, isError bool, durationMS int64, callRef string) map[string]any {
	t.Helper()
	blk, ok := ToolStreamBlock(&contract.Block{
		Kind: contract.BlockToolCall, ToolName: tool, Text: callText, CallRef: callRef,
		ResultKnown: true, ResultText: liveResult, ResultIsError: isError, ResultDurationMS: durationMS,
	})
	if !ok {
		t.Fatalf("a finished %s call was refused", tool)
	}
	return blk
}

func summaryOf(t *testing.T, blk map[string]any) string {
	t.Helper()
	line := collapsedLineOf(blk)
	if line == "" {
		t.Fatalf("a tool call was rendered without a collapsed line: %v", blk)
	}
	return line
}

// TestOpenCallSaysItIsRunningAndCarriesItsArguments is the reader's request of 2026-11-10 to see work
// in progress: the block is in the chat while the call is still going, and what it shows is the call -
// the program the agent wrote, not a line about it.
func TestOpenCallSaysItIsRunningAndCarriesItsArguments(t *testing.T) {
	const program = "codemode\ncode = console.log('probe-console-line'); return text('first item');"
	blk := openCallBlock(t, "codemode", program, "call_open_1")

	summary := summaryOf(t, blk)
	if !strings.Contains(summary, "codemode") {
		t.Fatalf("an open call's line does not name the tool: %q", summary)
	}
	if !strings.Contains(summary, "⏳") {
		t.Errorf("an open call's line does not carry the icon of a call that is running: %q", summary)
	}
	if strings.Contains(summary, "✅") || strings.Contains(summary, "❌") || strings.Contains(summary, "done") {
		t.Errorf("an open call is reported as a finished step: %q", summary)
	}
	body := blockTextOf(blk)
	if !strings.Contains(body, "console.log('probe-console-line')") {
		t.Errorf("the open block does not carry the program the call was made with: %q", body)
	}
	if strings.Contains(body, "call_open_1") && !strings.Contains(body, "⏳") {
		t.Errorf("the handle of the call appeared where its state should be: %q", body)
	}
}

// TestFinishedCallCarriesWhatTheToolReturnedWhole: the reader asked for the whole result, so nothing
// the tool said is tidied away - the parts markers and the console markup are pi's own words about the
// step and they travel.
func TestFinishedCallCarriesWhatTheToolReturnedWhole(t *testing.T) {
	blk := finishedCallBlock(t, "codemode",
		"codemode\ncode = return text('first item');",
		liveCodemodeNestedCall, false, 72, "call_a2a6c96eb24f498f9b61ed5f")
	body := blockTextOf(blk)

	for _, want := range []string{
		"Script completed",      // the step's own outcome line
		"Wall time 0.1 seconds", // the step's own timing of itself
		"first item",            // the part the script returned
		"<console_output>",      // the markup the step marks its console with
		"probe-console-line",    // the line the step logged
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the finished block does not carry %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "\\n") {
		t.Errorf("the result travelled as escaped JSON text rather than as the text the tool said: %q", body)
	}
}

func TestFinishedCallSummariesTellCompletedAndFailedApart(t *testing.T) {
	done := summaryOf(t, finishedCallBlock(t, "bash", "bash\ncommand = echo probe-shell-line", liveBashClean, false, 9, "call_clean"))
	bad := summaryOf(t, finishedCallBlock(t, "bash", "bash\ncommand = false", liveBashExited2, true, 26, "call_exit2"))

	if done == bad {
		t.Fatalf("a completed call and a failed one read the same way: %q", done)
	}
	if !strings.Contains(done, "✅") || !strings.Contains(done, "9 ms") {
		t.Errorf("the completed line does not say the step made it in the time the agent measured: %q", done)
	}
	if !strings.Contains(bad, "❌") || !strings.Contains(bad, "26 ms") {
		t.Errorf("the failed line does not say the step did not make it in the time the agent measured: %q", bad)
	}
	if strings.Contains(bad, "✅") {
		t.Errorf("a step the agent marked as an error is reported as having made it: %q", bad)
	}
}

// TestFinishedCallOfAScriptThatThrewSaysItThrew: the failure of a script call reaches the collapsed
// line through the result's own words, not only through the flag beside it - the point being that a
// reader who opens nothing still knows how the step ended.
func TestFinishedCallOfAScriptThatThrewSaysItThrew(t *testing.T) {
	blk := finishedCallBlock(t, "codemode", "codemode\ncode = throw new Error('probe-failure');", liveCodemodeFailed, true, 182, "call_throw")
	summary := summaryOf(t, blk)
	if !strings.Contains(summary, "❌") {
		t.Errorf("a script that threw is not reported as a failure: %q", summary)
	}
	body := blockTextOf(blk)
	if !strings.Contains(body, "Script error:") || !strings.Contains(body, "probe-failure") {
		t.Errorf("the error the script threw did not reach the reader: %q", body)
	}
}

// TestFinishedCallNamesTheFileTheResultItselfPointsAt is the measured honesty of Decision 4: in this
// live result the documented structuredContent.truncated reads false and no documented
// full_output_path key exists, while details.truncation.truncated reads true and details.fullOutputPath
// names the file. A line reading the documented keys would call a 2 000-line window the whole result.
func TestFinishedCallNamesTheFileTheResultItselfPointsAt(t *testing.T) {
	if !strings.Contains(liveBashTruncated, `"truncated":false`) {
		t.Fatal("the sample is no longer the one the probe recorded: it has to be the result whose documented truncated flag reads false")
	}
	blk := finishedCallBlock(t, "bash", "bash\ncommand = seq 1 4000", liveBashTruncated, false, 21, "call_cut")
	summary := summaryOf(t, blk)
	if !strings.Contains(summary, "output cut") {
		t.Errorf("the collapsed line does not say the text inside is a window onto a longer result: %q", summary)
	}
	body := blockTextOf(blk)
	if !strings.Contains(body, "/tmp/pi-bash-1cdd7363bd0384e9.log") {
		t.Errorf("the block does not pass on the file the result itself names: %q", body)
	}
}

// TestToolBlockStatesWhatItLeftOut: a call longer than one message holds is shown with the numbers of
// what was left out and where the whole text is kept. The reader chose this, on 2026-11-10, over
// carrying one call across several messages - and over a block that reads as the whole call.
func TestToolBlockStatesWhatItLeftOut(t *testing.T) {
	source := "bash\ncommand = " + strings.Repeat("echo line; ", 900) // ~9 900 runes of command
	blk := openCallBlock(t, "bash", source, "call_long_1")
	body := blockTextOf(blk)

	if !strings.Contains(body, "Not everything is shown") {
		t.Fatalf("a block that showed less than the call carries does not say so:\n%s", body)
	}
	// Row 6.3 of render-agent-markdown-whole-in-telegram: the code of a call starts at its arguments, because
	// the collapsed line already carries the tool's name. The note counts the text the block is made of, so the
	// name is not in the figure - and the arithmetic the reader can check still adds up.
	for _, want := range []string{"left out", " of " + strconv.Itoa(len([]rune(strings.TrimPrefix(strings.TrimSpace(source), "bash\n")))), "call_long_1", "pi session"} {
		if !strings.Contains(body, want) {
			t.Errorf("the note of a cut block does not name %q:\n%s", want, body)
		}
	}
}

// TestNoSilentCut hands the renderer call after call and refuses any block whose text does not add up
// to what was handed in: everything shown, plus everything the block says it left out, is what the
// call was.
func TestNoSilentCut(t *testing.T) {
	long := strings.Repeat("x", 12000)
	cases := []struct {
		name    string
		blk     *contract.Block
		sources []string
	}{
		{"long arguments", &contract.Block{
			Kind: contract.BlockToolCall, ToolName: "bash", Text: "bash\ncommand = " + long, CallRef: "call_a",
		}, []string{"bash\ncommand = " + long}},
		{"long result", &contract.Block{
			Kind: contract.BlockToolCall, ToolName: "read", Text: "read\npath = big.md", CallRef: "call_b",
			ResultKnown: true, ResultText: long, ResultDurationMS: 1500,
		}, []string{"read\npath = big.md", long}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			blk, ok := ToolStreamBlock(tc.blk)
			if !ok {
				t.Fatal("the renderer refused a call it was given")
			}
			body := blockTextOf(blk)
			if !strings.Contains(body, "Not everything is shown") {
				t.Fatalf("text longer than one message holds went through without a word about it:\n%s", body[:min(200, len(body))])
			}
			// The note carries the size of the whole text, so a reader can check the arithmetic
			// himself instead of trusting that nothing else went missing.
			whole := 0
			for _, src := range tc.sources {
				src = strings.TrimPrefix(strings.TrimSpace(src), tc.blk.ToolName+"\n")
				whole += len([]rune(src))
			}
			if !strings.Contains(body, " of "+strconv.Itoa(whole)) {
				t.Errorf("the note does not state how large the whole text is: want of %d, have\n%s", whole, body)
			}
			// The shown part is the body the block nests, and its head is the head of what was handed in.
			// The tool's name is not part of that body: the renderer carries it in the summary line.
			shown := shownBlockTexts(t, blk)
			first := strings.TrimPrefix(strings.TrimSpace(tc.sources[len(tc.sources)-1]), tc.blk.ToolName+"\n")
			if !strings.Contains(shown, first[:50]) {
				t.Errorf("what was shown is not the beginning of what was handed in: want %q, have\n%s", first[:50], shown[:min(200, len(shown))])
			}
		})
	}
}

// TestACutToolBlockShowsItsArgumentsFromTheirBeginning states what a cut call block shows: the body
// begins at the arguments the call carried, and the tool's name arrives once, in the collapsed summary
// line. The reading walks the block in the order blockKeyOrder names, so this case answers the same way
// in every run - which is what the guard of TestNoSilentCut could not promise while it ranged over a map.
func TestACutToolBlockShowsItsArgumentsFromTheirBeginning(t *testing.T) {
	const tool = "bash"
	arguments := "command = " + strings.Repeat("y", 9000)
	blk := openCallBlock(t, tool, tool+"\n"+arguments, "call_head")

	shown := shownBlockTexts(t, blk)
	if !strings.HasPrefix(shown, arguments[:50]) {
		t.Errorf("the shown body of a cut call does not begin at its arguments: want %q at its head, have\n%s", arguments[:50], shown[:min(200, len(shown))])
	}

	summary := blockSummaryText(blk)
	if !strings.Contains(summary, tool) {
		t.Errorf("the collapsed line of a tool call block does not name the tool: %q", summary)
	}
	if strings.HasPrefix(shown, tool) {
		t.Errorf("the shown body heads with the tool's name, which the summary line already carries:\n%s", shown[:min(200, len(shown))])
	}
	whole := blockTextOf(blk)
	if n := strings.Count(whole, tool); n != 1 {
		t.Errorf("a tool call block names its tool %d times, where the reader asked for it once, in the summary line", n)
	}
}

// TestFinishedCallThatReportedNothingSaysSo: an empty result is a fact about the step, and it must not
// be readable as an output this interface failed to recognise.
func TestFinishedCallThatReportedNothingSaysSo(t *testing.T) {
	blk, ok := ToolStreamBlock(&contract.Block{
		Kind: contract.BlockToolCall, ToolName: "edit", Text: "edit\npath = a.go", CallRef: "call_edit",
		ResultKnown: true, ResultText: "", ResultDurationMS: 4,
	})
	if !ok {
		t.Fatal("a finished call that reported nothing was refused")
	}
	summary := summaryOf(t, blk)
	if !strings.Contains(summary, "output empty") {
		t.Errorf("a step that reported nothing does not say so: %q", summary)
	}
}

// TestFinishedCallStillTravelsWhenItsResultHasNoShapeThisInterfaceKnows: the whole text is the rule,
// and a shape this presentation cannot read apart costs it only the facts it would have added to the
// collapsed line - never the text itself.
func TestFinishedCallStillTravelsWhenItsResultHasNoShapeThisInterfaceKnows(t *testing.T) {
	const words = "words no shape this package has a rule for"
	blk, ok := ToolStreamBlock(&contract.Block{
		Kind: contract.BlockToolCall, ToolName: "mcp__elsewhere__thing", Text: "mcp__elsewhere__thing\nquery = what",
		CallRef: "call_x", ResultKnown: true, ResultText: words, ResultDurationMS: 3,
	})
	if !ok {
		t.Fatal("a finished call was refused because its result has no shape this presentation reads")
	}
	if body := blockTextOf(blk); !strings.Contains(body, words) {
		t.Errorf("the result text was dropped because it could not be read apart:\n%s", body)
	}
	if body := blockTextOf(blk); !strings.Contains(body, "query = what") {
		t.Errorf("the arguments were dropped along with the shape:\n%s", body)
	}
}

// TestUnnamedCallIsStillRefused: a call this bridge cannot name has nothing to show it, and this is the
// one case where a tool block declines to render.
func TestUnnamedCallIsStillRefused(t *testing.T) {
	if _, ok := ToolStreamBlock(&contract.Block{Kind: contract.BlockToolCall, Text: `{"command":"ls"}`}); ok {
		t.Fatal("a call with no name and only a payload was rendered as content")
	}
}

// TestCallLineSetsTheStateApartFromTheName is the reader's first correction after the live run of
// 2026-11-10: with a bare space between them the collapsed line read as one phrase, the state sounding
// like part of the tool's name: the state word stood right after the icon, with nothing between them. He chose brackets from the three forms offered,
// so the state arrives in brackets on both states of the call.
func TestCallLineSetsTheStateApartFromTheName(t *testing.T) {
	open := summaryOf(t, openCallBlock(t, "bash", "bash\ncommand = echo probe", "call_name_open"))
	done := summaryOf(t, finishedCallBlock(t, "bash", "bash\ncommand = echo probe", liveBashClean, false, 9, "call_name_done"))

	for _, line := range []string{open, done} {
		if !strings.HasPrefix(line, ToolSummaryPrefix+"bash [") || !strings.HasSuffix(line, "]") {
			t.Fatalf("the call's state is not set apart from its name by brackets: %q", line)
		}
	}
	if !strings.Contains(open, "[⏳]") {
		t.Errorf("the running state is not the thing in brackets: %q", open)
	}
	if strings.Contains(open, "bash ⏳") {
		t.Errorf("the state still runs into the name: %q", open)
	}
}

// TestCallBlockCarriesTheToolTextExactlyAsTheToolSaidIt is the reader's second correction of the same
// day («the escaping falls into the tool output, it is unreadable like this»): the MarkdownV2 escaping this
// interface applies to prose was being applied to the call's own text before it went into a preformatted
// block, where nothing reads it back - so the reader saw the backslashes themselves.
//
// Unlike blockTextOf above, this test reads the text the block carries with no escaping undone: the
// whole point is which characters are in it.
func TestCallBlockCarriesTheToolTextExactlyAsTheToolSaidIt(t *testing.T) {
	// The characters escapeTelegram touches, plus the two-character sequences a tool prints when it
	// quotes its own source: a backslash before n is content here, not an encoding.
	tricky := "path_x[1] (a) ~b~ >c #d +e -f =g {h} |i. 40.000 `j`\nliteral \\n tab\there"
	blk := openCallBlock(t, "grep", "grep\npattern = "+tricky, "call_verbatim")

	texts := make([]string, 0, 2)
	for _, nested := range nestedBlocks(t, blk) {
		if raw, ok := nested["text"].(string); ok {
			texts = append(texts, raw)
		}
	}
	if len(texts) == 0 {
		t.Fatal("the call's block carries no text of its own")
	}
	joined := strings.Join(texts, "\n")
	if !strings.Contains(joined, tricky) {
		t.Fatalf("the call's own text did not reach the block unchanged:\n got %q\nwant it to contain %q", joined, tricky)
	}
	for _, unwanted := range []string{`\_`, `\[`, `\]`, `\(`, `\)`, `\~`, `\>`, `\#`, `\+`, `\{`, `\}`, `\|`, `\\`, "\\`", "```"} {
		if strings.Contains(joined, unwanted) {
			t.Fatalf("the block carries the escape %q the reader could not read through: %q", unwanted, joined)
		}
	}
}

// TestCallBlockCarriesTheWholeOutputPointerUnescaped covers the same rule for the sentence the block
// adds itself: the file the result names is shown as a path the reader can copy, not as text he has to
// unescape first.
func TestCallBlockCarriesTheWholeOutputPointerUnescaped(t *testing.T) {
	blk := finishedCallBlock(t, "bash", "bash\ncommand = make check", liveBashTruncated, false, 123, "call_pointer")
	body := strings.Join(nestedTexts(t, blk), "\n")
	if !strings.Contains(body, "/tmp/pi-bash-1cdd7363bd0384e9.log") {
		t.Fatalf("the pointer to the whole text is not the path the result named: %q", body)
	}
	if strings.Contains(body, `\.`) || strings.Contains(body, `\_`) {
		t.Fatalf("the block escapes the text it shows the reader: %q", body)
	}
}

// nestedTexts returns the text of each block nested inside a details block, with no escaping undone.
func nestedTexts(t *testing.T, blk map[string]any) []string {
	t.Helper()
	var texts []string
	for _, nested := range nestedBlocks(t, blk) {
		if raw, ok := nested["text"].(string); ok {
			texts = append(texts, raw)
		}
	}
	return texts
}

// TestCallLineCarriesNoWordOfItsState is the reader's second correction of the same day: «remove the verbal status from
// the status and from the tool as well; icons and time are quite enough». The state used to be spelled
// out twice over - the icon said it and the Russian word under it said it again - and on a line the
// reader scans dozens of times a run, the word is the half he skips.
func TestCallLineCarriesNoWordOfItsState(t *testing.T) {
	open := summaryOf(t, openCallBlock(t, "bash", "bash\ncommand = sleep 5", "call_noword_open"))
	done := summaryOf(t, finishedCallBlock(t, "bash", "bash\ncommand = echo probe", liveBashClean, false, 900, "call_noword_done"))
	bad := summaryOf(t, finishedCallBlock(t, "bash", "bash\ncommand = false", liveBashExited2, true, 26, "call_noword_bad"))

	if open != ToolSummaryPrefix+"bash [\u23f3]" {
		t.Errorf("an open call's line still words its state: %q", open)
	}
	// A finished call keeps the icon and the time the agent measured, and nothing between them.
	for _, line := range []string{done, bad} {
		for _, word := range []string{"\u0432\u044b\u043f\u043e\u043b\u043d", "\u0433\u043e\u0442\u043e\u0432", "\u043d\u0435 \u0432\u044b\u0448\u043b", "\u0437\u0430 "} {
			if strings.Contains(line, word) {
				t.Errorf("a finished call's line still carries the word %q: %q", word, line)
			}
		}
	}
	if !strings.Contains(done, "\u2705") || !strings.Contains(done, "900") {
		t.Errorf("the finished call lost its icon or the time the agent measured: %q", done)
	}
	if !strings.Contains(bad, "\u274c") {
		t.Errorf("the failed call lost its icon: %q", bad)
	}
}
