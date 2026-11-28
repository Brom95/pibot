package telegram

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/telegram"
)

// batchScriptCall is one arrival of a script the agent ran: open when no result comes with it, finished
// when one does. codemode is the tool pi's own documentation names for "any tool calls it makes are
// nested inside the codemode call itself".
func batchScriptCall(ref, args, result string, ms int64) *contract.Block {
	b := &contract.Block{
		Kind:     contract.BlockToolCall,
		ToolName: "codemode",
		Text:     args,
		CallRef:  ref,
	}
	if result != "" {
		b.ResultKnown = true
		b.ResultText = result
		b.ResultDurationMS = ms
	}
	return b
}

// batchNestedCall is one arrival of a call a script made: the same fields as any other call, plus the
// handle of the call that made it, which the pi adapter puts there out of the event's own field.
func batchNestedCall(ref, caller, name, args, result string, ms int64) *contract.Block {
	b := batchScriptCall(ref, args, result, ms)
	b.ToolName = name
	b.ParentCallRef = caller
	return b
}

// nestedLinesInside reads the collapsed line of every tool block held inside a block of the payload,
// one level down, and reports the top-level lines separately so a test can tell a nested entry from a
// sibling.
func nestedLinesInside(blk map[string]any) []string {
	inner, _ := blk["blocks"].([]map[string]any)
	var out []string
	for _, child := range inner {
		if child != nil && child["type"] == "details" {
			out = append(out, RichTextPlain(child["summary"]))
		}
	}
	return out
}

// TestTheBufferMessageOfAScriptRunKeepsItsCallsInsideTheScript is row 4.1: the 30-second buffer message
// shows the same tree the live draft shows, because the entry it carries is the same block. A history rule
// that rewrites a block on its way out must not flatten the tree: the calls the script made stay inside the
// script's entry.
func TestTheBufferMessageOfAScriptRunKeepsItsCallsInsideTheScript(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	// The cadence this row pins is the 30-second window: a chat that chose nothing gets each block as a
	// message of its own, and in that cadence nothing accumulates into a window to be flushed.
	inWindowsCadence(b)
	ctx := context.Background()
	const chat = int64(401)

	b.StreamStartHandler(ctx, chat)
	b.StreamUpdateHandler(ctx, chat, batchScriptCall("call_script", "codemode\ncode = await tools.read({ path: cadence.go })", "", 0))
	b.StreamUpdateHandler(ctx, chat, batchNestedCall("call_script/1", "call_script", "read",
		"read\npath = internal/ui/telegram/cadence.go", "package telegram", 40))
	b.StreamUpdateHandler(ctx, chat, batchNestedCall("call_script/2", "call_script", "bash",
		"bash\ncommand = go test ./internal/ui/telegram", "ok github.com/brom/pibot", 900))
	b.StreamUpdateHandler(ctx, chat, batchScriptCall("call_script", "codemode\ncode = await tools.read({ path: cadence.go })",
		"Script completed\nWall time 2.1 seconds", 1500))

	// The buffer is what a run that works quietly sends after its window; the draft is not consulted here,
	// so this is the batch on its own.
	b.sendBufferIfActive(ctx, chat)
	if len(ft.finalizes) == 0 {
		t.Fatalf("the window sent nothing, so the test has no batch message to read: the cadence is not the one the row names")
	}
	sent := ft.finalizes[len(ft.finalizes)-1].rm
	top := richBlocks(sent)
	calls := 0
	var inside []string
	for _, blk := range top {
		if blk == nil || blk["type"] != "details" {
			continue
		}
		line := RichTextPlain(blk["summary"])
		if !strings.HasPrefix(line, ToolSummaryPrefix) {
			continue
		}
		calls++
		inside = append(inside, nestedLinesInside(blk)...)
	}
	if calls != 1 {
		t.Fatalf("the batch message shows %d tool entries where the draft showed one: %v", calls, top)
	}
	if len(inside) != 2 {
		t.Fatalf("the batch message holds %d of the two calls the script made inside the script entry: %q", len(inside), inside)
	}
	if !strings.Contains(inside[0], "read") || !strings.Contains(inside[1], "bash") {
		t.Errorf("the calls inside the script entry are not the two the script made: %q", inside)
	}
}

