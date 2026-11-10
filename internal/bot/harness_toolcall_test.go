package bot

import (
	"context"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/contract"
)

// harnessCallText is a tool call the harness wrote as assistant text rather than as a
// tool-call event: the shape the Master has reported over and over ("Это toll_call а не
// завершение рана"), and the shape the live daemon delivered on 2026-11-03 at 13:59:22 -
// message 16986 carried the markup as a 💬 paragraph and a footer reading "✅ idle ·
// 28% ctx", so an action in the middle of a run arrived as a finalisation.
const harnessCallText = `<tool_call>
<function=tools__read>
<parameter=path>
/media/brom/storage/Projects/personal/pibot/.pi/skills/ask-the-master/SKILL.md
</parameter>
</function>
`

// TestTextShapedToolCallReachesTheReaderAsAToolAction: agent text that is nothing but a
// harness tool call is working text, and the reader has to see it as an action - never as
// a prose paragraph, and never as the run's closing words.
func TestTextShapedToolCallReachesTheReaderAsAToolAction(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 121)
	b.StreamUpdateHandler(ctx, 121, &contract.Block{Kind: contract.BlockAnswer, Text: harnessCallText})

	var sawAction bool
	for _, d := range ft.drafts {
		for _, blk := range richBlocks(d.rm) {
			sum, _ := blk["summary"].(string)
			if strings.Contains(sum, "tools__read") {
				sawAction = true
			}
			if txt, _ := blk["text"].(string); strings.Contains(txt, "<tool_call>") || strings.Contains(txt, "<function=tools__read>") {
				t.Fatalf("harness tool-call markup reached the reader as prose: %q", txt)
			}
		}
	}
	if !sawAction {
		t.Fatal("the text-shaped tool call was not shown as an action at all: the reader got a paragraph of markup or nothing")
	}

	b.StreamFinaliseHandler(ctx, 121, "", "end_turn")
	for _, f := range ft.finalizes {
		body := dumpText(f.rm)
		if strings.Contains(body, "<tool_call>") {
			t.Fatalf("a delivered message carried raw harness tool-call markup as its content: %q", body)
		}
	}
}

// TestInterimWorkingMessageCarriesNoRunStateFooter: a window copy is history, not a state
// announcement. Carrying the statusline footer made it claim "✅ idle" in the middle of a
// run, which is how a working block got read as the run's ending.
func TestInterimWorkingMessageCarriesNoRunStateFooter(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	// The cadence this test pins is the 30-second window, so the test names it: a chat that chose
	// nothing gets each block as a message of its own, and in that cadence nothing accumulates in a
	// window to be flushed.
	inWindowsCadence(b)
	ctx := context.Background()

	b.StreamStartHandler(ctx, 122)
	b.StreamUpdateHandler(ctx, 122, streamBlockForTag("thinking", "measuring the wire body"))
	b.StreamUpdateHandler(ctx, 122, streamBlockForTag("preformatted", "bash: journalctl -u pibot.service"))

	b.bufferMu.Lock()
	if bs := b.bufferStates[122]; bs != nil {
		bs.WindowStart = time.Now().Add(-31 * time.Second)
	}
	b.bufferMu.Unlock()
	b.emitBufferMessages(ctx)

	if len(ft.finalizes) == 0 {
		t.Fatal("no window message was delivered")
	}
	dump := ft.finalizes[len(ft.finalizes)-1]
	for _, blk := range richBlocks(dump.rm) {
		kind, _ := blk["type"].(string)
		if kind == "footer" || kind == "header" {
			t.Fatalf("a window copy of working text carried a run-state %s: %v - a mid-run history message must not announce that the bot is idle or that the run ended", kind, blk)
		}
	}
}

// prosePlusHarnessCall is the ending the reader received on 2026-11-10 at 04:51:03: a finished
// answer of prose with the harness tool-call block written after it. The streaming path stripped
// the block from the draft and logged the name, and finalise delivered it raw, so the 22889-byte
// message ended with the block itself (chat 123456789; the Master's next message quoted it back).
const prosePlusHarnessCall = `Итог этого прогона готов, отчёт выше.
<tool_call>
<function=tools.ask_user_question>
<parameter=questions>
[{"header": "exposure", "question": "Как закрывать строку 3.2?"}]
</parameter>
</function>
</tool_call>
`

// heldAnswerPlusHarnessCall is the same shape one answer earlier: a held answer carrying a
// request, delivered by the same function the final answer goes through.
const heldAnswerPlusHarnessCall = `Половина ответа, которую читатель ещё не видел.
<tool_call>
<function=tools.write>
<parameter=path>
/tmp/x
</parameter>
</function>
</tool_call>
`

