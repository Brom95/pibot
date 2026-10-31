package bot

import (
	"context"
	"log"
	"time"

	"github.com/brom/pibot/internal/pi"
)

// ReconcileRuns is what a starting bridge does with its ledger before it starts
// polling. For every chat whose run never reported its end, the bridge drives the
// agent: it asks the harness to return that chat to the session the ledger names. It
// writes nothing to the chat, because the continued run is the signal -- the agent
// resumes its own work in front of the Master, and its own end closes the record.
//
// What the bridge does not do: it never re-sends a prompt, never claims a result, and
// never announces an interruption on the Master's behalf.
func (b *Bot) ReconcileRuns(ctx context.Context) {
	for _, entry := range b.runs.openRuns() {
		chatID, ref := entry.Run.ChatID, entry.SessionRef

		if ref == "" {
			b.runs.abandon(chatID, "the run left no session reference to return to")
			log.Printf("pibot: chat %d run abandoned: no session reference", chatID)
			continue
		}
		if b.runs.burstSpent(chatID) {
			b.runs.abandon(chatID, "resume attempts exhausted")
			log.Printf("pibot: chat %d run abandoned: resume attempts exhausted", chatID)
			continue
		}

		resumer, ok := b.pi.(pi.Resumer)
		if !ok {
			b.runs.abandon(chatID, "this harness cannot return to a recorded session")
			log.Printf("pibot: chat %d is unresumable with this harness", chatID)
			continue
		}

		if delay := b.runs.resumeDelay(chatID); delay > 0 {
			log.Printf("pibot: chat %d resume scheduled in %v", chatID, delay)
			b.scheduleResume(ctx, resumer, chatID, ref, delay)
			continue
		}
		b.resumeRun(ctx, resumer, chatID, ref)
	}
}

// resumeRun charges the attempt before making it, so a process that dies during the
// attempt is already counted by the process that starts next.
func (b *Bot) resumeRun(ctx context.Context, resumer pi.Resumer, chatID int64, sessionRef string) {
	notice := pi.RestartNotice{
		ChatID:       chatID,
		SessionRef:   sessionRef,
		LastDelivery: b.runs.lastMessage(chatID),
	}
	b.runs.markResumed(chatID)
	if err := resumer.ResumeSession(ctx, notice); err != nil {
		// The bridge does not carry a resume failure into the chat: a run that cannot
		// be continued is reported in the log and in the ledger, where the Master can
		// find it, instead of being interrupted a second time by an error message.
		log.Printf("pibot: chat %d could not be returned to its session: %v", chatID, err)
	}
}

// scheduleResume waits for the delay the budget named instead of spinning on a session
// that keeps dying.
func (b *Bot) scheduleResume(ctx context.Context, resumer pi.Resumer, chatID int64, sessionRef string, delay time.Duration) {
	time.AfterFunc(delay, func() {
		if ctx.Err() != nil || !b.runs.resumeAllowed(chatID) {
			return
		}
		b.resumeRun(ctx, resumer, chatID, sessionRef)
	})
}
