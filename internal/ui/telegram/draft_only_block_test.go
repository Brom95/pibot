package telegram

// The working marker never becomes a message.
//
// The journal of 2026-11-10 named the kinds of a refused payload - `paragraph, divider, thinking,
// details, footer` refused while the run's own content was `paragraph, thinking, details` - and the
// change that named them made the next question answerable: which of those kinds the final-message
// method will not take. The live documentation answers it in one sentence about one type: the
// "thinking" block "may be used only in sendRichMessageDraft, therefore it can't be received in
// messages" (InputRichBlockThinking, read from core.telegram.org/bots/api on 2026-11-10). The other
// kinds in that refused payload are message blocks, and the decoration the bridge lays over every
// message is taken by the draft method and the final-message method alike - the live deliveries of
// 15:51:56 carry `paragraph, divider, footer` without a refusal.
//
// What carries the "thinking" type into a message is the bridge's own working marker: the placeholder
// draft is opened with it, and when that draft becomes the run's first message the marker travels with
// it. So the marker is taken out of every payload a message is made of, at the one door that offers a
// rich message, and the draft keeps it - the restriction says a draft may carry the block.
//
// The tests below stand the transport in the posture the live one was in: it refuses any payload that
// carries the draft-only type, and takes the same payload without it. Under that posture, a run whose
// first message still carried the marker cannot get through, so these tests fail while the marker
// travels - which is the measurement row 2.1 and 2.2 ask for.
//
// openspec/changes/a-draft-only-block-never-enters-a-message, rows 2.1 and 2.2.

import (
	"strings"
	"testing"
)

// richTextOfSends joins the prose every rich send carried, so an assertion about what the reader
// reads back does not depend on which of the run's messages held which part of it.
func richTextOfSends(sends []refusalSend) string {
	parts := make([]string, 0, len(sends))
	for _, send := range sends {
		parts = append(parts, send.text)
	}
	return strings.Join(parts, "\n")
}

// journalAttribute reads the value of one `key=value` pair of a journal line, up to the next space:
// the lists this bridge logs are comma-separated and carry no space of their own.
func journalAttribute(t *testing.T, line, key string) string {
	t.Helper()
	at := strings.Index(line, key+"=")
	if at < 0 {
		t.Fatalf("the record carries no %s=: %q", key, line)
	}
	value := line[at+len(key)+1:]
	if space := strings.Index(value, " "); space >= 0 {
		value = value[:space]
	}
	return value
}

// TestNoDeliveredMessageCarriesTheDraftOnlyBlock is the live refusal, stood in front of the bridge:
// the transport will not take a message carrying the block type it gives to a draft alone. It is the
// first message of a run that used to carry it, because that message is the placeholder draft the
// working marker opened.
func TestNoDeliveredMessageCarriesTheDraftOnlyBlock(t *testing.T) {
	b, ft, ctx := newDecoratedRefusalBot(t, 82, false)
	ft.richRefuseBlockKinds = []string{"thinking"}
	logged := captureJournal(t)

	b.StreamStartHandler(ctx, 82)
	b.StreamUpdateHandler(ctx, 82, streamBlockForTag("thinking", "the prose the reader was nearly denied"))
	boundaryIsOld(b, 82)
	b.StreamUpdateHandler(ctx, 82, streamBlockForTag("thinking", "the block that closed it"))
	b.StreamFinaliseHandler(ctx, 82, "the answer of the run", "stop")

	sends := refusalSends(ft)
	if len(sends) < 2 {
		t.Fatalf("the bridge made %d rich send(s), want the run's first message and its answer at least: %+v", len(sends), sends)
	}
	for i, send := range sends {
		if carriesKind(send.kinds, "thinking") {
			t.Fatalf("send %d carried the block type only a draft may carry (%v), so the transport would refuse it as it refused the run of 15:16:11: %v",
				i, send.kinds, send.kinds)
		}
	}
	if got := strings.Count(logged.String(), "rich delivery refused"); got != 0 {
		t.Fatalf("the transport refused %d delivery/deliveries although no message should carry what it refuses: %s",
			got, logged.String())
	}
	// The content the reader was nearly denied is in what arrived, and the run still notified once.
	if !strings.Contains(richTextOfSends(sends), "the prose the reader was nearly denied") {
		t.Fatalf("the run's prose did not reach the reader: %+v", sends)
	}
	if !strings.Contains(richTextOfSends(sends), "the answer of the run") {
		t.Fatalf("the run's answer did not reach the reader: %+v", sends)
	}
	if got := notifyingSends(ft); got != 1 {
		t.Fatalf("the run notified %d time(s), want its answer alone", got)
	}

	// The draft is the one place the block type belongs, and it keeps it: a reader watching the run
	// live still sees the working marker, so this fix does not take the marker away from him, only
	// from the history copy.
	pushed := draftPushKinds(ft)
	withMarker := 0
	for _, kinds := range pushed {
		if carriesKind(kinds, "thinking") {
			withMarker++
		}
	}
	if withMarker == 0 {
		t.Fatalf("no draft push carried the working marker, so this test does not measure the shape it claims: %v", pushed)
	}
}

