package bot

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// The bridge is what the centre's own seams are wired to: it speaks the cause the resume director
// hands back, and it answers the resume director's delivery window question. Durability is no longer
// something the centre asks of this layer: 5.4 moved the run record document into the centre, so the
// store the director is handed is the centre's own (manager.RunLedgerStore).
var _ manager.ResumeChat = (*Bot)(nil)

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
	// Row 12.7, said before anything is resumed: a record the ledger still holds open at startup is a run a
	// previous process was working on when it died, and pi keeps no trace of the turn that was cut - a
	// pending assistant message is not persisted in the session record. So the agent of that session is
	// told it was restarted, once, through the centre that carries the fact; the chat is told nothing.
	if b.runs != nil && b.notices != nil {
		for _, open := range b.runs.OpenRuns() {
			chatID, known := open.Chat.Int64()
			if !known {
				continue
			}
			b.notices.NoteCutRun(chatID, "the daemon restarted while this conversation's run was in progress")
		}
	}
	// The other half of the row, and the one a graceful restart leaves behind: a run the drain ended is
	// closed in the record rather than left open, so nothing above would ever mark it. The bridge wrote
	// the reason down as it ended the run, and here it reads it back - then takes the note off the record,
	// because a fact that was already carried must not be carried again at the next start.
	if b.runs != nil && b.notices != nil {
		consumed := 0
		for conv, note := range b.runs.Ledger().NoteRecords() {
			if !strings.Contains(strings.ToLower(note.Reason), "restarted") {
				continue
			}
			chatID, known := conv.Int64()
			if !known {
				continue
			}
			b.notices.NoteCutRun(chatID, note.Reason)
			b.runs.Ledger().ClearStopNote(conv)
			consumed++
		}
		if consumed > 0 {
			b.runs.StoreLedger()
		}
	}
	// Row 2.2: what this pass owes is read before the director is asked to pay it, so the line below can
	// name the conversations this pass carried and no others.
	var owedBefore []manager.OwedCut
	if b.runs != nil {
		owedBefore = b.runs.ResumeOwed()
	}

	if director := b.resumeDirector(); director != nil {
		director.ReconcileAll(ctx)
		// Row 2.1 of openspec/changes/a-cut-run-comes-back-on-its-own: the conversations a drain closed on
		// purpose are not open records, and ReconcileAll cannot see them. Their continuation is asked for
		// here, on the same budget and the same ladder, from the marker the drain wrote.
		director.ReconcileCuts(ctx)
	}
	// Row 3.1: a conversation this pass carried back to its session hears one line saying so, with the
	// attempts the bridge still has behind it. The markers read before the pass are what name them: a
	// conversation nobody owed is told nothing.
	for _, cut := range owedBefore {
		chatID, known := cut.Chat.Int64()
		if !known || b.runs == nil {
			continue
		}
		if b.runs.IsResumeOwed(cut.Chat) || !b.runs.HasOpenRun(cut.Chat) {
			// Still owed (not attempted yet), or given up on with no run behind it: not a continuation.
			continue
		}
		left := b.runs.Policy().Burst - b.runs.ResumeAttempts(cut.Chat)
		if left < 0 {
			left = 0
		}
		if err := b.SendNotifying(ctx, chatID, tui.CutRunWords(tui.CutRunResumed, left, "")); err != nil {
			log.Printf("bot: cut-run continued line chat %d: %v", chatID, err)
		}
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

	if b.resume != nil && b.resumeLedger == b.runs.Ledger() {
		return b.resume
	}
	if b.resume != nil {
		b.resume.CancelPending()
	}

	resumer := b.resumer
	b.resumeLedger = b.runs.Ledger()
	b.resume = manager.NewResumeDirector(
		b.runs.Ledger(), b.runs.Deliveries(), &b.deliveryWindows,
		resumer, b, b.runs, manager.SystemClock{},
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

	// Row 3.1 of openspec/changes/a-cut-run-comes-back-on-its-own: the words belong to the interface layer,
	// and this one stops handing the reader an errand. The bridge is the side that cut the run and the side
	// that owed the continuation; asking him to send his message again is asking him to do the bridge's work.
	notice := tui.CutRunWords(tui.CutRunUnknownCause, 0, resumeGiveUpWords(cause))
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
