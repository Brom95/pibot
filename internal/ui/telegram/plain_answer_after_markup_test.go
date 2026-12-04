package telegram

import (
	"context"
	"strings"
	"testing"
)

// Row 2.3 of unexecuted-calls-are-carried-back-in-the-run: a guard over behaviour already in the tree, written while
// the extension that answers this ending inside the run was still landing. The bridge chooses the closing line from
// the cause the centre named (closingNoticeFor, bot.go near line 4605) and from a call read out of the run's FINAL
// text (bot.go near line 4430); neither reading looks at an earlier message of the run. Once the extension corrects a
// written call inside the run, the last message can be an ordinary answer while an earlier one held the whole markup
// - and this guard holds what must still be true then: no line about a request that never ran, in either shape.
func TestPlainAnswerEndingCarriesNeitherTheNotExecutedLineNorTheWrittenAsAnswerLine(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{}, tg: ft}
	ctx := context.Background()

	// The markup shape the service journal printed live on 2026-11-18 for the run that reached for a bare read.
	const markup = "<tool_call>\n<function=read>\n<parameter=path>\n/tmp/x</parameter>\n</function>\n</tool_call>"
	const finalAnswer = "I will do the analysis after the reboot."

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("answer", "Part of this run's answer: "+markup))
	b.StreamFinaliseHandler(ctx, 100, finalAnswer, "stop")

	// Everything the reader received, in both shapes this bridge sends in.
	var received []string
	received = append(received, ft.sentTexts...)
	for _, p := range ft.plainSends {
		received = append(received, p.text)
	}
	for _, r := range ft.finalizes {
		received = append(received, richTextOfBlocks(r.rm))
	}
	for _, d := range ft.drafts {
		received = append(received, richTextOfBlocks(d.rm))
	}

	for _, want := range []string{CallNotExecutedNotice("read"), CallWrittenAsAnswerNotice("read")} {
		for _, got := range received {
			if strings.Contains(got, want) {
				t.Fatalf("a plain-answer ending told the reader a request never ran: %q reached the chat inside %q", want, got)
			}
		}
	}
	// The guard is not vacuous: the run's answer arrived, and it is the one message that notified.
	if !strings.Contains(strings.Join(received, " | "), finalAnswer) {
		t.Fatalf("the run's plain answer never reached the reader, so the absence of the two lines proves nothing: %q", received)
	}
	notifying := 0
	for _, r := range ft.finalizes {
		if !r.disableNotif && !r.refused {
			notifying++
		}
	}
	for _, p := range ft.plainSends {
		if !p.disableNotif {
			notifying++
		}
	}
	if notifying != 1 {
		t.Fatalf("the ending sent %d notifying messages, want the answer alone", notifying)
	}
}
