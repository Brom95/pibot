package manager

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// ResumeCode is why the centre stopped trying to continue a run, named in the centre's own
// vocabulary. The interface layer renders the sentence a chat reads from this code; the words a
// reader sees belong to the layer that speaks to the reader, and the reason a run stopped is
// stated here.
type ResumeCode string

const (
	// ResumeSpentBudget says every attempt this conversation was allowed has been paid for.
	ResumeSpentBudget ResumeCode = "budget spent"
	// ResumeAdapterGone says nothing in front of the centre can return a conversation to a
	// recorded session. It is the centre's own observation: the capability is absent.
	ResumeAdapterGone ResumeCode = "adapter is gone"
	// ResumeNoSessionRef says the record named no session to return to, so there is nothing the
	// centre could ask an adapter to reopen.
	ResumeNoSessionRef ResumeCode = "no session reference"
)

// reason is the one sentence the run ledger keeps as why this conversation stopped. It is stated
// from the code, so a reason can never disagree with the cause it came from.
func (c ResumeCode) reason() string {
	switch c {
	case ResumeSpentBudget:
		return "resume attempts exhausted"
	case ResumeAdapterGone:
		return "this bridge cannot return to a recorded session"
	case ResumeNoSessionRef:
		return "the run left no session reference to return to"
	default:
		return string(c)
	}
}

// ResumeCause is the whole of what the centre knows at the moment it stops trying: which of its
// causes applies, how many attempts the conversation paid for, when the budget closed, and the
// sentence the ledger keeps. It carries no message text, no prompt and no answer: the facts a
// give-up is made of, and nothing a run produced.
type ResumeCause struct {
	Code     ResumeCode
	Reason   string
	Attempts int
	SpentAt  time.Time
}

// Clock is how the centre is told what time it is and how it books a wait for later. It is not a
// port: no adapter implements it, the centre ships the only clock it runs on, and it exists so the
// centre's appointments are the centre's own - to keep, to replace, and (from 6.4) to cancel. A
// callback is taken here and nowhere a port may take one, which is what D3 forbids on a port.
type Clock interface {
	// Now is the centre's reading of the current instant.
	Now() time.Time
	// AfterFunc books wakeup after d, and hands back the way to stop that booking.
	AfterFunc(d time.Duration, wakeup func()) CancelFunc
}

// CancelFunc stops something the centre booked. Stopping what already happened says nothing.
type CancelFunc func()

// SystemClock is the centre's own clock: the machine's time, with appointments taken on it.
type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now() }

func (SystemClock) AfterFunc(d time.Duration, wakeup func()) CancelFunc {
	timer := time.AfterFunc(d, wakeup)
	return func() { timer.Stop() }
}

// LedgerStore is the centre's way of saying that the facts it owns changed and must be durable
// before this process can be lost. It is declared by the centre and wired by the composition root
// to whichever layer owns the document - 5.1 left the document the interface's, and this seam is how
// the centre asks for it without ever naming a file, a format or a write. It is not a port: no
// adapter implements it, and it answers with nothing because the shape of the record is not the
// centre's question to ask.
type LedgerStore interface {
	// StoreLedger writes what the centre holds.
	StoreLedger()
}

// ResumeChat is the centre's half of a chat: the one line a conversation gets when the centre stops
// trying to continue its run. It is declared by the centre and wired by the composition root to
// whichever interface layer is in front of the Master; it is not an adapter capability, so it is
// neither an Implementation row nor a port. The cause travels as a value the centre owns, and the
// layer that speaks renders the sentence from it.
type ResumeChat interface {
	// AnnounceResumeGiveUp is the moment a conversation is told that nothing more will arrive on
	// its own, and why.
	AnnounceResumeGiveUp(ctx context.Context, conv contract.ConversationID, cause ResumeCause) error
}

