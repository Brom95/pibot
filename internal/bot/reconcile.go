package bot

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/brom/pibot/internal/pi"
)

// ReconcileRuns is what a starting bridge does with its ledger before it starts
// polling. For every chat whose run never reported its end, the bridge drives the
// agent: it asks the harness to return that chat to the session the ledger names. It
// writes nothing to the chat while it still means to continue, because the continued
// run is the signal -- the agent resumes its own work in front of the Master, and its
// own end closes the record.
//
// The one moment the bridge speaks for a run is the moment it gives up on that run:
// giveUpRun says once, in the chat, that it stopped and why, because after that no
// agent is coming to speak for the run.
//
// What the bridge does not do: it never re-sends a prompt, never claims a result, and
// never announces an interruption on the Master's behalf.
func (b *Bot) ReconcileRuns(ctx context.Context) {
	for _, entry := range b.runs.openRuns() {
		b.reconcileRun(ctx, entry.Run.ChatID, entry.SessionRef)
	}
}

func (b *Bot) reconcileRun(ctx context.Context, chatID int64, sessionRef string) {
	if sessionRef == "" {
		b.giveUpRun(ctx, chatID, "the run left no session reference to return to")
		return
	}
	if b.runs.burstSpent(chatID) {
		b.giveUpRun(ctx, chatID, "resume attempts exhausted")
		return
	}

	resumer, ok := b.pi.(pi.Resumer)
	if !ok {
		b.giveUpRun(ctx, chatID, "this harness cannot return to a recorded session")
		return
	}

	if delay := b.runs.resumeDelay(chatID); delay > 0 {
		log.Printf("pibot: chat %d resume scheduled in %v", chatID, delay)
		b.scheduleResume(ctx, resumer, chatID, sessionRef)
		return
	}
	b.resumeRun(ctx, resumer, chatID, sessionRef)
}

// resumeRun charges one attempt before making it, so a process that dies during the
// attempt is already counted by the process that starts next.
//
// The run being continued is a run this bridge starts, so it is recorded as unfinished
// before the attempt: a continued run that dies too leaves something for the next start
// to reconcile, and a continued run that finishes settles its own record.
//
// An attempt the harness accepted is not made again. The continued run is the signal,
// and the bridge does not drive a second agent into a chat where one is already working
// in front of it. Only an attempt the harness refused is retried, on the wait its
// budget named.
func (b *Bot) resumeRun(ctx context.Context, resumer pi.Resumer, chatID int64, sessionRef string) {
	notice := pi.RestartNotice{
		ChatID:       chatID,
		SessionRef:   sessionRef,
		LastDelivery: b.runs.lastMessage(chatID),
	}
	b.runs.markResumed(chatID)
	b.runs.openRun(chatID, sessionRef)

	if err := resumer.ResumeSession(ctx, notice); err != nil {
		// A refusal the bridge means to try again is not a given-up run: the chat hears
		// nothing about it, because a continued run is still on its way.
		log.Printf("pibot: chat %d could not be returned to its session: %v", chatID, err)
		if !b.runs.hasOpenRun(chatID) {
			return
		}
		if b.runs.burstSpent(chatID) {
			b.giveUpRun(ctx, chatID, "resume attempts exhausted")
			return
		}
		log.Printf("pibot: chat %d still unfinished, next resume in %v", chatID, b.runs.resumeDelay(chatID))
		b.scheduleResume(ctx, resumer, chatID, sessionRef)
	}
}

// scheduleResume waits for the delay the budget named instead of spinning on a session
// that keeps dying, and it re-arms when its own timer woke before the wait was over:
// a planned attempt is an appointment the bridge keeps, not one it drops.
func (b *Bot) scheduleResume(ctx context.Context, resumer pi.Resumer, chatID int64, sessionRef string) {
	delay := b.runs.resumeDelay(chatID)
	if delay < 0 {
		delay = 0
	}
	time.AfterFunc(delay, func() {
		if ctx.Err() != nil || !b.runs.hasOpenRun(chatID) {
			return
		}
		if b.runLive(chatID) {
			return
		}
		if b.runs.burstSpent(chatID) {
			b.giveUpRun(ctx, chatID, "resume attempts exhausted")
			return
		}
		if !b.runs.resumeAllowed(chatID) {
			b.scheduleResume(ctx, resumer, chatID, sessionRef)
			return
		}
		b.resumeRun(ctx, resumer, chatID, sessionRef)
	})
}

// giveUpRun closes the record and says once in the chat that it stopped, naming why.
// Silence is what a run that is still coming deserves; this one has no run coming, so
// the line the bridge writes is the only signal the Master has that nothing more will
// arrive on its own.
func (b *Bot) giveUpRun(ctx context.Context, chatID int64, reason string) {
	b.runs.abandon(chatID, reason)
	log.Printf("pibot: chat %d run abandoned: %s", chatID, reason)
	notice := fmt.Sprintf("⚠️ I stopped trying to continue your run in this chat (%s). Nothing will resume it on its own — send your message again to continue.", reason)
	if err := b.SendNotifying(ctx, chatID, notice); err != nil {
		log.Printf("bot: given-up notice chat %d: %v", chatID, err)
	}
	// The record closed here too, whatever closed it, so this is the settle point this chat
	// has: a restart the operator asked for is issued after the bridge said what it stopped
	// doing, never before.
	b.firePendingRestart(ctx, chatID)
}

// runLive reports whether this chat has a run whose delivery is in progress right now,
// which is the moment the bridge must not drive another agent into it.
func (b *Bot) runLive(chatID int64) bool {
	b.bufferMu.Lock()
	defer b.bufferMu.Unlock()
	bs := b.bufferStates[chatID]
	return bs != nil && bs.active
}
