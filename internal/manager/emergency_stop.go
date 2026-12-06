package manager

import (
	"context"
	"log"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// defaultCutWait is how long the bridge waits for the agent to say the run has ended before it calls
// the cut unacknowledged. It is not a pause someone can fall into: the healthy case is measured in
// milliseconds. Measured on the pi this machine carries (research.md of `emergency-stop-for-runs`,
// case F): a run parked in the agent's own question and released by the cut ends in **6 ms**, a run
// inside a tool call in 10 ms, a run inside the codemode sandbox in 4 ms. Thirty seconds is therefore
// not a patience setting but a verdict: after it the agent was not slow, it is standing in a state
// where pi cannot end the run — and the reader is owed that fact in the notice (row 5), not another
// wait on top of it. It travels in a field for the standing reason (`AGENTS.md`, "No real time in
// tests"): a test writes `Milliseconds(n)` and never sits through this.
const defaultCutWait = AwaitingBound(30 * time.Second)

// DefaultCutWait is that bound spelled for another package. The drain keeps the same number inside its
// give-up arithmetic (`manager.DefaultDrainCut`), because a drain that gives up on a run while the cut
// it asked for is still inside its own bound is racing its own mechanism - and a guard in internal/app
// refuses the day the two numbers drift apart.
const DefaultCutWait = defaultCutWait

// setCutWait is the test seam of that bound, and it belongs to the manager because it is the
// manager, not the adapter, that decides how long this bridge waits for an agent's end of work.
func (m *Manager) setCutWait(b AwaitingBound) { m.cutWait = b }

// cutWaitBound answers for a session assembled without a manager, the same shape as agentWaitBound.
func (m *Manager) cutWaitBound() AwaitingBound {
	if m == nil || m.cutWait == 0 {
		return defaultCutWait
	}
	return m.cutWait
}

// CutOutcome is the shape of RunStopOutcome this bridge reports, spelled in the centre's own words
// because it is the centre that fills it in. The concept itself lives in internal/contract, and its
// values are what reach an interface — the bridge may not hand one interface a type another one is
// forbidden to import. The four values are named here as they are named there, each with the
// measurement this bridge made of it, so the words a reader is shown can be checked against a number.
type CutOutcome = contract.RunStopOutcome

const (
	// CutAcknowledged is the agent having said the session is idle: measured in 4-10 ms on a run that
	// can end, and in 6 ms once the cut released the agent's own question it was parked on.
	CutAcknowledged = contract.RunStopAcknowledged
	// CutUnacknowledged is the cut that went out and answered nothing inside the bound the sender
	// stated: the run the kernel will not end. This is the named fact row 12.2's notice owes, and it is
	// a fact about the run, never about a read that came back late.
	CutUnacknowledged = contract.RunStopUnacknowledged
	// CutNothingInFlight is a chat with no live client of ours: the bridge had nothing to cut, and the
	// honest answer to the reader is that his stop cut nothing.
	CutNothingInFlight = contract.RunStopNothingInFlight
	// CutRefused is the agent answering the cut by saying no. Its own words travel with the outcome,
	// because "the agent refused" alone tells the reader nothing he can act on.
	CutRefused = contract.RunStopRefused
)

// CutResult is one cut's outcome together with the two facts that make it readable: how many of the
// agent's own questions the cut had to release, and the agent's reason where it gave one.
type CutResult struct {
	Outcome CutOutcome
	// ParkedDialogs is how many questions of the agent's stood open in front of the reader when the
	// cut went out. A stopped question is a fact the reader has a right to hear in the notice: he was
	// being asked something, and the answer he never gave is not an answer he owes.
	ParkedDialogs int
	// Err is the adapter's own reason, carried for whoever has to write this down: the drain's log, or
	// the daemon's. It is never shown to a reader as it stands — the interface owns its wording — but it
	// is the reason the notice exists at all.
	Err error
	// Reason is the same fact as a value the interface is allowed to word: the agent's own words on a
	// refusal, which are content the agent produced and not wording this daemon chose.
	Reason string
}

// CutRun ends the run this conversation is in. It asks the adapter to cut and keeps no state of its
// own: the run's own ending clears the session, and a session whose run does not end stays as it is,
// which is the fact row 12.2's notice exists to tell.
//
// The session's own status is never consulted here. That is row 5, and it is not an oversight the
// measurement of 2026-11-06 07:08-07:13 corrected: the session whose run stood still for 4 min 18.7 s
// was labelled "idle" the whole time (research.md, section "The live wedge"), and the bridge that
// would not cut a session unless it first believed a run was under way was the thing standing between
// the reader and a stopped run.
func (m *Manager) CutRun(ctx context.Context, chatID int64, why string) CutResult {
	conv := contract.ConversationIDFromInt64(chatID)
	m.mu.Lock()
	// Both pools, and that is not tidiness: a detached session is one this bridge stopped routing to,
	// not one that stopped running — `Detach` keeps it alive "until the agent settles", so a run can be
	// in flight in there. A reader's stop asked of such a chat would otherwise answer "nothing was in
	// flight" to a chat that is still being worked on.
	s := m.sessions[conv]
	if s == nil {
		s = m.detached[conv]
	}
	m.mu.Unlock()
	if s == nil {
		return CutResult{Outcome: CutNothingInFlight}
	}
	return s.cutRun(ctx, why, m.cutWaitBound())
}

// cutValveOpen answers the one question about a cut that the centre owns and the adapter cannot: may this
// session's process be ended if the agent never acknowledges the end of its turn? A session whose
// compaction clock is running answers no. Pi's summary is measured at 11 min 10 s of local work on this
// machine (AGENTS.md), nothing can resume it, and the reader's stop is a request about his run - not a
// licence to throw minutes of finished work away. There the cut stays unacknowledged and says so, and the
// process keeps running the work the bridge already promised to wait out.
//
// The caller holds s.mu, which is the lock the client copy is taken under: the answer and the client it
// applies to come from one look at the session, not from two that may disagree.
func (s *Session) cutValveOpen() bool { return !s.compactingLocked() }

// cutRun asks the adapter for the cut and turns what comes back into an outcome the interface can
// put into a sentence. `why` names who asked — the reader with /stop, or the drain ending the turn —
// and it travels to the adapter, because when a cut answers nothing, that silence has to say which
// request went unanswered.
func (s *Session) cutRun(ctx context.Context, why string, bound AwaitingBound) CutResult {
	// A copy of the client, held outside any lock: the event loop may replace it while this wait
	// runs, and a cut asked of a client being retired answers with ErrStopped a moment later rather
	// than going on to a wait nobody can end.
	s.mu.Lock()
	live := s.live
	// Whether the valve is open is decided in the same look that hands out the liveness it applies to: a
	// cut of a process this bridge does not own is a process no one owns.
	valve := s.cutValveOpen()
	s.mu.Unlock()
	if !live {
		return CutResult{Outcome: CutNothingInFlight}
	}
	centre := s.Manager
	parked := centre.parked.ParkedQuestions(ctx, s.ConvID)
	// What the cut itself reached is carried apart from the error, and today's outcome is read from the
	// error alone - the same reading, in the same words, through the port.
	verdict, err := centre.runner.CutTurn(ctx, s.ConvID, why, time.Duration(bound), valve)
	switch {
	case verdict.Acknowledged:
		return CutResult{Outcome: CutAcknowledged, ParkedDialogs: parked}
	case verdict.Refusal == agent.RefusalNone:
		// The agent was asked and never said the session went idle inside the bound the centre wrote down -
		// the one ending that is neither an acknowledgement nor a refusal, and the one the interface has to
		// name to its reader. The journal carries what the reader's chat is not told: whether this bridge then
		// ended the process it owns is in the words the adapter says about the wait it measured.
		log.Printf("pi: chat %s: the cut was not acknowledged within %v: %v", s.ConvID, time.Duration(bound), err)
		return CutResult{Outcome: CutUnacknowledged, ParkedDialogs: parked, Err: err}
	case verdict.Refusal == agent.RefusalHarnessGone || verdict.Refusal == agent.RefusalHarnessStopped:
		// Nothing of ours is running any more - but the reader's stop did not end it, the death did.
		return CutResult{Outcome: CutNothingInFlight, ParkedDialogs: parked, Err: err}
	default:
		// The agent's own words travel: "the agent refused" alone is a fact the reader cannot act on,
		// and this bridge does not improve on what the agent said about itself.
		return CutResult{Outcome: CutRefused, ParkedDialogs: parked, Err: err, Reason: verdict.Reason}
	}
}