// TestTheJournalNamesTheBlockTakenOut is the record the next refusal is read from: the bridge says
// which payloads it changed and by how much, so a kind that stops arriving in a message is a read
// fact rather than a guess about what the code did on the way.
func TestTheJournalNamesTheBlockTakenOut(t *testing.T) {
	b, ft, ctx := newDecoratedRefusalBot(t, 83, false)
	ft.richRefuseBlockKinds = []string{"thinking"}
	logged := captureJournal(t)

	b.StreamStartHandler(ctx, 83)
	b.StreamUpdateHandler(ctx, 83, streamBlockForTag("thinking", "the prose the reader was nearly denied"))
	boundaryIsOld(b, 83)
	b.StreamFinaliseHandler(ctx, 83, "the answer of the run", "stop")

	line := lineWith(t, logged, "draft-only block taken out of a delivered message chat 83")
	if !strings.Contains(line, "dropped=1") {
		t.Fatalf("the record does not say the working marker was dropped: %q", line)
	}
	if !strings.Contains(line, "rewritten=0") {
		t.Fatalf("the record does not say nothing was rewritten: %q", line)
	}
	kinds := journalAttribute(t, line, "kinds")
	if strings.Contains(kinds, "thinking") {
		t.Fatalf("the record's kinds still name the block the message no longer carries: %q", line)
	}
	if kinds == "" {
		t.Fatalf("the record names no block kinds at all: %q", line)
	}
}

// TestThinkingContentIsOfferedAsDetails is the second half of the rule at the door itself: a block of
// that type which is not the bridge's marker keeps its text, in the shape this interface already gives
// thinking. Taken alone, so the answer cannot be attributed to the placeholder path.
func TestThinkingContentIsOfferedAsDetails(t *testing.T) {
	b, ft, ctx := newDecoratedRefusalBot(t, 84, false)
	ft.richRefuseBlockKinds = []string{"thinking"}
	logged := captureJournal(t)

	blocks := []map[string]any{
		{"type": "paragraph", "text": "the run's working line"},
		{"type": "thinking", "text": "the prose the agent thought, said at some length"},
		{"type": "divider"},
		{"type": "footer", "text": "the session the reader named"},
	}
	if _, err := b.sendRichContent(ctx, 84, blocks, true, false, 0); err != nil {
		t.Fatalf("the offer the bridge made was refused: %v", err)
	}

	sends := refusalSends(ft)
	if len(sends) != 1 {
		t.Fatalf("the bridge made %d rich send(s), want one offer taken at once, with no refusal and no second knock: %+v", len(sends), sends)
	}
	if carriesKind(sends[0].kinds, "thinking") {
		t.Fatalf("the payload that reached the transport still carries the draft-only type: %v", sends[0].kinds)
	}
	if !carriesKind(sends[0].kinds, "details") {
		t.Fatalf("the thinking content did not travel as a details block, which is the shape a message may carry: %v", sends[0].kinds)
	}
	if !strings.Contains(sends[0].text, "the prose the agent thought") {
		t.Fatalf("the rewritten block lost what it said: %q", sends[0].text)
	}
	// The decoration the bridge lays over a message stays: nothing about this rule is about the
	// statusline, and the second knock of the change before this one is the fallback for that.
	if !carriesKind(sends[0].kinds, "divider") || !carriesKind(sends[0].kinds, "footer") {
		t.Fatalf("the message lost its decoration, which this rule does not ask for: %v", sends[0].kinds)
	}
	line := lineWith(t, logged, "draft-only block taken out of a delivered message chat 84")
	if !strings.Contains(line, "rewritten=1") || !strings.Contains(line, "dropped=0") {
		t.Fatalf("the record does not name the rewrite it made: %q", line)
	}
	if got := strings.Count(logged.String(), "rich delivery refused"); got != 0 {
		t.Fatalf("the transport refused %d delivery/deliveries of a payload it should never have seen: %s", got, logged.String())
	}
}

// TestAPayloadWithNothingDraftOnlyIsOfferedAsItWas guards the door against becoming a toll: a message
// made of blocks a message may carry goes out with no record of a change, so the record stays the
// signal that something was taken out.
func TestAPayloadWithNothingDraftOnlyIsOfferedAsItWas(t *testing.T) {
	b, ft, ctx := newDecoratedRefusalBot(t, 85, false)
	logged := captureJournal(t)

	blocks := []map[string]any{
		{"type": "paragraph", "text": "the run's working line"},
		{"type": "divider"},
		{"type": "footer", "text": "the session the reader named"},
	}
	if _, err := b.sendRichContent(ctx, 85, blocks, true, false, 0); err != nil {
		t.Fatalf("the offer was refused: %v", err)
	}
	if got := strings.Count(logged.String(), "draft-only block taken out"); got != 0 {
		t.Fatalf("a payload with nothing draft-only was recorded as changed %d time(s): %s", got, logged.String())
	}
	sends := refusalSends(ft)
	if len(sends) != 1 || !carriesKind(sends[0].kinds, "divider") {
		t.Fatalf("the payload did not go out as it came: %+v", sends)
	}
}
