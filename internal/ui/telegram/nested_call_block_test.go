package telegram

// A call that another call made is read inside the block of the call that made it.
//
// The reader's complaint of 2026-11-18 is that the calls a script reaches for arrive as messages of their
// own, beside the script rather than inside it: one script run that read three files and ran two commands
// pushed five tool blocks around the script's own block. The agent names the caller on the same event as
// the call (row 1.1 of openspec change a-call-another-tool-makes-sits-inside-that-call carries it to this
// package as Block.ParentCallRef), and this file is where the placement decision is pinned.
//
// The blocks fed to the bridge are the shapes the agent adapter answers for one codemode run: the script
// call open, then a call made from it open and finished. The handles are pi's own: the nested call carries
// "<caller>/<n>" and its envelope names the caller (dist/core/nested-tool-calls.js of the installed pi
// 1.5.2 bundle, lines 104-117 and 155-164).

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"strings"
	"testing"
)

// scriptCall is the block of a script call the agent asked for, open.
func scriptCall(callRef, program string) *contract.Block {
	return &contract.Block{Kind: contract.BlockToolCall, ToolName: "codemode", Text: program, CallRef: callRef}
}

// callMadeByScript is the block of a call the script made: open when resultText is empty, finished when it
// is not. The caller rides on it exactly as the agent adapter hands it over.
func callMadeByScript(callRef, caller, tool, argsText, resultText string) *contract.Block {
	b := &contract.Block{
		Kind: contract.BlockToolCall, ToolName: tool, Text: argsText,
		CallRef: callRef, ParentCallRef: caller,
	}
	if resultText != "" {
		b.ResultKnown = true
		b.ResultText = resultText
		b.ResultDurationMS = 7
	}
	return b
}

// toolBlocksAtTop counts the tool blocks sitting at the top of a payload, and returns their collapsed
// lines, so a failure can say what the reader would read rather than dump a map.
func toolBlocksAtTop(blocks []map[string]any) []string {
	var lines []string
	for _, blk := range blocks {
		if blk == nil || blk["type"] != "details" {
			continue
		}
		if strings.HasPrefix(RichTextPlain(blk["summary"]), ToolSummaryPrefix) {
			lines = append(lines, RichTextPlain(blk["summary"]))
		}
	}
	return lines
}

// nestedToolBlock returns the tool block nested inside a details block whose collapsed line names the
// tool, or nil. It reads one level deep, which is where a call made by a call sits.
func nestedToolBlock(parent map[string]any, tool string) map[string]any {
	inner, _ := parent["blocks"].([]map[string]any)
	for _, blk := range inner {
		if blk == nil || blk["type"] != "details" {
			continue
		}
		sum := RichTextPlain(blk["summary"])
		if strings.HasPrefix(sum, ToolSummaryPrefix) && strings.Contains(sum, tool) {
			return blk
		}
	}
	return nil
}

// firstToolSummary returns the collapsed line of the first tool block of a payload, empty when the payload
// carries none.
func firstToolSummary(rm map[string]any) any {
	for _, blk := range richBlocks(rm) {
		if blk != nil && blk["type"] == "details" && strings.HasPrefix(RichTextPlain(blk["summary"]), ToolSummaryPrefix) {
			return blk["summary"]
		}
	}
	return nil
}

// lastDraftPayload returns the blocks of the newest draft push.
func lastDraftPayload(t *testing.T, ft *fakeTransport) []map[string]any {
	t.Helper()
	if len(ft.drafts) == 0 {
		t.Fatal("the run pushed no draft at all")
	}
	return richBlocks(ft.drafts[len(ft.drafts)-1].rm)
}

