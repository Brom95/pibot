package manager

import (
	"context"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// noticeDoor is the door one session's live agent reports through: the implementation of
// agent.RunNotices Decision 16 of layered-module-architecture says the centre must hand the launcher
// when it asks for an agent to be raised.
//
// It names its owner rather than being routed to one. Row 16.2 of that change retires the path this
// replaces: the centre used to open a subscription on a process it had raised itself, hand every raw
// event of that process to an adapter reader it had constructed, and publish what came back onto a bus
// that fans to every session, where each session's own reader dropped what was not its own (its
// comment called that filter removable the moment the reporter could name its owner). Here the owner is
// named at the door: the adapter reports to the session that raised it, and no conversation-key
// matching is needed to find where a notice belongs.
//
// The notice arrives already read. The reconstruction of a run - which pieces belong to one block, which
// result pairs onto which call, what the turn reached - is the concrete side's (report.go), and the
// centre's consumer switches on the generalized kinds, so no event map crosses this boundary in either
// direction. A death of the process is one of those kinds: the adapter reports agent.NoticeExited
// (internal/agent/pi/live.go:193), which is how the centre learns a live agent stopped being live
// without holding a handle to the process.
//
// Publishing on the bus for now, rather than calling the session's consumer directly, keeps this step's
// behaviour the one it was: the bus's bounded channel, dropping and counting is what already decides
// what a session that cannot keep up loses, and row 16.5 moves the consumer off the session's own
// subscription in the step that retires drainAgentBus.
type noticeDoor struct {
	m *Manager
	s *Session
}

// Notice takes one thing the live agent said about its work and puts it where the session that raised
// that agent will read it. It does not block the adapter reporting: the bus under it decides that.
func (d noticeDoor) Notice(_ context.Context, _ contract.ConversationID, notice agent.Notice) {
	d.m.agentBus.Publish(AgentEvent{Notice: notice, Session: d.s})
}

// PublishStatus takes a status an extension published for this chat and puts it in the centre's holding place
// (published_status.go), where the status line reads it when the next message is composed. It is the door
// agent.StatusPublisher names, and it names its owner for the same reason Notice does: the published part belongs
// to the chat that raised this agent, not to whichever conversation a bus happens to fan to.
func (d noticeDoor) PublishStatus(key, text string) error {
	return d.m.PublishStatus(d.s.ConvID, key, text)
}
