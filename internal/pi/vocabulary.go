package pi

// The two buses and what travels on them.
//
// The shared vocabulary itself lives in internal/contract; this file keeps only what
// belongs to the centre and its agent boundary:
//
//   - pi (agent)     -> agent bus (AgentEvent) -> manager  raw agent lifecycle events
//   - manager        -> output bus (contract.Event) -> ui   universal run output
//
// Each layer owns its own block vocabulary and maps at the boundary, in the direction
// the data moves:
//
//   - pi -> manager:  the manager maps what the agent emitted onto the universal kinds
//     in contract (interpreting what the agent produced).
//   - manager -> ui:  the ui maps the universal kinds into transport blocks (deciding
//     how to render them).
//
// The two buses carry different payloads, so they are two hubs. That is not a
// duplication: the agent bus carries the agent protocol's own words and the session
// that observed them, which is exactly the material that must never reach an interface.
// The output bus carries the shared vocabulary, which is exactly the material that must
// reach every interface.

// agentEventKind is the centre's label for one raw lifecycle event observed at the
// agent boundary. The values are the agent protocol's words; they stay unexported here
// and are never put on the output bus.
type agentEventKind string

const (
	agentStartEvent agentEventKind = "agent_start"
	agentToolEvent  agentEventKind = "tool_execution_start"
	// agentToolResultEvent closes one tool call. pi sends it for every finalized call,
	// including a call that never started and a call that was blocked or aborted
	// (docs/extensions.md:369), which is why the pairing it feeds is by the call id and
	// never by the tool name (openspec change show-tool-calls-whole-while-they-run, Decision 3).
	agentToolResultEvent agentEventKind = "tool_execution_end"
	agentEndEvent        agentEventKind = "agent_end"
	agentDoneEvent       agentEventKind = "agent_settled"
	agentExitEvent       agentEventKind = "agent_exit"
)

// AgentEvent is one raw agent lifecycle event on the agent bus.
//
// It carries the session that observed the event and the raw payload, because the
// manager's event loop needs both to decide what the run did. Nothing on this bus is
// shared vocabulary: an interface never subscribes here.
type AgentEvent struct {
	Kind    agentEventKind
	Session *Session
	Raw     map[string]any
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