// TestANestedCallSitsInsideTheCallThatMadeIt is the reader's request in its plainest form: the call a
// script made is shown inside the script block, with its arguments, and not next to it.
func TestANestedCallSitsInsideTheCallThatMadeIt(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, scriptCall("call_script", "codemode\ncode = await tools.read({ path: \"cadence.go\" })"))
	b.StreamUpdateHandler(ctx, 100, callMadeByScript("call_script/1", "call_script", "read",
		"read\npath = internal/ui/telegram/cadence.go", ""))

	top := lastDraftPayload(t, ft)
	lines := toolBlocksAtTop(top)
	if len(lines) != 1 {
		t.Fatalf("the message shows %d tool blocks at its top, want one block for the script that made the call: %q", len(lines), lines)
	}
	if !strings.Contains(lines[0], "codemode") {
		t.Fatalf("the one top-level tool block is not the script call: %q", lines[0])
	}
	var scriptBlock map[string]any
	for _, blk := range top {
		if blk != nil && blk["type"] == "details" && strings.Contains(RichTextPlain(blk["summary"]), "codemode") {
			scriptBlock = blk
			break
		}
	}
	if scriptBlock == nil {
		t.Fatalf("no block of the script call in the payload: %v", top)
	}
	nested := nestedToolBlock(scriptBlock, "read")
	if nested == nil {
		t.Fatalf("the script block carries no block of the read call it made: %v", textOfRichBlock(scriptBlock))
	}
	body := textOfRichBlock(nested)
	if !strings.Contains(body, "internal/ui/telegram/cadence.go") {
		t.Errorf("the nested call does not carry the path it was made with: %q", body)
	}
	if !strings.Contains(RichTextPlain(nested["summary"]), "[") {
		t.Errorf("the nested call does not say how the call stands, the way every other call block does: %q", RichTextPlain(nested["summary"]))
	}
}

// TestTheScriptThatReportedKeepsTheCallsItMade is the other half of the same ask: the script block is
// rewritten when the script reports what it returned, and the calls it made are still inside it when the
// rewriting is done, in the order the run made them.
func TestTheScriptThatReportedKeepsTheCallsItMade(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	const program = "codemode\ncode = await tools.read({ path: \"cadence.go\" })"
	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, scriptCall("call_script", program))
	b.StreamUpdateHandler(ctx, 100, callMadeByScript("call_script/1", "call_script", "read",
		"read\npath = internal/ui/telegram/cadence.go", "package telegram"))
	b.StreamUpdateHandler(ctx, 100, callMadeByScript("call_script/2", "call_script", "bash",
		"bash\ncommand = go test ./internal/ui/telegram", "ok github.com/brom/pibot"))

	finished := scriptCall("call_script", program)
	finished.ResultKnown = true
	finished.ResultText = "Script completed\nWall time 4.1 seconds\nOutput:\npackage telegram"
	finished.ResultDurationMS = 900
	b.StreamUpdateHandler(ctx, 100, finished)

	top := lastDraftPayload(t, ft)
	lines := toolBlocksAtTop(top)
	if len(lines) != 1 {
		t.Fatalf("the message shows %d tool blocks at its top, want only the script block: %q", len(lines), lines)
	}
	var scriptBlock map[string]any
	for _, blk := range top {
		if blk != nil && blk["type"] == "details" && strings.Contains(RichTextPlain(blk["summary"]), "codemode") {
			scriptBlock = blk
			break
		}
	}
	if scriptBlock == nil {
		t.Fatalf("no block of the script call in the payload: %v", top)
	}
	var inside []string
	inner, _ := scriptBlock["blocks"].([]map[string]any)
	for _, blk := range inner {
		if blk == nil || blk["type"] != "details" {
			continue
		}
		if sum := RichTextPlain(blk["summary"]); strings.HasPrefix(sum, ToolSummaryPrefix) {
			inside = append(inside, sum)
		}
	}
	if len(inside) != 2 {
		t.Fatalf("the finished script block keeps %d of the calls it made, want both: %q", len(inside), inside)
	}
	if !strings.Contains(inside[0], "read") || !strings.Contains(inside[1], "bash") {
		t.Errorf("the calls inside the finished script block are not in the order the run made them: %q", inside)
	}
	for _, blk := range inner {
		if blk == nil || blk["type"] != "details" {
			continue
		}
		if body := textOfRichBlock(blk); !strings.Contains(body, "package telegram") && !strings.Contains(body, "ok github.com") {
			t.Errorf("a nested block of the finished script lost what its own call returned: %q", body)
		}
	}
	if whole := textOfRichBlock(scriptBlock); !strings.Contains(whole, "Wall time 4.1 seconds") {
		t.Errorf("the finished script block does not carry what the script returned: %q", whole)
	}
}