// ResumeDirector is the centre's orchestrator of unfinished runs. It decides whether a conversation
// whose run never reported its end is reopened now, reopened later, or given up on, and it holds the
// appointments it booked while it waits.
//
// Everything it reads is the centre's own: the run ledger for what is unfinished and what a
// conversation may still spend, the delivery registry for the identity of the last delivery the
// request has to carry, and the delivery windows for whether an answer is being written right now -
// the fact that replaces asking a bridge whether it is busy. Everything it hands out is the
// abstraction's own vocabulary: an agent.Resumer is asked to reopen a session with an
// agent.ResumeRequest, and a ResumeChat is asked to render a ResumeCause. It names no service
// manager, no process, no pid and no transport.
//
// A give-up is the centre's moment: it closes the record, writes the reason into its own ledger, and
// asks the interface layer to say it - once, and after the record is already closed, so a chat the
// interface cannot reach still leaves the centre's record stopped.
type ResumeDirector struct {
	runs       *RunLedger
	deliveries *DeliveryRefs
	windows    *DeliveryWindows

	// adapter is nil when nothing in front of the centre can reopen a session: the director then
	// gives up with its own cause instead of pretending an attempt happened.
	adapter agent.Resumer
	// chat is nil when there is nobody to tell: the record is still closed and the reason still
	// written, because a give-up is a state before it is a sentence.
	chat  ResumeChat
	clock Clock
	// store is nil when there is nothing to write to: the centre still holds its facts, and a
	// process that never asked for durability loses nothing it was promised.
	store LedgerStore

	mu      sync.Mutex
	pending map[contract.ConversationID]CancelFunc
}

// NewResumeDirector wires the director over the centre's own records, the adapter capability it may
// drive, the chat half it may speak through, the store it may ask durability from, and the clock it
// books its waits on. A nil clock means the centre's own SystemClock.
func NewResumeDirector(runs *RunLedger, deliveries *DeliveryRefs, windows *DeliveryWindows, adapter agent.Resumer, chat ResumeChat, store LedgerStore, clock Clock) *ResumeDirector {
	if clock == nil {
		clock = SystemClock{}
	}
	return &ResumeDirector{
		runs:       runs,
		deliveries: deliveries,
		windows:    windows,
		adapter:    adapter,
		chat:       chat,
		store:      store,
		clock:      clock,
		pending:    map[contract.ConversationID]CancelFunc{},
	}
}

// durable asks for the records to be written down. It is called at the two moments the centre knows
// an answer depends on them surviving: just before an attempt is made, because charging the attempt
// first is what makes a process that dies mid-attempt already counted by the one that starts next; and
// just after a record is closed with its reason, because a give-up that was not written down is a
// conversation the next start will reopen quietly.
func (d *ResumeDirector) durable() {
	if d.store != nil {
		d.store.StoreLedger()
	}
}

// ReconcileAll walks every run the ledger records as unfinished, oldest first. A conversation whose
// attempt cannot be made is reported in the log and does not stop the next conversation: a budget
// belongs to one chat, and so does its failure.
func (d *ResumeDirector) ReconcileAll(ctx context.Context) {
	if d.runs == nil {
		return
	}
	for _, run := range d.runs.OpenRuns() {
		if ctx.Err() != nil {
			return
		}
		if err := d.ReconcileOne(ctx, run.Chat); err != nil {
			log.Printf("resume: conversation %q: %v", run.Chat, err)
		}
	}
}

// ReconcileOne makes the decision for one conversation, reading the session reference out of the
// centre's own record rather than being told it.
func (d *ResumeDirector) ReconcileOne(ctx context.Context, conv contract.ConversationID) error {
	if d.runs == nil {
		return nil
	}
	run, open := d.runs.OpenRunFor(conv)
	if !open {
		// Nothing is unfinished: the run reported its end, or this conversation was already given
		// up on and its record closed.
		return nil
	}
	switch {
	case run.SessionRef == "":
		return d.giveUp(ctx, conv, ResumeNoSessionRef)
	case d.adapter == nil:
		return d.giveUp(ctx, conv, ResumeAdapterGone)
	case d.runs.BurstSpent(conv):
		return d.giveUp(ctx, conv, ResumeSpentBudget)
	case d.inProgress(conv):
		// An answer for this conversation is still on its way. The centre neither drives a second
		// agent into the chat nor tells the chat anything: the run it is waiting for is still
		// coming, and this one is not the moment to speak.
		return nil
	}
	if delay := d.runs.ResumeDelay(conv, d.clock.Now()); delay > 0 {
		d.book(ctx, conv, delay)
		return nil
	}
	return d.attempt(ctx, conv, run.SessionRef)
}

