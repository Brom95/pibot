package manager

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"sync"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// This file is the centre's shutdown: the window a drain is given, the order it spends that window
// in, and the restart request that waits behind the record it was asked during.
//
// The order is the whole design of a drain, and it is short:
//
//	give the run in flight its grace;
//	if it is still in flight, ask the agent adapter to end that turn, and then wait for the answer
//	that request unblocked - the delivery and the run record the run still owes;
//	only a run that outlived the window is given up on, and it is given up on out loud.
//
// Two things about that order are load-bearing and were learned live rather than derived (tasks.md
// 6.4 records the log entry): a run blocked inside the command that asked for the restart will
// never end on its own - the run waits for the process to leave while the drain waits for the run -
// so the request to end its turn is what breaks the deadlock; and a process that leaves before that
// run's answer is delivered leaves a chat with no outcome line and a ledger with a run nobody
// closed. The grace is first because an answer that is nearly finished should be delivered whole.
//
// What stays on the other side of each seam is deliberate. The centre decides *that* a run is cut
// and *when*; the interface layer decides the sentence the chat reads, including the one that run's
// own outcome line carries. The centre asks the machinery behind the conversation to end a turn through
// the one ability it needs (TurnCutter), and a centre that was given no cutter says so in its log and
// still delivers and announces.

// DrainWindow is the patience a drain is given, and it is supplied by whatever composes the daemon:
// a centre that decided its own shutdown window would be a centre that could not be operated.
//
// Total bounds the whole drain. Grace is the slice of it spent waiting for an answer that is nearly
// finished before anything is asked of the agent. A grace longer than a third of the window is a
// contradiction - it would leave the delivery that follows the request no window at all - so it is
// cut rather than honoured.
// Cut is how long the centre may still be waiting on the request to end a turn when it decides whether
// to keep standing. It is in the window because it is a bound with a verdict at the end of it: give up
// before it is spent and the drain races its own mechanism, closing a chat whose cut was still live.
// Delivery is how long an answer is promised to reach its own chat after the centre asked the agent to
// end its turn. It is what separates a run that is finishing from a run that will not end: a run whose
// record is still open once its delivery wait is spent is the one the drain gives up on, while an answer
// the delivering layer says is in the water keeps the rest of the window.
type DrainWindow struct {
	Total    time.Duration
	Grace    time.Duration
	Cut      time.Duration
	Delivery time.Duration
}

const (
	// DefaultDrainTotal is how long a drain may take altogether. A run that is doing real work
	// deserves more than a second, and a daemon that refuses to come back up for that long is not
	// operable. It is the ceiling for an answer already in the water - the point where a run that will
	// not end stops being worth standing still for is the give-up below, two minutes after the ask at
	// most, and `emergency-stop-for-runs` measured what a window that spent all of it cost.
	DefaultDrainTotal = 2 * time.Minute
	// DefaultDrainGrace is how long a run in flight is left alone before its turn is asked to end.
	// It is a grace for an answer nearly finished, not a share of the budget.
	DefaultDrainGrace = 15 * time.Second
	// DefaultDrainCut is how long the centre lets the request to end a turn run before it counts the
	// run as uncuttable. It is the same number the layer that performs the cut waits by
	// (`pi.DefaultCutWait`), and a guard in internal/app refuses the day the two drift apart: a drain
	// that gives up on a run while that run's cut is still inside its own bound is racing itself.
	DefaultDrainCut = 30 * time.Second
	// DefaultDrainDelivery is how long an answer gets to reach its own chat after its turn was ended.
	// It is the wait that decides when a run that will not end stops being worth standing still for:
	// measured live, a drain that waits its whole window on such a run wastes minutes on the very run
	// whose own command asked for the restart.
	DefaultDrainDelivery = 30 * time.Second
)