// TestACallWhoseCallerTheDraftDoesNotShowStandsOnItsOwn is the limit of the placement: the bridge may have
// never seen the calling call (a run resumed or replayed, or a block this interface declined to render),
// and then the call made from it is shown as a block of its own. A reader who is told about a call is never
// shown less of it because the parent was missing; only the place changes.
func TestACallWhoseCallerTheDraftDoesNotShowStandsOnItsOwn(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, callMadeByScript("call_orphan/1", "call_unseen", "bash",
		"bash\ncommand = go test ./internal/ui/telegram", ""))

	top := lastDraftPayload(t, ft)
	lines := toolBlocksAtTop(top)
	if len(lines) != 1 || !strings.Contains(lines[0], "bash") {
		t.Fatalf("the call whose caller was never seen is not shown as a block of its own: %q", lines)
	}

	b.StreamUpdateHandler(ctx, 100, callMadeByScript("call_orphan/1", "call_unseen", "bash",
		"bash\ncommand = go test ./internal/ui/telegram", "ok github.com/brom/pibot"))

	top = lastDraftPayload(t, ft)
	lines = toolBlocksAtTop(top)
	if len(lines) != 1 {
		t.Fatalf("the orphan call appears %d times, want its one block filled in place: %q", len(lines), lines)
	}
	var mine map[string]any
	for _, blk := range top {
		if blk != nil && strings.Contains(RichTextPlain(blk["summary"]), "bash") {
			mine = blk
		}
	}
	if mine == nil {
		t.Fatalf("no block of the call in the payload: %v", top)
	}
	if body := textOfRichBlock(mine); !strings.Contains(body, "go test ./internal/ui/telegram") || !strings.Contains(body, "ok github.com/brom/pibot") {
		t.Errorf("the orphan call lost its arguments or what it returned: %q", body)
	}
	if !draftBlockOpen(mine) {
		t.Errorf("the call the reader sees at the top of the draft is drawn folded, where no call of this run is shown carrying it: %q", RichTextPlain(mine["summary"]))
	}
}

// draftBlockOpen reports whether a details block is drawn open in the payload the reader is watching.
func draftBlockOpen(blk map[string]any) bool {
	if blk == nil {
		return false
	}
	open, _ := blk["is_open"].(bool)
	return open
}

// scriptBlockOf returns the tool block of the script call at the top of a payload, or nil.
func scriptBlockOf(t *testing.T, blocks []map[string]any) map[string]any {
	t.Helper()
	for _, blk := range blocks {
		if blk != nil && blk["type"] == "details" && strings.Contains(RichTextPlain(blk["summary"]), "codemode") {
			return blk
		}
	}
	t.Fatalf("the payload carries no block of the script call: %v", blocks)
	return nil
}

