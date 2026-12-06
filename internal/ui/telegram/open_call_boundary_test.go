package telegram

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// callBlock hands the bridge one arrival of a tool call: open when the block carries no result,
// finished when it does. The block is keyed by the handle the call was reported under, which is the only
// thing that says which line in the reader's message belongs to which call.
func callBlock(ref, name, args, result string, ms int64) *contract.Block {
	b := &contract.Block{
		Kind:     contract.BlockToolCall,
		ToolName: name,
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

// callLinesAtTheTop lists the collapsed line of every tool block at the top level of a payload.
func callLinesAtTheTop(rm map[string]any) []string {
	var out []string
	for _, blk := range richBlocks(rm) {
		if blk != nil && blk["type"] == "details" {
			if line := RichTextPlain(blk["summary"]); strings.HasPrefix(line, ToolSummaryPrefix) {
				out = append(out, line)
			}
		}
	}
	return out
}

// firstCallLineOf returns the collapsed line of the first tool block of a payload, empty when it carries
// none.
func firstCallLineOf(rm map[string]any) string {
	lines := callLinesAtTheTop(rm)
	if len(lines) == 0 {
		return ""
	}
	return lines[0]
}

// TestAnOpenCallWaitsForItsResultInsideOneMessage is row 3.2: a block boundary must not deliver a call
// that has not reported yet and then hand its result to the reader as a second block in another message.
// A call is one thing to read, and the message that carries it carries both what it was asked to do and
// what came back.
func TestAnOpenCallWaitsForItsResultInsideOneMessage(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()
	const chat = int64(301)

	b.StreamStartHandler(ctx, chat)
	b.StreamUpdateHandler(ctx, chat, callBlock("call_read", "read", "read\npath = internal/ui/telegram/cadence.go", "", 0))
	// A call that has reported arrives inside the boundary floor, so it joins the same message the open
	// call is standing in: at the boundary the draft holds one block the reader can finish reading and one
	// line that says a call is still running.
	b.StreamUpdateHandler(ctx, chat, callBlock("call_bash", "bash", "bash\ncommand = go test ./internal/ui/telegram", "ok github.com/brom/pibot", 900))

	// A boundary comes: another block arrives after the floor, so what the draft carried becomes
	// the reader's message and the next draft opens. A heading is the block that makes a plain boundary: an
	// answer text would take the bridge's answer path, which releases the held answer rather than closing a
	// block boundary.
	boundaryIsOld(b, chat)
	b.StreamUpdateHandler(ctx, chat, &contract.Block{Kind: contract.BlockHeading, Text: "the run says something while the read is still going"})

	if sent := len(ft.finalizes); sent == 0 {
		t.Fatal("no message was delivered at the boundary, so the test is not looking at a delivered message")
	}
	delivered := ft.finalizes[len(ft.finalizes)-1].rm
	for _, line := range callLinesAtTheTop(delivered) {
		if strings.Contains(line, "\u23f3") {
			t.Errorf("a call that had not reported was delivered as a finished thing: %q", line)
		}
	}
	if body := textOfRichBlock(delivered); !strings.Contains(body, "ok github.com/brom/pibot") {
		t.Errorf("the message the boundary closed lost the call that had already returned: %q", body)
	}
	// The open call stands in the draft that follows, still one line for that call.
	standing := callLinesAtTheTop(ft.drafts[len(ft.drafts)-1].rm)
	if len(standing) != 1 || !strings.Contains(standing[0], "read") || !strings.Contains(standing[0], "\u23f3") {
		t.Errorf("the draft that follows the boundary does not hold the open call on its own line: %q", standing)
	}

	// The open call still stands in the draft that follows, and the same call reporting later fills that
	// same place rather than opening another block.
	b.StreamUpdateHandler(ctx, chat, callBlock("call_read", "read", "read\npath = internal/ui/telegram/cadence.go", "package telegram", 1200))
	latest := ft.drafts[len(ft.drafts)-1].rm
	calls := callLinesAtTheTop(latest)
	if len(calls) != 1 {
		t.Fatalf("the call read by handle appears %d times where the reader should see it once: %q", len(calls), calls)
	}
	if !strings.Contains(calls[0], "read") || !strings.Contains(textOfRichBlock(latest), "package telegram") {
		t.Errorf("the one block for the call does not hold both its argument and what it returned: %q", calls[0])
	}
}

// TestTwoOpenCallsKeepTheirOwnBlock is row 3.3 of a-call-another-tool-makes-sits-inside-that-call: with two
// calls standing open at once, a boundary must not write either of them twice - one open line in one
// message and one finished block in another. Each call is one block holding what it was asked to do and
// what it returned, and the message that carries it carries both.
func TestTwoOpenCallsKeepTheirOwnBlock(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()
	const chat = int64(302)

	b.StreamStartHandler(ctx, chat)
	// One call has already returned, so the draft has something finished in it and the boundary will send a
	// message: that is the message a pre-fix bridge filled with the two open lines as well.
	b.StreamUpdateHandler(ctx, chat, callBlock("call_first", "ls", "ls\npath = internal/ui/telegram", "cadence.go\nbot.go", 60))
	b.StreamUpdateHandler(ctx, chat, callBlock("call_second", "bash", "bash\ncommand = go test ./internal/ui/telegram", "", 0))
	b.StreamUpdateHandler(ctx, chat, callBlock("call_third", "read", "read\npath = internal/ui/telegram/bot.go", "", 0))

	boundaryIsOld(b, chat)
	b.StreamUpdateHandler(ctx, chat, &contract.Block{Kind: contract.BlockHeading, Text: "a heading that closes what the draft carried"})

	if sent := len(ft.finalizes); sent == 0 {
		t.Fatal("no message was delivered at the boundary, so the test is not looking at a delivered message")
	}
	delivered := ft.finalizes[len(ft.finalizes)-1].rm
	deliveredCalls := callLinesAtTheTop(delivered)
	for _, line := range deliveredCalls {
		if strings.Contains(line, "\u23f3") {
			t.Errorf("the delivered message carries a call that had not reported, which the reader will never see filled in: %q", line)
		}
	}
	if !strings.Contains(textOfRichBlock(delivered), "cadence.go") {
		t.Errorf("the delivered message lost the call that had already returned: %q", textOfRichBlock(delivered))
	}

	// Both open calls report into the draft that follows, each filling the line the reader already watched.
	b.StreamUpdateHandler(ctx, chat, callBlock("call_second", "bash", "bash\ncommand = go test ./internal/ui/telegram", "ok github.com/brom/pibot", 900))
	b.StreamUpdateHandler(ctx, chat, callBlock("call_third", "read", "read\npath = internal/ui/telegram/bot.go", "package telegram", 300))

	live := ft.drafts[len(ft.drafts)-1].rm
	calls := callLinesAtTheTop(live)
	if len(calls) != 2 {
		t.Fatalf("the draft that follows holds %d tool blocks for the two calls that were open, want two filled lines: %q", len(calls), calls)
	}
	for _, line := range calls {
		if strings.Contains(line, "\u23f3") {
			t.Errorf("a call that had reported is still shown running: %q", line)
		}
	}
	body := textOfRichBlock(live)
	if !strings.Contains(body, "go test ./internal/ui/telegram") || !strings.Contains(body, "ok github.com/brom/pibot") {
		t.Errorf("the block of the bash call does not hold both its command and what it returned: %q", body)
	}
	if !strings.Contains(body, "internal/ui/telegram/bot.go") {
		t.Errorf("the block of the read call does not hold the file it was asked to read: %q", body)
	}
}

// TestADraftHoldingOnlyAnOpenCallKeepsItsId is the other half of the boundary rule: while a draft carries
// nothing but a call that has not reported, the bridge keeps waiting on the same message rather than
// restarting it block after block. The draft id the transport is shown is the reader's message, so an
// unchanged id means the reader is still watching one message.
func TestADraftHoldingOnlyAnOpenCallKeepsItsId(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()
	const chat = int64(303)

	b.StreamStartHandler(ctx, chat)
	b.StreamUpdateHandler(ctx, chat, callBlock("call_slow", "bash", "bash\ncommand = go test ./...", "", 0))
	opened := ft.drafts[len(ft.drafts)-1]
	boundaryIsOld(b, chat)
	b.StreamUpdateHandler(ctx, chat, callBlock("call_slow", "bash", "bash\ncommand = go test ./...", "", 0))
	if sent := len(ft.finalizes); sent != 0 {
		t.Fatalf("a draft holding an open call delivered %d message(s) carrying an unfinished block", sent)
	}
	last := ft.drafts[len(ft.drafts)-1]
	if last.DraftID != opened.DraftID {
		t.Errorf("the draft holding only the open call was restarted: draft %d became %d", opened.DraftID, last.DraftID)
	}
	if !strings.Contains(firstCallLineOf(last.rm), "bash") {
		t.Errorf("the draft that follows does not show the open call: %q", firstCallLineOf(last.rm))
	}
}
