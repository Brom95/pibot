package manager

import (
	"context"
	"log"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// driveSessionHandoff is the centre action on the order one run placed for its own next session (row 4.2 of
// bridge-doors-and-session-handoff). It is the consumer of the read row 4.1 put on agent.SessionRecords: the
// centre asks a record whether its run ordered a successor, and when it did, the conversation is moved to a
// process that does not exist yet.
//
// The shape is the one the accepted self-restart ask already established - end this conversation host with one
// signal and raise a fresh process - and the cause is not the marker beside the record but the entry the agent
// side wrote into its own record. One thing differs on purpose: the session the conversation ends up bound to
// is read from the fresh host after it is raised. The order stands in the record of the session being ended,
// so a binding left naming that record would let a later attach put the next process back onto the conversation
// that just ordered its own successor.
func (m *Manager) driveSessionHandoff(chatID int64) {
	dir := m.LastDir(chatID)
	ordering := m.LastSession(chatID)
	if dir == "" || ordering == "" {
		return
	}
	conv := contract.ConversationIDFromInt64(chatID)
	ctx, cancel := context.WithTimeout(context.Background(), driveNoticeTimeout)
	order, held, err := m.recordReading().HandoffOrder(ctx, agent.SessionRef(ordering))
	cancel()
	if err != nil {
		log.Printf("pibot: session hand-off chat=%d: the order could not be read from %s: %v", chatID, ordering, err)
		return
	}
	if !held || !order.Ordered {
		return
	}

	// One act per order is kept by the binding itself: the conversation is about to be bound to the session the
	// fresh host reports, and the order stands in the record of the session being ended, so no later drive reads
	// this order again. Where the fresh host reports no session at all the binding does not move, and a later
	// drive answers the same order - the case row 4.4 puts beside the bridge as the spend fact of the act.

	log.Printf("pibot: session hand-off chat=%d: the run that ended ordered its own successor in %s, so this conversation host is ended with one signal and a fresh process is raised", chatID, ordering)
	// The act travels on a context of its own, for the reason driveSelfWake spells out: a helper context
	// cancelled by the caller would end the hand-off the way the live journal recorded a session dying.
	if err := m.harness.Revive(context.Background(), conv); err != nil {
		log.Printf("pibot: session hand-off chat=%d: the fresh process refused to start: %v - the conversation stays on %s and the order stands for the next drive", chatID, err, ordering)
		return
	}

	// The fresh host is asked what session it works in only after it stands: this is the moment the conversation
	// changes session, and the record that carried the order is left behind on purpose.
	m.captureSession(context.Background(), chatID)

	if err := m.sendPromptPath(context.Background(), chatID, dir, agent.Prompt{
		Text:    order.Command,
		Purpose: agent.PurposeStartNextSession,
		// The reason the frame names is the session the order stands in: the fresh process is told where its first
		// instruction came from, and the ordering reason itself stays in that record.
		Reason:  ordering,
	}); err != nil {
		log.Printf("pibot: session hand-off chat=%d: the fresh process is up but the ordered command did not reach it: %v", chatID, err)
		return
	}
	log.Printf("pibot: session hand-off chat=%d: the ordered command was handed to the fresh process, and the conversation is bound to %s rather than to the record that ordered it", chatID, m.LastSession(chatID))
}