// withDefaults resolves a window that was left half-filled into a complete one, and caps the grace.
func (w DrainWindow) withDefaults() DrainWindow {
	if w.Total <= 0 {
		w.Total = DefaultDrainTotal
	}
	if w.Grace <= 0 {
		w.Grace = DefaultDrainGrace
	}
	if capped := w.Total / 3; w.Grace > capped {
		w.Grace = capped
	}
	if w.Cut <= 0 {
		w.Cut = DefaultDrainCut
	}
	if w.Delivery <= 0 {
		w.Delivery = DefaultDrainDelivery
	}
	// A grace, a cut and a delivery wait that together outrun the window are the same contradiction as a
	// grace longer than the window: the window is the promise made to the reader, so the waits inside it
	// are fitted into it rather than added onto it. The order the fitting goes in is not arbitrary. The
	// grace belongs to an answer that is nearly finished and is capped above, not here. The delivery is a
	// wait a caller states about a particular answer, so it keeps its length while it fits inside what the
	// grace leaves. The cut is the number this package guesses on a stranger's behalf, so it takes the
	// room that is left over. Only when even the stated pair cannot fit does the delivery give way - and
	// then it still keeps whatever the cut leaves it.
	if room := w.Total - w.Grace; w.Cut+w.Delivery > room {
		if fits := room - w.Delivery; fits >= 0 && w.Cut > fits {
			w.Cut = fits
		} else if w.Cut > room {
			w.Cut = room
		}
		if w.Cut+w.Delivery > room {
			if w.Delivery = room - w.Cut; w.Delivery < 0 {
				w.Delivery = 0
			}
		}
	}
	return w
}

// TurnCutter is the one ability a drain asks of the machinery behind a conversation: end the turn it
// is working on, and wait until that conversation is idle.
//
// It is agent.RunDriver.Abort cut out on its own. A centre that only needs to end a turn has no
// business holding the whole run-driving port - it would be a centre able to start runs it was never
// given the job of starting - and a centre that declares only what it asks can be handed any
// implementation of it, including a transitional seam that offers nothing else. In the final shape the
// composition root hands the centre the adapter's own agent.RunDriver, and that value satisfies this
// seam unchanged.
type TurnCutter interface {
	Abort(ctx context.Context, conv contract.ConversationID) error
}

// DrainChat is the interface half of a drain, and it is the half that decides wording.
//
// The centre names a conversation and a fact - this run is the one being cut, this answer is the one
// being given up on - and this seam decides what the chat sees: how the run's own outcome line names
// the restart, and what is delivered before the one line that says the answer was cut short.
type DrainChat interface {
	// RunAboutToBeCut says the drain has decided to end this conversation's turn. It is called
	// before the adapter is asked, because the run that is about to be cut is the one whose outcome
	// line has to carry the restart rather than an unexplained interruption.
	RunAboutToBeCut(conv contract.ConversationID)

	// AbandonDelivery is the last resort, reached only when a run outlived the window: deliver what
	// that run already wrote, then say in one line that the restart cut it short. waited is the
	// window the centre actually spent, so the line can name it instead of guessing.
	AbandonDelivery(ctx context.Context, conv contract.ConversationID, waited time.Duration) error
}

// RestartOutcome is what a restart request got, and every value maps onto one thing a chat can be
// told. A centre that returned only an error could not distinguish "ask again later" from "nothing
// can do it", and those are different sentences.
type RestartOutcome int

const (
	// RestartIssued: nothing was in flight, the door answered, the reader's daemon is coming back up.
	RestartIssued RestartOutcome = iota
	// RestartHeld: a run is in flight, its answer goes out first, and the request waits behind its
	// record.
	RestartHeld
	// RestartAlreadyPending: one request is already held, so this one is collapsed into it rather
	// than queued - two rebuilds in one window is one rebuild too many.
	RestartAlreadyPending
	// RestartDuringShutdown: the process is already draining, so nothing is being queued for a
	// process that is leaving.
	RestartDuringShutdown
	// RestartRefused: nothing was wired to perform it, or the door answered no. The error carries
	// what was said.
	RestartRefused
	// RestartNothingPending: a settle point was reported and no request was waiting for it.
	// It is a value rather than an untyped zero because an interface layer switches on these outcomes
	// and a zero it cannot name is a zero it will guess at.
	RestartNothingPending
)

func (o RestartOutcome) String() string {
	switch o {
	case RestartIssued:
		return "issued"
	case RestartHeld:
		return "held"
	case RestartAlreadyPending:
		return "already underway"
	case RestartDuringShutdown:
		return "shutdown underway"
	case RestartRefused:
		return "refused"
	case RestartNothingPending:
		return "nothing pending"
	}
	return fmt.Sprintf("unknown outcome %d", int(o))
}

// ErrNoRestartDoor reports that a restart was asked for and no door is wired to perform it. It is
// named so an interface layer can report that nothing was issued instead of implying something was.
var ErrNoRestartDoor = errors.New("no restart door is wired")

