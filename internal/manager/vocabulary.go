package manager

import (
	"github.com/brom/pibot/internal/agent"
)

// The two buses and what travels on them.
//
// The shared vocabulary itself lives in internal/contract; this file keeps only what
// belongs to the centre and its agent boundary:
//
//   - pi (agent)     -> agent bus (AgentEvent) -> manager  what a live agent said about its work
//   - manager        -> output bus (contract.Event) -> ui   universal run output
//
// Each layer owns its own block vocabulary and maps at the boundary, in the direction
// the data moves:
//
//   - pi -> manager:  the adapter reads its own agent's events into the generalized agent's notices
//     (internal/agent.Notice), and this centre decides what each notice means for the run it holds.
//   - manager -> ui:  the ui maps the universal kinds into transport blocks (deciding
//     how to render them).
//
// The two buses carry different payloads, so they are two hubs. That is not a
// duplication: the agent bus carries what one live agent said about its own work, together
// with the session that heard it, which is exactly the material that must never reach an
// interface. The output bus carries the shared vocabulary, which is exactly the material that must
// reach every interface.

// AgentEvent is one thing a live agent said about its work, on the centre's agent bus.
//
// It carries the session that heard the notice and the notice itself, because the session's own loop
// needs to know which of its runs the notice belongs to. The notice is the generalized agent's word for
// what happened, translated out of one agent's event shapes by the side that reads that agent — which is
// the whole point of the bus: the centre decides what a run did without reading an implementation's
// field names (row 16.1 of layered-module-architecture, under Decision 17 of design.md). Nothing on this
// bus is shared vocabulary: an interface never subscribes here.
type AgentEvent struct {
	Notice  agent.Notice
	Session *Session
}

// The buses themselves are the centre's now (task 5.1): the broadcast, its
// non-blocking rule, and the output bus built from it are manager.OutputHub and manager.NewBus,
// named at that home rather than bound here under a second spelling. What stays in this package is
// AgentHub,
// because the events it carries are this package's AgentEvent, which names a Session
// and moves only when the sessions move. Both buses are implemented by the same
// centre broadcast: one broadcast, two buses, no second copy.
type AgentHub interface {
	Publish(e AgentEvent)
	Subscribe(ch chan AgentEvent)
	Unsubscribe(ch chan AgentEvent)
}
