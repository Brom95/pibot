package telegram

import (
	"context"
	"github.com/brom/pibot/internal/telegram"
	"testing"
	"time"
)

// This file holds row 4.13: the side that carries something from a chat to the agent and the side that
// carries an answer to a control the daemon already put in front of that chat may not hold each other.
// The measured shape is in the journal of 2026-11-02: an extension draft opened a question, the run could only
// end once that question was answered, and the answer was a control press sitting in the queue of the one
// working side that was itself standing inside a prompt handoff. Every press was acknowledged - Telegram
// stopped spinning, so the reader believed the press had been seen - and nothing was ever worked out, until
// the service was restarted and the question was refused as conversation_closed.
//
// The seam is the poll loop again, because that is where a press either shares a worker with a prompt or
// does not.

// waitRecordedEvent waits until one named event shows up in the recorded order, by reading snapshots of that
// order instead of consuming the recorder signal channel. These tests await several events at once, and the
// order they arrived in is the thing being proved: a waiter that swallows an earlier event hides it from the
// next one, which measures the test rather than the daemon.
func waitRecordedEvent(t *testing.T, rec *pressRecorder, want string, within time.Duration) {
	t.Helper()
	deadline := time.Now().Add(within)
	for {
		order := rec.order()
		for _, event := range order {
			if event == want {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("no %q happened within %s; the events this daemon produced in order: %v", want, within, order)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// TestAControlAnswerIsWorkedWhileAPromptHandoffIsHeld is that journal shape driven directly: one update
// carries a prompt whose handoff does not finish on its own, the next update carries a press on an open
// question, and the press has to be resolved while that handoff is still standing. A run that is waiting
// for a control answer must not be able to keep that answer from ever arriving.
func TestAControlAnswerIsWorkedWhileAPromptHandoffIsHeld(t *testing.T) {
	rec := newPressRecorder()
	h := &blockingHarness{rec: rec, entered: make(chan struct{}, 1), release: make(chan struct{}), promptHold: make(chan struct{})}
	tg := &pressQueueTransport{rec: rec, blank: make(chan struct{}), batches: [][]telegram.TelegramUpdate{
		{{UpdateID: 31, Message: &telegram.TelegramMessage{ID: 950, Chat: telegram.TelegramChat{ID: 42, Type: "private"}, Text: "keep working"}}},
		{{UpdateID: 32, Callback: privateCallback("press-31", "dlg:9:1", 951)}},
	}}
	b := pressQueueBot(t, tg, h)

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() { runDone <- b.Run(ctx) }()

	waitRecordedEvent(t, rec, "prompt:keep working", 3*time.Second)
	waitRecordedEvent(t, rec, "ack:press-31", 3*time.Second)

	// The prompt handoff is still standing - this test has not released it - and the answer to the control has
	// to have been worked out anyway. If it has not, the journal of 2026-11-02 just repeated itself: a press
	// the reader saw and the daemon never worked.
	waitRecordedEvent(t, rec, "answer:9", 3*time.Second)

	// The answer to the control was worked out, and the question message was written for it, while the prompt
	// handoff was still standing - the test has not released it. That is the whole point of two working sides:
	// an answer must never queue behind the run that is waiting for that very answer.
	order := rec.order()
	if eventPos(order, "promptdone:keep working") >= 0 {
		t.Fatalf("the prompt handoff finished on its own, so nothing was proved about a held handoff: %v", order)
	}
	ackPos, answerPos, editPos := eventPos(order, "ack:press-31"), eventPos(order, "answer:9"), eventPos(order, "edit")
	if ackPos > answerPos {
		t.Fatalf("the press was acknowledged only after its answer was worked out (%d then %d in %v): the reader sat on a spinner for the work behind it", ackPos, answerPos, order)
	}
	if answerPos > editPos {
		t.Fatalf("the question message was written before its tap was resolved (%d before %d in %v)", answerPos, editPos, order)
	}

	close(h.promptHold)
	waitRecordedEvent(t, rec, "promptdone:keep working", 3*time.Second)

	cancel()
	if err := <-runDone; err != nil && ctx.Err() == nil {
		t.Fatalf("the poll loop ended with a failure: %v", err)
	}
}

// TestThePollOffsetIsNotAdvancedPastWorkThatHasNotFinished keeps the durability half honest while both
// sides work at once: the poll offset tells Telegram which updates this daemon has done the work behind, and
// an answer that finishes early may not drag the acknowledged point past a prompt whose work is still
// standing - otherwise a restart drops that prompt instead of reading it again.
func TestThePollOffsetIsNotAdvancedPastWorkThatHasNotFinished(t *testing.T) {
	rec := newPressRecorder()
	h := &blockingHarness{rec: rec, entered: make(chan struct{}, 1), release: make(chan struct{}), promptHold: make(chan struct{})}
	tg := &pressQueueTransport{rec: rec, blank: make(chan struct{}), batches: [][]telegram.TelegramUpdate{
		{{UpdateID: 41, Message: &telegram.TelegramMessage{ID: 960, Chat: telegram.TelegramChat{ID: 42, Type: "private"}, Text: "held prompt"}}},
		{{UpdateID: 42, Callback: privateCallback("press-41", "dlg:11:1", 961)}},
	}}
	b := pressQueueBot(t, tg, h)

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() { runDone <- b.Run(ctx) }()

	waitRecordedEvent(t, rec, "prompt:held prompt", 3*time.Second)
	waitRecordedEvent(t, rec, "answer:11", 3*time.Second)

	if saved := b.loadPollOffset(); saved > 41 {
		cancel()
		<-runDone
		t.Fatalf("the poll offset moved to %d while update 41 was still being worked: a restart would never read that prompt again, and an answer that finished early pulled the acknowledged point past work that had not finished (%v)", saved, rec.order())
	}

	close(h.promptHold)
	waitRecordedEvent(t, rec, "promptdone:held prompt", 3*time.Second)

	// Both updates have now been worked out, so the acknowledged point may pass both of them.
	var saved int64
	for attempt := 0; attempt < 30; attempt++ {
		if saved = b.loadPollOffset(); saved >= 42 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	cancel()
	if err := <-runDone; err != nil && ctx.Err() == nil {
		t.Fatalf("the poll loop ended with a failure: %v", err)
	}
	if saved < 42 {
		t.Fatalf("the poll offset stayed at %d after both updates had been worked out: it never caught up, so the next start reads work it already did: %v", saved, rec.order())
	}
}