// RunRecords is the reading a drain keeps of the run ledger, and the one act it performs there.
//
// It reads which conversations are still owed a future, and it releases a conversation it gave up on,
// because an open record is not a memory of what happened: `Load()` restores it, so a record left open is
// a wait the next process inherits. Measured on 2026-11-07, a restart stood still 75s on a record stamped
// `18:44:28` while the run it was cutting belonged to `19:56:52` - over an hour older than the run, and
// released by nothing. Both the in-memory registry and the durable store answer this, and the drain is
// handed the store: a release kept only in the memory of the process that decided it dies with it (row
// 12.13).
type RunRecords interface {
	OpenRuns() []OpenRun
	Abandon(conv contract.ConversationID, reason string, at time.Time)
}

// Drain holds the shutdown state machine and the restart request that waits inside it.
//
// A Drain is usable exactly as declared: with no resume director it drains, with no agent driver it
// waits and then announces, with no restart door it reports that it cannot restart instead of
// stopping a process it does not own. None of those is a degraded corner hidden behind a default:
// each is the capability-absence case the design says an adapter may be narrower in, and each is
// tested as itself.
type Drain struct {
	runs    RunRecords
	windows *DeliveryWindows
	chat    DrainChat
	window  DrainWindow
	driver  TurnCutter
	door    agent.RestartDoor
	resume  *ResumeDirector
	clock   Clock
	// pollEvery is how a drain notices that a run settled. It is a wait interval, not a rule, and a
	// composition root that wants a coarser one can set it.
	pollEvery time.Duration

	mu        sync.Mutex
	draining  bool
	held      bool
	heldConv  contract.ConversationID
	heldCause contract.StopCause
	cutOnce   map[contract.ConversationID]bool
	// givenUp is the drain's own record of which conversations it stopped waiting for and already told.
	// It exists so a conversation is given up on once: a drain that abandoned one and kept counting it as
	// unsettled would keep standing still after it had already said the answer was cut short.
	givenUp map[contract.ConversationID]bool
	// beganAt is when this drain was asked to start, which is what the interface half is told it waited.
	beganAt time.Time
	begun   bool

	// issuedWaitable is what was unsettled at the instant this centre asked its door for a restart, and
	// waitScope is that snapshot as the drain that follows inherits it. 6.9 is the reason both exist: the
	// live journal shows a restart issued "with nothing in flight" and a drain that then spent its whole
	// window on a record which appeared only because of that issue - the delivery of the announcement of
	// the restart itself. A drain that waits for its own announcement is waiting on a wait it made, so a
	// record that appears after the issue is not this drain's to wait for: it stays open for the process
	// that starts next, which is exactly what the durable run record and the resume path are for.
	issuedWaitable map[contract.ConversationID]bool
	waitScope      map[contract.ConversationID]bool
}

// NewDrain builds the centre's drain over the records it reads and releases, the windows the delivering
// layer states, the interface half it speaks to, and the window the composition root supplies. driver and
// door may be nil: they are capabilities, and their absence is reported rather than papered over.
func NewDrain(runs RunRecords, windows *DeliveryWindows, chat DrainChat, window DrainWindow, driver TurnCutter, door agent.RestartDoor) *Drain {
	return &Drain{
		runs:      runs,
		windows:   windows,
		chat:      chat,
		window:    window.withDefaults(),
		driver:    driver,
		door:      door,
		clock:     SystemClock{},
		pollEvery: 25 * time.Millisecond,
		cutOnce:   map[contract.ConversationID]bool{},
		givenUp:   map[contract.ConversationID]bool{},
	}
}

// SetResumeDirector ties the drain to the director that books resume waits. A booked appointment is
// a timer that drives a new run into a conversation, and a process on its way out must not leave one
// standing: the drain cancels what is pending when it begins.
func (d *Drain) SetResumeDirector(director *ResumeDirector) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.resume = director
}

// SetClock replaces the clock a drain measures its window with. Tests use it; a deployment does not.
func (d *Drain) SetClock(c Clock) {
	if c == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.clock = c
}

// Window reports the window this drain will actually spend, defaults resolved and grace capped.
func (d *Drain) Window() DrainWindow { return d.window }

// Begin marks the shutdown as requested: the layer that fetches updates stops, and any resume wait
// the centre booked is cancelled. It does not wait for anything itself - the waiting is Finish.
func (d *Drain) Begin() {
	d.mu.Lock()
	d.draining = true
	if !d.begun {
		d.begun = true
		d.beganAt = d.nowLocked()
	}
	resume := d.resume
	pending := false
	if resume != nil {
		pending = true
	}
	d.mu.Unlock()
	if !pending {
		return
	}
	if n := resume.CancelPending(); n > 0 {
		log.Printf("pibot: drain: cancelled %d booked resume wait(s)", n)
	}
}

// Draining reports whether a drain has been requested. An interface layer uses it to answer a
// restart request with the truth about the process it is in.
func (d *Drain) Draining() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.draining
}