// TestFinalAnswerCarryingToolCallMarkupIsDeliveredWithoutIt: finalize recognizes a tool request
// written as text in an answer that also carries prose. The reader gets the prose, never the
// markup: the streaming path has hidden this markup since before 2026-11-03, and the run's last
// message was the one place where it still reached him.
func TestFinalAnswerCarryingToolCallMarkupIsDeliveredWithoutIt(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 131)
	b.StreamUpdateHandler(ctx, 131, &contract.Block{Kind: contract.BlockAnswer, Text: prosePlusHarnessCall})
	b.StreamFinaliseHandler(ctx, 131, prosePlusHarnessCall, "end_turn")

	if len(ft.finalizes) == 0 {
		t.Fatal("an answer of prose plus a tool-call block delivered no final message at all")
	}
	var sawProse bool
	for _, f := range ft.finalizes {
		body := dumpText(f.rm)
		if strings.Contains(body, harnessCallOpen) || strings.Contains(body, harnessFuncMark) {
			t.Fatalf("a message of that run carried harness tool-call markup to the reader: %q", body)
		}
		if strings.Contains(body, "Итог этого прогона готов") {
			sawProse = true
		}
	}
	if !sawProse {
		t.Fatalf("the prose of the answer did not reach the reader: %d messages delivered", len(ft.finalizes))
	}
}

// TestHeldAnswerReleasedToTheReaderCarriesNoToolCallMarkup: the held interim answer is delivered
// by the same function as the final one, so the same rule strips it.
func TestHeldAnswerReleasedToTheReaderCarriesNoToolCallMarkup(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 132)
	b.StreamUpdateHandler(ctx, 132, &contract.Block{Kind: contract.BlockAnswer, Text: heldAnswerPlusHarnessCall})
	b.StreamUpdateHandler(ctx, 132, &contract.Block{Kind: contract.BlockAnswer, Text: "Вторая половина ответа."})
	b.StreamFinaliseHandler(ctx, 132, "Вторая половина ответа.", "end_turn")

	var sawHeld bool
	for _, f := range append(append([]richCapture{}, ft.finalizes...), ft.drafts...) {
		body := dumpText(f.rm)
		if strings.Contains(body, "Половина ответа, которую читатель ещё не видел") {
			sawHeld = true
			if strings.Contains(body, harnessCallOpen) || strings.Contains(body, harnessFuncMark) {
				t.Fatalf("the held answer reached the reader with harness tool-call markup: %q", body)
			}
		}
	}
	if !sawHeld {
		t.Fatal("the held answer never reached the reader, so the strip was never observed")
	}
}

// TestFinaliseNamesInTheJournalWhatItStrippedOutOfAnAnswer: a reader diagnosing from the log has
// to tell a swallowed question from a run that never tried to ask. The streaming path already
// logs the name; finalize did not, and the journal of the live ending carried the name once.
func TestFinaliseNamesInTheJournalWhatItStrippedOutOfAnAnswer(t *testing.T) {
	var logged strings.Builder
	old := log.Writer()
	log.SetOutput(&logged)
	defer log.SetOutput(old)

	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 133)
	b.StreamFinaliseHandler(ctx, 133, prosePlusHarnessCall, "end_turn")

	if !strings.Contains(logged.String(), "tools.ask_user_question") {
		t.Fatalf("finalize stripped or ignored a tool request without naming it in the journal: %q", logged.String())
	}
}

// TestAnswerThatCarriedACallTellsTheReaderItWasNotExecuted: a reader waiting for a question that
// never arrived has to be able to see that. The line arrives silently, because the answer above
// it is the run's one notifying message.
func TestAnswerThatCarriedACallTellsTheReaderItWasNotExecuted(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 134)
	b.StreamUpdateHandler(ctx, 134, &contract.Block{Kind: contract.BlockAnswer, Text: prosePlusHarnessCall})
	b.StreamFinaliseHandler(ctx, 134, prosePlusHarnessCall, "end_turn")

	notifying := 0
	var sawNotice bool
	for _, f := range ft.finalizes {
		body := dumpText(f.rm)
		if strings.Contains(body, "ask_user_question") && strings.Contains(body, "не выполнил") {
			sawNotice = true
			if !f.disableNotif {
				t.Fatalf("the line about a call the bridge never executed notified: %+v", f)
			}
		}
		if strings.Contains(body, "Итог этого прогона готов") && !f.disableNotif {
			notifying++
		}
	}
	if !sawNotice {
		t.Fatalf("the reader was never told the call was written as text and not executed; delivered: %d messages", len(ft.finalizes))
	}
	if notifying != 1 {
		t.Fatalf("the run delivered %d notifying answer messages, want exactly one", notifying)
	}
}
