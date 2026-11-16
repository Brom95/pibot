package telegram

// The half of the 2026-11-16 reading that the centre cannot state for itself. The bridge puts the run on the
// record before the prompt leaves (run_record_bridge_test.go), so a message whose prompt reaches no host owns
// a record that nothing will ever close by reporting an end. The journal of that afternoon shows what the
// machine did with that shape: `telegram update id=988563169 ... text="Ты написал: ..."` at 16:30:59, with no
// line of any kind after it, and the drain asked at 16:32:36 counting "1 run(s) in flight" - the record this
// very message had opened, standing for 1 min 37 s over a process that had been gone since 16:29:31. The
// reader's chat was left without an answer and without a refusal, which is what these two rows exist to
// prevent: a failed send closes the record its own message opened, and says so to the chat.

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/telegram"
)

// refusingPromptProbe is an adapter that answers a prompt the way a dead conversation answers one: with a
// refusal naming the reason, never with a run.
type refusingPromptProbe struct {
	stubAgent
	reason string
	seen   bool
}

func (p *refusingPromptProbe) SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []agent.Image, attachments []string) error {
	return errors.New(p.reason)
}

// TestAChatWhosePromptReachesNoHostIsAnsweredWithItsRecordClosed answers the reader's message in the shape
// the journal measured. The record the message opened must not stand behind it, and the chat must be told why
// nothing is coming: the message that gets neither answer nor refusal is the one that leaves the reader
// reaching for a control, which is exactly what he did at 16:31:16 with /reboot and at 16:32:36 with the
// unit's stop.
func TestAChatWhosePromptReachesNoHostIsAnsweredWithItsRecordClosed(t *testing.T) {
	b, h := newRecordBot(t)
	probe := &refusingPromptProbe{stubAgent: *h, reason: "the conversation's process is gone"}
	wireAllPorts(b, probe)
	tr, ok := b.tg.(*fakeTransport)
	if !ok {
		t.Fatalf("this bridge was wired with %T as its transport, want the recording fakeTransport", b.tg)
	}

	msg := &telegram.TelegramMessage{Chat: telegram.TelegramChat{ID: 4243}, From: &telegram.TelegramUser{ID: 4243}, Text: "are you there?"}
	if err := b.HandlePrompt(context.Background(), msg); err != nil {
		t.Fatalf("the bridge turned a failed send into a failed update: %v", err)
	}

	if b.runs.HasOpenRun(chatRef(4243)) {
		t.Fatalf("the run record this message opened is left standing with no host behind it: this is the state that held the chat for 1 min 37 s on 2026-11-16")
	}
	tr.mu.Lock()
	texts := append([]string(nil), tr.sentTexts...)
	tr.mu.Unlock()
	answered := false
	for _, s := range texts {
		if strings.Contains(s, "gone") {
			answered = true
		}
	}
	if !answered {
		t.Fatalf("the chat was left silent after its prompt reached no host: sent texts = %q, want one carrying the reason the send gave", texts)
	}
}