// ReconcileCuts is the other half of what a starting centre owes: conversations whose run record the
// previous process closed on purpose - a drain the reader asked for, a restart the bridge itself issued -
// and which are therefore not open records, yet still owe their continuation (openspec/changes/a-cut-run-
// comes-back-on-its-own, row 2.1).
//
// The two readings cannot share one loop: unsettledChats unions the open records with the delivery windows
// (drain.go:363), so a cut carried as an open record is what made a later drain stand still for 1m8.7s over
// a run that had been over for 74 s (measured 2026-11-07). The marker is a fact of its own, and this loop
// reads only that. Everything below it is the machinery an open record already uses - the same budget, the
// same ladder, the same give-up - rather than a second copy of it.
func (d *ResumeDirector) ReconcileCuts(ctx context.Context) {
	if d.runs == nil {
		return
	}
	for _, cut := range d.runs.ResumeOwed() {
		if ctx.Err() != nil {
			return
		}
		conv := cut.Chat
		switch {
		case d.runs.HasOpenRun(conv):
			// A run is live in this conversation again - the reader spoke, or a resume already reopened it.
			// That run owns the conversation now, and the debt it superseded is spent.
			d.runs.ClearResumeOwed(conv)
			continue
		case cut.SessionRef == "":
			// The drain ended the run before the session was ever learned: there is nothing an adapter could
			// be asked to reopen, and that is named rather than left unsaid.
			if err := d.giveUp(ctx, conv, ResumeNoSessionRef); err != nil {
				log.Printf("resume: conversation %q: %v", conv, err)
			}
			d.runs.ClearResumeOwed(conv)
			continue
		case d.adapter == nil:
			if err := d.giveUp(ctx, conv, ResumeAdapterGone); err != nil {
				log.Printf("resume: conversation %q: %v", conv, err)
			}
			d.runs.ClearResumeOwed(conv)
			continue
		case d.runs.BurstSpent(conv):
			if err := d.giveUp(ctx, conv, ResumeSpentBudget); err != nil {
				log.Printf("resume: conversation %q: %v", conv, err)
			}
			d.runs.ClearResumeOwed(conv)
			continue
		case d.inProgress(conv):
			// An answer is on its way to this chat. The centre drives no second agent into it, and the marker
			// stays: this is not the moment the debt is paid.
			continue
		}
		if delay := d.runs.ResumeDelay(conv, d.clock.Now()); delay > 0 {
			d.book(ctx, conv, delay)
			continue
		}
		if err := d.attempt(ctx, conv, cut.SessionRef); err != nil {
			log.Printf("resume: conversation %q: %v", conv, err)
		}
	}
}

// resumeTarget answers which session a conversation should be returned to, from whichever record still
// speaks for it: an open run first, then the marker a drain left behind. It is the one place both readings
// meet, so an appointment cannot wake and find nothing because it looked in only one of them.
func (d *ResumeDirector) resumeTarget(conv contract.ConversationID) (string, bool) {
	if run, open := d.runs.OpenRunFor(conv); open && run.SessionRef != "" {
		return run.SessionRef, true
	}
	for _, cut := range d.runs.ResumeOwed() {
		if cut.Chat == conv && cut.SessionRef != "" {
			return cut.SessionRef, true
		}
	}
	return "", false
}

// attempt charges one attempt before making it, so a process that dies during the attempt is already
// counted by the process that starts next, and records the continued run as unfinished before it is
// attempted: a continued run that dies too leaves something for a later start to reconcile, and one
// that finishes settles its own record.
//
// An attempt the adapter accepted is not made again: the continued run is the signal, and no second
// agent is driven into a chat where one is already working in front of it. Only a refusal is tried
// again, on the wait the budget named.
func (d *ResumeDirector) attempt(ctx context.Context, conv contract.ConversationID, sessionRef string) error {
	now := d.clock.Now()
	d.runs.ChargeResume(conv, now)
	d.runs.OpenRun(conv, sessionRef, now)

	// Dir stays empty on purpose: the directory a session runs in is the adapter's own binding, and
	// naming it here would be the centre reaching into how an adapter keeps a conversation running.
	d.durable()

	req := agent.ResumeRequest{
		Conversation: conv,
		Session:      agent.SessionRef(sessionRef),
		LastDelivery: d.deliveries.Last(conv),
	}
	log.Printf("resume: conversation %q returned to its session (attempt %d)", conv, d.runs.ResumeAttempts(conv))
	if err := d.adapter.ResumeRun(ctx, req); err != nil {
		// A refusal the centre means to try again is not a give-up, and the conversation hears
		// nothing about it: a continued run is still on its way.
		log.Printf("resume: conversation %q could not be returned to its session: %v", conv, err)
		if !d.runs.HasOpenRun(conv) {
			return nil
		}
		if d.runs.BurstSpent(conv) {
			return d.giveUp(ctx, conv, ResumeSpentBudget)
		}
		d.book(ctx, conv, d.runs.ResumeDelay(conv, d.clock.Now()))
	}
	return nil
}