// TestACallMadeInsideACallOpensNoMessage is the reader's sentence in full: the calls a script makes are
// inserted into the script block "а не приходить отдельными сообщениями". A block that goes inside another
// block is not a message, so it opens no boundary even when the boundary floor has passed since the draft's
// message opened - which is the ordinary case for a script that runs longer than a second.
func TestACallMadeInsideACallOpensNoMessage(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, scriptCall("call_script", "codemode\ncode = await tools.read({ path: \"cadence.go\" })"))
	opened := ft.drafts[len(ft.drafts)-1]
	if !strings.Contains(RichTextPlain(firstToolSummary(opened.rm)), "codemode") {
		t.Fatalf("the script call did not open the live draft: %q", RichTextPlain(firstToolSummary(opened.rm)))
	}
	sentBefore := len(ft.finalizes)
	boundaryIsOld(b, 100)

	b.StreamUpdateHandler(ctx, 100, callMadeByScript("call_script/1", "call_script", "read",
		"read\npath = internal/ui/telegram/cadence.go", ""))

	if sent := len(ft.finalizes) - sentBefore; sent != 0 {
		t.Fatalf("a call made inside a call the draft shows closed a message: the chat was sent %d message(s) of its own", sent)
	}
	last := ft.drafts[len(ft.drafts)-1]
	if last.DraftID != opened.DraftID {
		t.Errorf("the live draft was restarted for a call that belongs inside it: draft %d became %d", opened.DraftID, last.DraftID)
	}
	lines := toolBlocksAtTop(richBlocks(last.rm))
	if len(lines) != 1 || !strings.Contains(lines[0], "codemode") {
		t.Fatalf("the message the reader is watching no longer shows one block for the script: %q", lines)
	}
}

// TestNestedCallBlocksAreFoldedInTheLiveDraft is the reader's word of 2026-11-28: while a codemode block
// runs, the blocks of the calls it made are collapsed in the view he is watching. Each nested call keeps its
// own summary line and its own tap to open; the script's own block stays open, because what the script
// prints is the point of the block.
func TestNestedCallBlocksAreFoldedInTheLiveDraft(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, scriptCall("call_script", "codemode\ncode = await tools.read({ path: \"cadence.go\" })"))
	b.StreamUpdateHandler(ctx, 100, callMadeByScript("call_script/1", "call_script", "read",
		"read\npath = internal/ui/telegram/cadence.go", ""))

	scriptBlock := scriptBlockOf(t, lastDraftPayload(t, ft))
	if !draftBlockOpen(scriptBlock) {
		t.Errorf("the block of the call that made the calls is drawn folded: %q", RichTextPlain(scriptBlock["summary"]))
	}
	nested := nestedToolBlock(scriptBlock, "read")
	if nested == nil {
		t.Fatalf("the script block carries no block of the read call it made: %v", textOfRichBlock(scriptBlock))
	}
	if draftBlockOpen(nested) {
		t.Errorf("a call the script made is drawn open in the live draft, where the reader asked for it folded: %q", RichTextPlain(nested["summary"]))
	}
	if body := textOfRichBlock(nested); !strings.Contains(body, "internal/ui/telegram/cadence.go") {
		t.Errorf("the folded call no longer carries what it was made with: %q", body)
	}
}

// TestANestedCallThatReportsStaysFoldedInTheLiveDraft guards the rewrite: a nested call's own result is
// rendered over the block the draft already holds, and the fold has to survive that rewriting rather than
// arrive open again the moment the call finishes.
func TestANestedCallThatReportsStaysFoldedInTheLiveDraft(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, scriptCall("call_script", "codemode\ncode = await tools.read({ path: \"cadence.go\" })"))
	b.StreamUpdateHandler(ctx, 100, callMadeByScript("call_script/1", "call_script", "read",
		"read\npath = internal/ui/telegram/cadence.go", ""))
	b.StreamUpdateHandler(ctx, 100, callMadeByScript("call_script/1", "call_script", "read",
		"read\npath = internal/ui/telegram/cadence.go", "package telegram"))

	scriptBlock := scriptBlockOf(t, lastDraftPayload(t, ft))
	nested := nestedToolBlock(scriptBlock, "read")
	if nested == nil {
		t.Fatalf("the script block carries no block of the read call it made after that call reported: %v", textOfRichBlock(scriptBlock))
	}
	if draftBlockOpen(nested) {
		t.Errorf("the call that reported arrived open again in the live draft: %q", RichTextPlain(nested["summary"]))
	}
	if body := textOfRichBlock(nested); !strings.Contains(body, "package telegram") {
		t.Errorf("the folded call lost what it returned: %q", body)
	}
}