// TestTheBatchedCadenceFoldsTheCallsInsideACall is the same reader's word on the other cadence: the
// interim batch the window holds shows the same tree the live draft shows, and it folds the calls made from
// inside a call the same way. The batch is rendered on its own here, because it is the interim content the
// cadence holds before anything is delivered.
func TestTheBatchedCadenceFoldsTheCallsInsideACall(t *testing.T) {
	run := &BatchRun{}
	now := time.Now()
	run.Add(batchScriptCall("call_script", "codemode\ncode = await tools.read({ path: cadence.go })", "", 0), now)
	run.Add(batchNestedCall("call_script/1", "call_script", "read",
		"read\npath = internal/ui/telegram/cadence.go", "package telegram", 40), now)
	run.Add(batchNestedCall("call_script/2", "call_script", "bash",
		"bash\ncommand = go test ./internal/ui/telegram", "ok github.com/brom/pibot", 900), now)

	top := run.Render(4)
	var script map[string]any
	for _, blk := range top {
		if blk != nil && blk["type"] == "details" && strings.Contains(RichTextPlain(blk["summary"]), "codemode") {
			script = blk
		}
	}
	if script == nil {
		t.Fatalf("the batch holds no entry for the script call: %v", top)
	}
	if !draftBlockOpen(script) {
		t.Errorf("the batch folds the script's own entry, where the reader asked only for the calls inside it: %q", RichTextPlain(script["summary"]))
	}
	inner, _ := script["blocks"].([]map[string]any)
	lines := nestedLinesInside(script)
	if len(lines) != 2 {
		t.Fatalf("the batch entry holds %d of the two calls the script made: %q", len(lines), lines)
	}
	for _, child := range inner {
		if child == nil || !strings.HasPrefix(RichTextPlain(child["summary"]), ToolSummaryPrefix) {
			continue
		}
		if draftBlockOpen(child) {
			t.Errorf("a call the script made stands open in the interim batch, where the reader asked for it folded: %q", RichTextPlain(child["summary"]))
		}
	}
}

// quietDraft stands the live draft's clock back past the window the safety-net batch defers to, which is
// the state a batch message exists for: the reader went quiet and the stream stopped delivering.
func quietDraft(b *Bot, chatID int64) {
	b.draftMu.Lock()
	if ds := b.drafts[chatID]; ds != nil {
		ds.LastUpdated = time.Now().Add(-(time.Duration(batchFlushInterval) + 5) * time.Second)
	}
	b.draftMu.Unlock()
}

// TestTheSafetyNetBatchShowsACallMadeFromACallInsideTheScript is row 4.1 of
// a-call-another-tool-makes-sits-inside-that-call: the 30-second batch of an interim run shows the same
// tree the live draft showed. A batch that laid the calls a script made beside the script's own entry
// would tell the reader that the agent ran four tools when it ran one.
func TestTheSafetyNetBatchShowsACallMadeFromACallInsideTheScript(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	// The batch runs in the cadence that accumulates: a chat that chose nothing gets each block as a
	// message of its own, and in that cadence the accumulators are switched off on purpose.
	inWindowsCadence(b)
	ctx := context.Background()
	const chat = int64(402)

	b.StreamStartHandler(ctx, chat)
	b.StreamUpdateHandler(ctx, chat, batchScriptCall("call_script", "codemode\ncode = await tools.read({ path: cadence.go })", "", 0))
	b.StreamUpdateHandler(ctx, chat, batchNestedCall("call_script/1", "call_script", "read",
		"read\npath = internal/ui/telegram/cadence.go", "package telegram", 40))
	b.StreamUpdateHandler(ctx, chat, batchNestedCall("call_script/2", "call_script", "bash",
		"bash\ncommand = go test ./internal/ui/telegram", "ok github.com/brom/pibot", 900))
	b.StreamUpdateHandler(ctx, chat, batchScriptCall("call_script", "codemode\ncode = await tools.read({ path: cadence.go })",
		"Script completed\nWall time 2.1 seconds", 1500))

	quietDraft(b, chat)
	b.flushBatch(ctx, chat)

	if len(ft.finalizes) == 0 {
		t.Fatal("the batch sent no message, so the test is not reading a batch the reader would see")
	}
	sent := ft.finalizes[len(ft.finalizes)-1].rm
	var top []string
	var inside []string
	for _, blk := range richBlocks(sent) {
		if blk == nil || blk["type"] != "details" {
			continue
		}
		line := RichTextPlain(blk["summary"])
		if !strings.HasPrefix(line, ToolSummaryPrefix) {
			continue
		}
		top = append(top, line)
		inside = append(inside, nestedLinesInside(blk)...)
	}
	if len(top) != 1 || !strings.Contains(top[0], "codemode") {
		t.Fatalf("the batch lays %d tool entries at the top of its message where the draft showed one for the script: %q", len(top), top)
	}
	if len(inside) != 2 {
		t.Fatalf("the batch holds %d of the two calls the script made inside the script entry: %q", len(inside), inside)
	}
	if !strings.Contains(inside[0], "read") || !strings.Contains(inside[1], "bash") {
		t.Errorf("the entries inside the script are not the calls the script made: %q", inside)
	}
	if body := textOfRichBlock(sent); !strings.Contains(body, "ok github.com/brom/pibot") {
		t.Errorf("the batch lost what a call the script made returned: %q", body)
	}
}