// book takes the appointment the ladder named, and holds it until it wakes. One conversation holds
// one appointment: a new booking replaces the one it replaces instead of stacking a second attempt
// on the same budget.
func (d *ResumeDirector) book(ctx context.Context, conv contract.ConversationID, delay time.Duration) {
	if delay < 0 {
		delay = 0
	}
	d.mu.Lock()
	if cancel := d.pending[conv]; cancel != nil {
		cancel()
		delete(d.pending, conv)
	}
	d.pending[conv] = d.clock.AfterFunc(delay, func() { d.wake(ctx, conv) })
	d.mu.Unlock()
	log.Printf("resume: conversation %q next attempt booked in %v", conv, delay)
}

// wake is what an appointment does when it comes: it forgets itself, checks that this conversation is
// still unfinished and still waiting for nothing to be delivered, and then either makes the attempt,
// books the wait that has not passed, or gives up.
func (d *ResumeDirector) wake(ctx context.Context, conv contract.ConversationID) {
	d.mu.Lock()
	delete(d.pending, conv)
	d.mu.Unlock()

	if ctx.Err() != nil {
		return
	}
	if !d.runs.HasOpenRun(conv) && !d.runs.IsResumeOwed(conv) {
		// The run settled, or this conversation was given up on while the appointment was waiting.
		return
	}
	if d.inProgress(conv) {
		return
	}
	if d.runs.BurstSpent(conv) {
		if err := d.giveUp(ctx, conv, ResumeSpentBudget); err != nil {
			log.Printf("resume: conversation %q: %v", conv, err)
		}
		return
	}
	if !d.runs.ResumeAllowed(conv, d.clock.Now()) {
		// A timer that woke before its wait was over re-arms itself: a planned attempt is an
		// appointment the centre keeps, not one it drops.
		d.book(ctx, conv, d.runs.ResumeDelay(conv, d.clock.Now()))
		return
	}
	ref, ok := d.resumeTarget(conv)
	if !ok {
		return
	}
	if err := d.attempt(ctx, conv, ref); err != nil {
		log.Printf("resume: conversation %q: %v", conv, err)
	}
}

// giveUp closes the record, writes the reason into the centre's own ledger, drops any appointment
// booked for this conversation, and only then asks the interface layer to say it. That order is the
// half of 6.2 a chat that cannot be reached needs: the record is stopped before anyone is told, so a
// failed notice cannot leave a conversation open for the next start to reopen quietly.
func (d *ResumeDirector) giveUp(ctx context.Context, conv contract.ConversationID, code ResumeCode) error {
	now := d.clock.Now()
	cause := ResumeCause{
		Code:     code,
		Reason:   code.reason(),
		Attempts: d.runs.ResumeAttempts(conv),
		SpentAt:  now,
	}
	d.runs.Abandon(conv, cause.Reason, now)
	d.cancel(conv)
	d.durable()
	log.Printf("resume: conversation %q run abandoned: %s", conv, cause.Reason)

	if d.chat == nil {
		return nil
	}
	if err := d.chat.AnnounceResumeGiveUp(ctx, conv, cause); err != nil {
		return err
	}
	return nil
}

// CancelPending drops every appointment this director booked, and reports how many stood. It is the
// centre's side of the drain (6.4): an appointment that is not cancelled is a second agent being
// driven into a chat after the process asked to stop, so the drain stops them by name.
func (d *ResumeDirector) CancelPending() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	count := len(d.pending)
	for conv, cancel := range d.pending {
		cancel()
		delete(d.pending, conv)
	}
	return count
}

// cancel drops the appointment booked for one conversation, if one stands.
func (d *ResumeDirector) cancel(conv contract.ConversationID) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if cancel := d.pending[conv]; cancel != nil {
		cancel()
		delete(d.pending, conv)
	}
}

// inProgress is the centre reading its own delivery windows: an answer for this conversation is being
// written right now.
func (d *ResumeDirector) inProgress(conv contract.ConversationID) bool {
	return d.windows != nil && d.windows.InProgress(conv)
}
