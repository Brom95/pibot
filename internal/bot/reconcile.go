package bot

import (
	"context"
	"fmt"
	"log"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// The bridge is what the centre's own seams are wired to: it speaks the cause the resume director
// hands back, and it is the layer the centre asks for durability from, because the ledger document is
// the bridge's to write (5.1 left it there).
var (
	_ manager.ResumeChat  = (*Bot)(nil)
	_ manager.LedgerStore = (*Bot)(nil)
)

// ReconcileRuns is what a starting bridge does with the runs its ledger still holds open. The
// decision of when to reopen a chat, how many times to try, how long the next attempt waits, and when
// to stop trying is the centre's resume director (internal/manager/resume.go): it reads the centre's
// run ledger, the centre's delivery registry and the centre's delivery windows, and it drives the
// adapter's own resume capability with an agent.ResumeRequest.
//
// What stays here is the bridge's own half of the job, and it is half of what a reader sees: building
// that director over the records this bridge keeps, and saying the one line a chat gets when the centre
// stops trying.
func (b *Bot) ReconcileRuns(ctx context.Context) {
	if director := b.resumeDirector(); director != nil {
		director.ReconcileAll(ctx)
	}
}

// resumeDirector builds the centre's orchestrator over this bridge's records: the run ledger and
// delivery registry the bridge holds, the delivery windows the bridge states as it delivers, the
// adapter's resume capability when the adapter in front of this bridge has one (the centre discovers
// that capability, as the design requires, rather than assuming it), and the bridge itself as both the
// chat the centre speaks through and the store it asks durability from.
//
// One director per set of records. An appointment is booked on the director that booked it, so a bridge
// whose ledger was replaced - which tests drive, and which a restarted daemon does when it loads the
// file again - drops the old director's appointments instead of letting two directors spend one
// chat's budget.
func (b *Bot) resumeDirector() *manager.ResumeDirector {
	// A bridge with no records has no run to bring back to a session: what the director reads are
	// this bridge's records, and a bridge built without them has nothing for it to read.
	if b.runs == nil {
		return nil
	}
	b.resumeMu.Lock()
	defer b.resumeMu.Unlock()

	if b.resume != nil && b.resumeLedger == &b.runs.ledger {
		return b.resume
	}
	if b.resume != nil {
		b.resume.CancelPending()
	}

	var resumer agent.Resumer
	if r, ok := b.pi.(agent.Resumer); ok {
		resumer = r
	}
	b.resumeLedger = &b.runs.ledger
	b.resume = manager.NewResumeDirector(
		&b.runs.ledger, &b.runs.deliveries, &b.deliveryWindows,
		resumer, b, b, manager.SystemClock{},
	)
	return b.resume
}

// AnnounceResumeGiveUp is the chat half the centre declared (manager.ResumeChat): the one line a chat
// gets when the centre stops trying to continue its run. The cause is the centre's and was chosen
// before the record closed; the words here are the bridge's, picked per cause, because this is the
// layer that speaks to the Master. The restart an operator asked for is issued right after that line,
// so a give-up is also a settle point for a pending restart.
func (b *Bot) AnnounceResumeGiveUp(ctx context.Context, conv contract.ConversationID, cause manager.ResumeCause) error {
	chatID, ok := conv.Int64()
	if !ok {
		log.Printf("pibot: resume give-up for conversation %q: not a chat this bridge can reach", conv)
		return fmt.Errorf("conversation %q is not a chat this bridge can reach", conv)
	}

	notice := fmt.Sprintf("⚠️ I stopped trying to continue your run in this chat (%s). Nothing will resume it on its own — send your message again to continue.", resumeGiveUpWords(cause))
	sendErr := error(nil)
	if err := b.SendNotifying(ctx, chatID, notice); err != nil {
		log.Printf("pibot: chat %d give-up notice: %v", chatID, err)
		sendErr = err
	}
	// The restart an operator asked for is issued after the give-up is said, whether or not the chat
	// took the line: the run it was waiting for is settled either way, and the record is already
	// closed with its reason.
	b.firePendingRestart(ctx, chatID)
	return sendErr
}

// resumeGiveUpWords renders the centre's cause into the clause a reader sees. A cause this bridge has
// no words for falls back to the sentence the centre stated, so a new cause is still said out loud
// instead of arriving as an empty parenthesis.
func resumeGiveUpWords(cause manager.ResumeCause) string {
	switch cause.Code {
	case manager.ResumeSpentBudget:
		return "resume attempts exhausted"
	case manager.ResumeAdapterGone:
		return "this harness cannot return to a recorded session"
	case manager.ResumeNoSessionRef:
		return "the run left no session reference to return to"
	default:
		return cause.Reason
	}
}

// StoreLedger is the centre's LedgerStore seam: this bridge owns the ledger document, so this is where
// the centre's records reach the file. It answers the centre with nothing, which is what keeps a
// durability failure from being mistaken for a resume decision: the centre cannot turn a failed write
// into a reason a run stopped.
func (b *Bot) StoreLedger() {
	if b.runs != nil {
		b.runs.save()
	}
}