// Unsettled counts the conversations a drain may not walk away from: a run whose end was never
// recorded, or an answer the delivering layer has said is in the water - or both, which is the
// stretch where a run has reported its end and is still delivering and recording it.
func (d *Drain) Unsettled() int { return len(d.unsettledChats()) }

// Elapsed is how long this drain has been spending since it was asked to begin, which is the number the
// interface half needs to name in the line it sends. A drain that announced "waited 4m0s" when it gave up
// at 45s would be a drain that lies about itself.
func (d *Drain) Elapsed() time.Duration {
	d.mu.Lock()
	start, begun := d.beganAt, d.begun
	d.mu.Unlock()
	if !begun {
		return 0
	}
	if elapsed := d.now().Sub(start); elapsed > 0 {
		return elapsed
	}
	return 0
}

// nowLocked reads the clock with the drain's lock already held, for the moments a drain records about
// itself while it is already inside its own lock.
func (d *Drain) nowLocked() time.Time {
	if d.clock == nil {
		return time.Now()
	}
	return d.clock.Now()
}

// unsettledChats reads the two facts the centre owns and unions them. It reads them rather than
// keeping a counter, because a counter a drain increments is a counter a drain can forget to drop,
// and these are the records the rest of the centre decides from anyway.
func (d *Drain) unsettledChats() []contract.ConversationID {
	seen := make(map[contract.ConversationID]bool)
	if d.runs != nil {
		for _, run := range d.runs.OpenRuns() {
			seen[run.Chat] = true
		}
	}
	if d.windows != nil {
		for conv := range d.windows.InProgressChats() {
			seen[conv] = true
		}
	}
	out := make([]contract.ConversationID, 0, len(seen))
	for conv := range seen {
		out = append(out, conv)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// openRunChats are the conversations whose run record is still open: the run has not reported its end.
// This is the reading that separates the two things a drain must not confuse — a run that will not end,
// and an answer that is still being delivered after its run ended. Only the first is given up on.
func (d *Drain) openRunChats() []contract.ConversationID {
	if d.runs == nil {
		return nil
	}
	seen := make(map[contract.ConversationID]bool)
	for _, run := range d.runs.OpenRuns() {
		seen[run.Chat] = true
	}
	out := make([]contract.ConversationID, 0, len(seen))
	for conv := range seen {
		out = append(out, conv)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// runRecordsStillOpen are the conversations whose run has not reported its end, minus the ones this
// drain already gave up on and told. It is the reading the give-up is decided from: a run still working
// is a run that will not end, while an answer that only owes its delivery is not.
func (d *Drain) runRecordsStillOpen() []contract.ConversationID {
	open := d.openRunChats()
	d.mu.Lock()
	defer d.mu.Unlock()
	kept := make([]contract.ConversationID, 0, len(open))
	for _, conv := range open {
		if d.givenUp[conv] {
			continue
		}
		kept = append(kept, conv)
	}
	return kept
}

// noteRestartIssued records that the centre itself issued a restart, together with what was unsettled
// at that instant. The snapshot is the whole decision: it is taken before the door was asked, so nothing
// that the issuing itself put on the records can be inside it.
func (d *Drain) noteRestartIssued(waitable []contract.ConversationID) {
	scope := make(map[contract.ConversationID]bool, len(waitable))
	for _, conv := range waitable {
		scope[conv] = true
	}
	d.mu.Lock()
	d.issuedWaitable = scope
	d.mu.Unlock()
}

// inScope keeps the conversations this drain is allowed to wait for. With no scope recorded the reading
// is the plain one, which is what a drain begun by a shutdown signal from outside gets.
func (d *Drain) inScope(convs []contract.ConversationID) []contract.ConversationID {
	d.mu.Lock()
	scope := d.waitScope
	d.mu.Unlock()
	if scope == nil {
		return convs
	}
	out := make([]contract.ConversationID, 0, len(convs))
	for _, conv := range convs {
		if scope[conv] {
			out = append(out, conv)
		}
	}
	return out
}

// worthWaitingFor is what unsettledChats becomes once the drain has given up on a conversation and told
// its chat so: giving up is the drain stopping its own wait, and a record the drain already announced as
// cut must not keep the process standing still for it. The scope a drain took from its own restart is
// applied here too, so a record that appeared after the issuing is neither waited for nor given up on -
// closing it here would be what stops the next process from resuming it.
func (d *Drain) worthWaitingFor() []contract.ConversationID {
	all := d.unsettledChats()
	d.mu.Lock()
	out := make([]contract.ConversationID, 0, len(all))
	for _, conv := range all {
		if d.givenUp[conv] {
			continue
		}
		if d.waitScope != nil && !d.waitScope[conv] {
			continue
		}
		out = append(out, conv)
	}
	d.mu.Unlock()
	return out
}

// started reports whether this drain has been asked to begin, which is what Elapsed measures from.
// A drain that was never begun has no window to have spent, and says so rather than reporting a wait
// it did not take.
func (d *Drain) started() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.begun
}

// Finish spends the drain window in the order a drain has to spend it. It assumes the fetching layer
// has already stopped fetching: updates Telegram had queued for those polls stay unacknowledged, and
// the process that starts next receives them.
//
// It returns once the window has been spent or nothing is left unsettled, and it never returns a
// run unfinished without saying so to that conversation first.
func (d *Drain) Finish(ctx context.Context) error {
	d.mu.Lock()
	d.draining = true
	// The scope is consumed here rather than consulted per poll: a snapshot belongs to the drain that
	// follows the request it describes, and a later drain in the same process is not bound by an earlier
	// request it was not part of.
	d.waitScope = d.issuedWaitable
	d.issuedWaitable = nil
	scope := d.waitScope
	d.mu.Unlock()

	window := d.window
	now := d.now()
	convs := d.unsettledChats()
	if scope != nil {
		convs = d.inScope(convs)
	}
	if len(convs) == 0 {
		log.Printf("pibot: drain: nothing was in flight")
		return nil
	}
	log.Printf("pibot: drain: waiting up to %v for %d run(s) in flight", window.Total, len(convs))

	deadline := now.Add(window.Total)
	// The delivery wait is measured from the start of the drain, not from the moment the adapter was
	// asked: an answer whose turn was ended still has the wait it was promised, and the window is what
	// bounds the whole thing. The give-up point names every wait it sits behind - the grace, the bound
	// the request to end the turn runs inside, and the delivery that ended turn was promised - because
	// giving up before the cut's own bound is spent is the drain racing its own mechanism: it would close
	// a chat whose cut was still live. Standing still therefore costs a run that will not end grace + cut
	// + delivery, and nothing else keeps the rest of the window but an answer in the water.
	giveUpAt := now.Add(window.Grace + window.Cut + window.Delivery)

	// Grace first: an answer that is nearly finished should reach its own delivery.
	d.waitFor(ctx, now.Add(window.Grace))

	if left := d.worthWaitingFor(); len(left) > 0 && d.now().Before(deadline) {
		log.Printf("pibot: drain: %d run(s) still unsettled after the grace, asking the agent adapter to end their turns", len(left))
		d.cutTurns(ctx, left, deadline)
	}

	// A run whose turn was ended still owes its delivery and its record, and that wait is what the
	// window is for. What the wait is *for* decides who gets it: a run whose record is still open once
	// its delivery wait is spent is a run that will not end, and standing still for it is how a process
	// was measured spending its whole window on the very run whose own command asked for the restart.
	d.waitFor(ctx, giveUpAt)
	if d.started() && d.now().Before(deadline) {
		d.giveUpOn(ctx, d.inScope(d.runRecordsStillOpen()), "the run outlived the delivery its ended turn was promised")
	}

	// What is left after a give-up is an answer in the water: a run that reported its end and still owes
	// its delivery and the closing of its record. That keeps the rest of the window, and it is the half
	// the give-up above must never reach.
	d.waitFor(ctx, deadline)

	if left := d.worthWaitingFor(); len(left) > 0 {
		log.Printf("pibot: drain timeout after %v with %d run(s) still unsettled", window.Total, len(left))
		d.giveUpOn(ctx, left, "the drain window closed")
	}
	remaining := len(d.worthWaitingFor())
	if remaining == 0 {
		log.Printf("pibot: drain: finished, the answer being written was delivered")
		return nil
	}
	// A conversation the interface half could not be told about is reported as what it is: a run left
	// standing with nobody to tell, which is the case a drain must not quietly fold into success.
	log.Printf("pibot: drain: %d conversation(s) remain unsettled and were not given up on", remaining)
	return nil
}

// RestartCaveat asks the door what its emergency restart will not do, and hands that answer to the layer that
// reports the restart to a chat. The centre holds no words of its own and no mechanism here: it only carries what
// the door says about itself, which is why this is a type assertion on an optional capability rather than a value
// the centre could invent. A door that says nothing is answered with the empty string, and the chat then hears
// exactly the sentence it would have heard anyway.
func (d *Drain) RestartCaveat() string {
	d.mu.Lock()
	door := d.door
	d.mu.Unlock()
	if caveat, ok := door.(interface{ RestartCaveat() string }); ok {
		return caveat.RestartCaveat()
	}
	return ""
}

// giveUpOn is the drain's decision, carried in the one place it can be made once. The centre names the
// conversations and how long it really waited; the words a chat reads are the interface half's to choose.
func (d *Drain) giveUpOn(ctx context.Context, convs []contract.ConversationID, why string) {
	if len(convs) == 0 {
		return
	}
	waited := d.Elapsed()
	for _, conv := range convs {
		d.mu.Lock()
		if d.givenUp[conv] {
			d.mu.Unlock()
			continue
		}
		d.givenUp[conv] = true
		d.mu.Unlock()
		if d.chat == nil {
			log.Printf("pibot: drain: chat %s was left unsettled and no interface half is wired to tell it (%s)", conv, why)
			continue
		}
		log.Printf("pibot: drain: giving up on chat %s after %v: %s", conv, waited, why)
		if err := d.chat.AbandonDelivery(ctx, conv, waited); err != nil {
			log.Printf("pibot: drain: giving up on chat %s's delivery failed: %v", conv, err)
			// A chat that could not be told keeps its record. The notice is what makes a give-up honest,
			// and a release the reader never saw would leave the run unannounced *and* unreconciled -
			// worse than the wait it removes, which is now the next process's to decide about.
			continue
		}
		// Row 12.13. The record is released with the same sentence the chat was given, so the note the
		// next process finds describes the promise that chat has already been read. The moment is this
		// one, not the one whoever persists it happens to hold: a note stamped after the notice is a
		// note about a different moment.
		if d.runs != nil {
			d.runs.Abandon(conv, why, d.now())
		}
	}
}

// cutTurns asks the agent adapter to end the turn of each conversation named, and tells the
// interface layer first which runs those are.
//
// Each conversation is asked in its own goroutine because the adapter's Abort waits for the
// conversation to become idle: asking one at a time would spend the window on the first run that
// refuses to end. A request to end a turn is not a message to the agent - a steering message reaches
// a run only after the tool calls of its current turn finish, so it could never unblock a run that
// is blocked inside one.
func (d *Drain) cutTurns(ctx context.Context, convs []contract.ConversationID, deadline time.Time) {
	if d.driver == nil {
		log.Printf("pibot: drain: this agent offers no way to end a turn, so the window is left to the runs themselves")
		return
	}
	remaining := deadline.Sub(d.now())
	if remaining <= 0 {
		return
	}
	for _, conv := range convs {
		d.mu.Lock()
		already := d.cutOnce[conv]
		if !already {
			d.cutOnce[conv] = true
		}
		d.mu.Unlock()
		if already {
			continue
		}
		if d.chat != nil {
			d.chat.RunAboutToBeCut(conv)
		}
		go func(conv contract.ConversationID) {
			reqCtx, cancel := context.WithTimeout(ctx, remaining)
			defer cancel()
			if err := d.driver.Abort(reqCtx, conv); err != nil {
				log.Printf("pibot: drain: could not ask the agent to end chat %s's turn: %v", conv, err)
			}
		}(conv)
	}
}

// waitFor waits until nothing is unsettled or until, whichever comes first. It polls the records
// rather than being told, because settling is finished by other goroutines and a drain that was
// notified would be a drain with a second protocol nobody declared.
func (d *Drain) waitFor(ctx context.Context, until time.Time) {
	every := d.pollEvery
	if every <= 0 {
		every = 25 * time.Millisecond
	}
	for len(d.worthWaitingFor()) > 0 && d.now().Before(until) {
		if ctx.Err() != nil {
			return
		}
		time.Sleep(every)
	}
}

func (d *Drain) now() time.Time {
	d.mu.Lock()
	c := d.clock
	d.mu.Unlock()
	if c == nil {
		return time.Now()
	}
	return c.Now()
}

// RequestRestart records a request to bring this daemon back up on the code it now has, and answers
// with what the interface layer should tell the chat that asked.
//
// The serialization is the point: a request made while a run is in flight is held, and it is issued
// only once that conversation's run has its record closed (see RunSettled). The drain window is never
// how a restart gets issued - the drain is the last resort for a run that will not settle, not the
// route an ordinary request takes.
func (d *Drain) RequestRestart(ctx context.Context, conv contract.ConversationID, cause contract.StopCause) (RestartOutcome, error) {
	d.mu.Lock()
	if d.draining {
		d.mu.Unlock()
		return RestartDuringShutdown, nil
	}
	if d.held {
		d.mu.Unlock()
		return RestartAlreadyPending, nil
	}
	door := d.door
	d.mu.Unlock()

	if door == nil {
		return RestartRefused, ErrNoRestartDoor
	}
	if d.Unsettled() > 0 {
		d.mu.Lock()
		d.held = true
		d.heldConv = conv
		d.heldCause = cause
		d.mu.Unlock()
		log.Printf("pibot: restart held: its answer is delivered and its run recorded first")
		return RestartHeld, nil
	}
	// The snapshot is taken before the door is asked, not after: what the drain may wait for is decided
	// by what was unsettled at this instant, and a record that appears because the restart is on its way
	// is outside it.
	waitable := d.unsettledChats()
	log.Printf("pibot: restart requested with nothing in flight")
	if err := door.RequestRestart(ctx, cause); err != nil {
		return RestartRefused, err
	}
	d.noteRestartIssued(waitable)
	return RestartIssued, nil
}

// RequestReboot is the emergency twin of RequestRestart, and the difference between them is what a
// reader in front of a run that will not end is owed. RequestRestart holds the request behind the record
// of the run in flight and issues it at that run's settle: the right order when an answer is nearly
// finished, and a deadlock when the answer is never going to come — which is the 4 min 18.7 s of
// standing still the reader of 2026-11-06 07:09 measured, with the restart he asked for waiting behind
// the run that could not be ended.
//
// RequestReboot spends none of the drain's patience. In one handling pass it names the conversation
// about to be cut, asks the agent to end its turn, gives up on the record that cut did not close, and
// issues the door. The grace phase and the delivery wait are the states this row replaces — not skipped
// by shortening them, but not entered at all for the conversation the reader named.
//
// A request already held is superseded by this pass rather than collapsed into it, and the door is asked
// once for the pair; see the comment in the body for the 84 s that made that the reading.
//
// Every other conversation keeps the ordinary drain. The reader named his own chat, and an answer that
// is nearly finished in somebody else's is still worth its grace; `waitable` is snapshotted before
// anything is cut, so the drain that follows this restart waits for those runs and not for the one this
// request already announced as cut short.
//
// The order is the mechanism, and it is why this is a centre method rather than the interface layer
// calling three centre methods in a row: a restart issued before the give-up would take the process down
// under a chat whose outcome line had never been delivered, and an interface that owned that order would
// be an interface that had to know the drain's states.
func (d *Drain) RequestReboot(ctx context.Context, conv contract.ConversationID, cause contract.StopCause) (RestartOutcome, error) {
	supersededDrain := false
	d.mu.Lock()
	// A drain already underway is not a reason to refuse the emergency ask (row 6.1). Measured 2026-11-16 that
	// refusal is what the reader met: a leaving had begun, his emergency control was answered with the words
	// "shutdown underway", and the process stood until systemds kill timer spent itself. The emergency ask
	// supersedes that leaving: the same handling pass asks the door, and the patience of the drain is not spent on it.
	if d.draining {
		supersededDrain = true
	}
	// A request already held is not a reason to refuse the emergency ask, and on 2026-11-14 it was the
	// reason the reader's emergency control did nothing: `/restart` at 19:34:00 was held behind his run, his
	// `/reboot` at 19:34:11 was collapsed into it, and the new process appeared only at 19:35:24 — 84 s in
	// which the emergency path added nothing. The two requests do not want the same thing: the held one waits
	// for a run's ending, and the emergency one is a request that the waiting stop. So the emergency ask
	// supersedes whatever is held — the same conversation's held request is escalated into this pass, a
	// different conversation's is consumed without cutting its run — and the pair asks the door once.
	heldWas, heldConv, heldCause := d.held, d.heldConv, d.heldCause
	if heldWas {
		d.held, d.heldConv, d.heldCause = false, "", ""
	}
	door := d.door
	d.mu.Unlock()
	if supersededDrain {
		log.Printf("pibot: the emergency ask supersedes the drain this process is already doing: the door is asked now, and no grace, cut bound or window is spent before it")
	}
	if heldWas {
		if heldConv == conv {
			log.Printf("pibot: the emergency ask escalates the restart held behind this chat (%s): the cut this pass makes is the ending that request was waiting for", heldCause)
		} else {
			log.Printf("pibot: the emergency ask supersedes the restart held behind chat %s (%s): its run keeps the ordinary drain, and one replacement is asked for the pair", heldConv, heldCause)
		}
	}

	if door == nil {
		return RestartRefused, ErrNoRestartDoor
	}

	// The cut and the give-up are separate questions with separate answers, and a sequence the reader
	// gets to try — /stop whose cut was not acknowledged, then /reboot — is exactly where they part: the
	// run is no longer open (it was marked cut), but it is still unsettled, and a reboot that looked only
	// for an open run would leave the drain to spend its patience on the record this request exists to
	// stop waiting for.
	// The emergency path does not ask politely for a cut: that order belongs to the drain, and the rule the
	// reader gave on 2026-11-16 is that this control spends none of it. What it does is close the record - a state
	// write, not a wait - so the process that starts next is not blocked by a run nobody is waiting for any more
	// (decisions 2 and 3). The agent process behind that run goes with the unit control group, which is what
	// makes leaving without a polite cut survivable.
	if len(d.unsettledOf(conv)) > 0 {
		// And the record is given up on at once. Whether the cut landed is not this wait's business: the
		// reader's request is what closed the wait, and the give-up line says so in the chat. Only this
		// conversation: the emergency is the one he named, and another chat's nearly finished answer is
		// still worth its grace.
		d.giveUpOn(ctx, d.inScope([]contract.ConversationID{conv}), "the reader asked for the daemon back now")
	}
	waitable := d.unsettledChats()
	log.Printf("pibot: reboot requested: the record was closed and the service is asked for now - no grace, no cut bound, no window spent")
	// The emergency wants the service back, not a rebuilt binary. A door that can restart without building is
	// asked for exactly that, so a slow or failing build cannot stand between the reader and his daemon. The
	// capability is optional: a door that only knows RequestRestart keeps answering the ordinary way.
	if now, ok := door.(interface {
		RequestRestartNow(context.Context, contract.StopCause) error
	}); ok {
		if err := now.RequestRestartNow(ctx, cause); err != nil {
			return RestartRefused, err
		}
		d.noteRestartIssued(waitable)
		return RestartIssued, nil
	}
	if err := door.RequestRestart(ctx, cause); err != nil {
		return RestartRefused, err
	}
	d.noteRestartIssued(waitable)
	return RestartIssued, nil
}

// holds answers whether a conversation is in a list the centre just read. Small enough not to comment,
// and here rather than in a shared file because it is the only place the drain reads a list back like
// this: every other decision it makes is about the whole list.
func holds(list []contract.ConversationID, conv contract.ConversationID) bool {
	for _, c := range list {
		if c == conv {
			return true
		}
	}
	return false
}

// unsettledOf is one conversation's half of unsettledChats: the records still owed for the chat the
// reader named, open or already marked cut, and already given up on or not — the state a reboot is
// asking about is whether anything is still owed at all.
func (d *Drain) unsettledOf(conv contract.ConversationID) []contract.ConversationID {
	var out []contract.ConversationID
	for _, c := range d.unsettledChats() {
		if c == conv {
			out = append(out, c)
		}
	}
	return out
}

// RunSettled is the settle point: an interface layer that has just finished delivering a run's answer
// and closing its record tells the centre, and the centre issues what it was holding behind that
// record. The request is consumed whether the door answered or refused - a restart that could not be
// issued is reported once, not retried at every settle point.
func (d *Drain) RunSettled(ctx context.Context, conv contract.ConversationID) (RestartOutcome, error) {
	d.mu.Lock()
	if !d.held || d.heldConv != conv {
		// Either no request is waiting, or this settle point belongs to a different conversation. The
		// request waits behind the run it was asked during, not behind whichever run finished first.
		d.mu.Unlock()
		return RestartNothingPending, nil
	}
	for _, other := range d.unsettledChats() {
		if other == d.heldConv {
			d.mu.Unlock()
			return RestartHeld, nil
		}
	}
	held := d.heldConv
	cause := d.heldCause
	d.held = false
	d.heldConv = ""
	d.heldCause = ""
	door := d.door
	d.mu.Unlock()

	if door == nil {
		log.Printf("pibot: restart held for chat %s could not be issued: no restart door is wired", held)
		return RestartRefused, ErrNoRestartDoor
	}
	log.Printf("pibot: restart issued after chat %s's run was recorded", held)
	if err := door.RequestRestart(ctx, cause); err != nil {
		log.Printf("pibot: restart could not be issued: %v", err)
		return RestartRefused, err
	}
	return RestartIssued, nil
}

// HeldRestart reports the request a drain is holding, so an interface layer can tell a chat that
// asked twice that its restart is already underway.
func (d *Drain) HeldRestart() (contract.ConversationID, contract.StopCause, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.held {
		return "", "", false
	}
	return d.heldConv, d.heldCause, true
}
