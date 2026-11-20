package manager

import (
	"context"
	"log"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// defaultHandoffWindow is how long an act of ending one host and raising another stands against the next order.
// A run may order its successor, and the successor may order another: the chain is legal work, and what bounds it
// is the rate, not the permission. PIBOT_HANDOFF_WINDOW_MS replaces this number for a running centre, and a test
// states the window directly rather than sitting through it - the reason agentWait and cutWait are fields too.
const defaultHandoffWindow = 15 * time.Minute

// SetHandoffWindow states the window this centre bounds a chain of orders with.
func (m *Manager) SetHandoffWindow(window time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.handoffWindow = window
}

func (m *Manager) handoffWindowBound() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handoffWindow > 0 {
		return m.handoffWindow
	}
	return defaultHandoffWindow
}

// driveSessionHandoff is the centre action on the order one run placed for its own next session (row 4.2 of
// bridge-doors-and-session-handoff), stated with the window this centre bounds the chain with and the clock it
// measures against. It is the consumer of the read row 4.1 put on agent.SessionRecords: the centre asks a record
// whether its run ordered a successor, and when it did, the conversation is moved to a process that does not
// exist yet.
//
// The shape is the one the accepted self-restart ask already established - end this conversation host with one
// signal and raise a fresh process - and the cause is not the marker beside the record but the entry the agent
// side wrote into its own record. One thing differs on purpose: the session the conversation ends up bound to is
// read from the fresh host after it is raised. The order stands in the record of the session being ended, so a
// binding left naming that record would let a later attach put the next process back onto the conversation that
// just ordered its own successor.
func (m *Manager) driveSessionHandoff(chatID int64) {
	m.handOffOrder(chatID, m.handoffWindowBound(), time.Now())
}

// handOffOrder is the act, with both of its bounds spoken as arguments: the window a chain of orders stands
// under, and the moment the act is measured at. A bound the centre only reads off the clock is a bound a test
// has to sleep through; here a test moves the clock.
func (m *Manager) handOffOrder(chatID int64, window time.Duration, now time.Time) bool {
	dir := m.LastDir(chatID)
	ordering := m.LastSession(chatID)
	if dir == "" || ordering == "" {
		return false
	}
	conv := contract.ConversationIDFromInt64(chatID)
	ctx, cancel := context.WithTimeout(context.Background(), driveNoticeTimeout)
	order, held, err := m.recordReading().HandoffOrder(ctx, agent.SessionRef(ordering))
	cancel()
	if err != nil {
		log.Printf("pibot: session hand-off chat=%d: the order could not be read from %s: %v", chatID, ordering, err)
		return false
	}
	if !held || !order.Ordered {
		return false
	}

	// One order ends one host (row 4.4). The fact is kept with the conversation rather than in a cache file of
	// its own: it is keyed by the identity the record entry carries, and a bridge restart hands the conversation -
	// and with it the orders it already answered - over. An entry naming no id is keyed by the record and the
	// moment the order says it was written, which is the closest the record allows and is said out loud.
	key := order.EntryID
	if key == "" {
		key = ordering + "@" + time.UnixMilli(order.AtMs).Format(time.RFC3339Nano)
		log.Printf("pibot: session hand-off chat=%d: the order in %s names no entry id, so it is keyed by its record and its moment", chatID, ordering)
	}
	m.stateMu.Lock()
	state := m.bindings.Ensure(chatID)
	spent, spentBefore := state.SpentHandoff(key)
	latest, hasLatest := state.LatestHandoffSpent()
	m.stateMu.Unlock()
	if spentBefore {
		log.Printf("pibot: session hand-off chat=%d: the order of this entry was answered already, at %s, and the process now serving this conversation was raised by that act: one accepted order ends one host, however many times the same entry is read", chatID, spent.Format(time.RFC3339))
		return false
	}

	// A chain of orders is the same work arriving again, so it is bounded by rate rather than refused by kind:
	// an order read while the previous act still stands inside the window is refused, and the refusal names the
	// window, the age of the act it stands inside, and the control the reader has - the unit manager word
	// selfWakeUnitNames already answers, not a command spelled here.
	if window > 0 && hasLatest && now.Sub(latest) < window {
		unit, control := selfWakeUnitNames()
		age := now.Sub(latest)
		log.Printf("pibot: session hand-off chat=%d: the order read from %s stands inside the %s window opened by the act of %s, %s ago, so the chain is stopped; the next order is answered once that window has passed, or now, through %s (%s)",
			chatID, ordering, window, latest.Format(time.RFC3339), age.Round(time.Second), control, unit)
		// The refusal is a fact the reader is told at the conversation door, with the age it stands inside carried
		// as a number rather than as a sentence this centre chose (row 5.1).
		m.EmitAgentReport(conv, &contract.Block{Kind: contract.BlockReport,
			Report: contract.ReportInfo{Kind: contract.ReportSessionHandoffRefused, Elapsed: age}}, "")
		return false
	}

	log.Printf("pibot: session hand-off chat=%d: the run that ended ordered its own successor in %s, so this conversation host is ended with one signal and a fresh process is raised", chatID, ordering)
	// The act travels on a context of its own, for the reason driveSelfWake spells out: a helper context cancelled
	// by the caller would end the hand-off the way the live journal recorded a session dying.
	if err := m.harness.Revive(context.Background(), conv); err != nil {
		log.Printf("pibot: session hand-off chat=%d: the fresh process refused to start: %v - the conversation stays on %s and the order stands for the next drive", chatID, err, ordering)
		return false
	}
	// The host was ended and another raised: the order is answered from this moment, whatever the prompt does next.
	m.stateMu.Lock()
	m.bindings.Ensure(chatID).NoteHandoffSpent(key, now)
	m.persistLocked()
	m.stateMu.Unlock()

	// Row 1.1 of a-hand-off-successor-opens-its-own-session-record: the fresh host is asked for a record of its
	// own, with the ordering record named as its parent, before the ordered prompt reaches it.
	m.askFreshSessionRecord(chatID, conv, ordering)

	// The fresh host is asked what session it works in only after it stands, and what it answers is what
	// the reader is told: the successor may open a record of its own or go on reading the one that carried
	// the order, and the centre measured the difference on 2026-11-20 rather than assumed it (row 2.4).
	m.captureSession(context.Background(), chatID)
	successor := m.LastSession(chatID)
	kind := handoffSuccessorKind(successor, ordering)

	if err := m.sendPromptPath(context.Background(), chatID, dir, agent.Prompt{
		Text:    order.Command,
		Purpose: agent.PurposeStartNextSession,
		// The reason the frame names is the session the order stands in: the fresh process is told where its first
		// instruction came from, and the ordering reason itself stays in that record.
		Reason: ordering,
	}); err != nil {
		log.Printf("pibot: session hand-off chat=%d: the fresh process is up but the ordered command did not reach it: %v", chatID, err)
		return false
	}
	log.Printf("pibot: session hand-off chat=%d: the ordered command was handed to the fresh process", chatID)
	if kind == contract.ReportSessionHandoffContinued {
		// The fact the machine produced live at 14:34:50Z on 2026-11-20: a fresh process reading the same
		// transcript that ordered its own successor. Said plainly, because the reader decides from it whether
		// the separation he ordered actually happened.
		log.Printf("pibot: session hand-off chat=%d: the successor works in the same record that ordered it: %s", chatID, successor)
		m.EmitAgentReport(conv, &contract.Block{Kind: contract.BlockReport,
			Report: contract.ReportInfo{Kind: contract.ReportSessionHandoffContinued, Detail: successor}}, "")
	} else {
		log.Printf("pibot: session hand-off chat=%d: the successor works in %s rather than in the record that ordered it (%s)", chatID, successor, ordering)
		m.EmitAgentReport(conv, &contract.Block{Kind: contract.BlockReport,
			Report: contract.ReportInfo{Kind: contract.ReportSessionHandoffOpened, Detail: successor}}, "")
	}
	return true
}