// TestAScriptEntryThatOutgrowsOneMessageIsDividedWithItsCallsInside is row 4.2 of the same change: a script
// entry holding many calls inside it is one payload that Telegram's budgets cut, and the divider has to
// count the nested calls as blocks of their own and divide the entry instead of letting the send meet a
// refusal. This row is a measurement: it reads the divider's own numbers, and those numbers are what a
// later change to the budgets has to answer to.
func TestAScriptEntryThatOutgrowsOneMessageIsDividedWithItsCallsInside(t *testing.T) {
	const parents, nestedEach = 5, 400
	d := &Draft{DraftID: "1"}
	payload := make([]map[string]any, 0, parents)
	for p := 0; p < parents; p++ {
		parentRef := "script_" + string(rune('a'+p))
		parentBlock := batchScriptCall(parentRef, "codemode\ncode = await batch("+parentRef+")", "", 0)
		rendered, ok := ToolStreamBlock(parentBlock)
		if !ok {
			t.Fatalf("the bridge refused to render the script entry %s", parentRef)
		}
		if place := d.PlaceCall(parentBlock, rendered); place != callOpensBlock {
			t.Fatalf("the script entry %s opened no block of the message (place %d)", parentRef, place)
		}
		for n := 0; n < nestedEach; n++ {
			child := batchNestedCall(parentRef+"/"+string(rune('a'+n)), parentRef, "read",
				"read\npath = file_"+parentRef+"_"+string(rune('a'+n))+".go", "package x", 5)
			childRendered, ok := ToolStreamBlock(child)
			if !ok {
				t.Fatalf("the bridge refused to render a call the script made under %s", parentRef)
			}
			if place := d.PlaceCall(child, childRendered); place != callSitsInsideCaller {
				t.Fatalf("a call the script made did not sit inside its caller (place %d)", place)
			}
		}
		payload = append(payload, rendered)
	}

	whole := countRichPayloadBlocks(payload)
	// Every call the script made is a details block carrying a pre of its own, so five script entries of
	// four hundred calls each count well past what one rich message may carry. The sentence names what is
	// counted, so the number read out of this test says what it counts.
	if whole < parents*nestedEach*2 {
		t.Fatalf("the divider counted %d blocks for %d script entries holding %d nested calls each: the blocks inside a script entry did not join the count", whole, parents, nestedEach)
	}
	parts := richPayloadParts(payload)
	if len(parts) < 2 {
		t.Fatalf("a payload counting %d blocks (one message takes %d) went out as %d part(s)", whole, telegram.RichMessageMaxBlocks, len(parts))
	}
	counted := 0
	for i, part := range parts {
		n := countRichPayloadBlocks(part)
		if n > telegram.RichMessageMaxBlocks {
			t.Errorf("part %d of %d carries %d blocks, over the budget of %d", i+1, len(parts), n, telegram.RichMessageMaxBlocks)
		}
		counted += n
	}
	if counted != whole+(len(parts)-parents) {
		// Division repeats the divided block itself in every part it cuts it into - a script entry split over
		// three parts is three script entries to Telegram - so the parts carry one extra block per extra part.
		// Anything beyond that is a call that went missing between the payload and the parts.
		t.Errorf("the parts carry %d blocks for a payload of %d built from %d script entries in %d parts: want %d (one repeated script entry per extra part), so %d blocks of what the script made are unaccounted for",
			counted, whole, parents, len(parts), whole+(len(parts)-parents), counted-whole-(len(parts)-parents))
	}
}