// handoffSuccessorKind is the decision the reader is told about: the record the successor works in is
// the one that carried the order, or another one. The centre measured both shapes on 2026-11-20, and the
// two facts get two sentences rather than one promise (row 2.4 of the-self-restart-wake-up-opens-its-session).
func handoffSuccessorKind(successor string, ordering string) contract.ReportKind {
	if successor == ordering {
		return contract.ReportSessionHandoffContinued
	}
	return contract.ReportSessionHandoffOpened
}

// orderingDir is the project directory the fresh process of this conversation is raised in - the same
// one the ordered prompt is delivered to. It is read here rather than passed so the ask and the prompt
// cannot land on different processes.
func orderingDir(m *Manager, chatID int64) string {
	return m.LastDir(chatID)
}

// askFreshSessionRecord asks the harness of this conversation to open a session of its own, naming the
// record that ordered the hand-off as the parent - the equivalent of the reader typing /new, asked on the
// session's behalf. A harness that answers no such ask, or refuses it, is named in the journal rather than
// guessed at: the successor then keeps the record it stands on, and the reading below reports which of the
// two happened.
func (m *Manager) askFreshSessionRecord(chatID int64, conv contract.ConversationID, ordering string) {
	opener, ok := m.harness.(agent.FreshSessionOpener)
	if !ok {
		log.Printf("pibot: session hand-off chat=%d: this harness answers no ask for a session of its own, so the successor may go on reading %s", chatID, ordering)
		return
	}
	if _, err := m.GetSession(context.Background(), chatID, orderingDir(m, chatID)); err != nil {
		log.Printf("pibot: session hand-off chat=%d: no process could be raised to be asked: %v - the successor keeps the record it stands on", chatID, err)
		return
	}
	if err := opener.OpenFreshSession(context.Background(), conv, ordering); err != nil {
		log.Printf("pibot: session hand-off chat=%d: the fresh process refused to open a session of its own: %v - the successor keeps the record it stands on", chatID, err)
		return
	}
	log.Printf("pibot: session hand-off chat=%d: the fresh process was asked for a session of its own, with %s named as its parent", chatID, ordering)
}

// handOffStandingOrder is the wake-up half of row 4.5 of bridge-doors-and-session-handoff: an order the agent side
// wrote into its own record stands there after the bridge that saw it died, and the centre that comes after reads the
// record before any memory of its own - the way oweFromTheWakeFile reads a self-restart debt from its file rather than
// from a field of the process that owed it. The spend of row 4.4 travelled with the chat record, so the entry an
// earlier bridge answered is spent for this one too: a wake-up reads the order once and does not open a second session
// for it.
func (m *Manager) handOffStandingOrder(chatID int64) bool {
	// A centre never handed a reading of the agent records has nothing to ask. It stays silent: every remembered
	// session wakes through this path, and a refusal spoken per chat would put the wiring gap ahead of the fact it
	// stands for - the refusal itself is said where a centre really reaches the records and cannot read them.
	m.mu.Lock()
	unwired := m.records == nil
	m.mu.Unlock()
	if unwired {
		return false
	}
	return m.handOffOrder(chatID, m.handoffWindowBound(), time.Now())
}
