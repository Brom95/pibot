package pi

import (
	"sync"

	"github.com/brom/pibot/internal/contract"
)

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
	agentEndEvent   agentEventKind = "agent_end"
	agentDoneEvent  agentEventKind = "agent_settled"
	agentExitEvent  agentEventKind = "agent_exit"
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

// OutputHub is the pub/sub hub the manager publishes universal run output to and an
// interface subscribes to. Publish is non-blocking: a slow subscriber drops the event
// rather than stalling the publisher (for example the agent read-loop goroutine).
type OutputHub interface {
	Publish(e contract.Event)
	Subscribe(ch chan contract.Event)
	Unsubscribe(ch chan contract.Event)
}

// AgentHub is the pub/sub hub the agent boundary publishes raw events to and the
// manager's event loop subscribes to. Same non-blocking rule as the output hub.
type AgentHub interface {
	Publish(e AgentEvent)
	Subscribe(ch chan AgentEvent)
	Unsubscribe(ch chan AgentEvent)
}

// Bus is the transitional name for the output hub, kept so the packages that have not
// been repointed yet keep compiling. It is an alias, not a second interface: there is
// one vocabulary and one hub type behind it.
type Bus = OutputHub

// hub is the in-memory implementation shared by both buses.
type hub[T any] struct {
	mu          sync.Mutex
	subscribers map[chan T]struct{}
}

// newHub returns an empty hub.
func newHub[T any]() *hub[T] {
	return &hub[T]{subscribers: map[chan T]struct{}{}}
}

// Publish broadcasts e to every subscriber without blocking.
func (h *hub[T]) Publish(e T) {
	h.mu.Lock()
	subs := make([]chan T, 0, len(h.subscribers))
	for ch := range h.subscribers {
		subs = append(subs, ch)
	}
	h.mu.Unlock()
	for _, ch := range subs {
		select {
		case ch <- e:
		default:
			// A slow subscriber drops this event rather than stalling the publisher.
			// The manager's single event loop is fast, so this only happens under
			// pathological back-pressure.
		}
	}
}

// Subscribe registers ch to receive future events.
func (h *hub[T]) Subscribe(ch chan T) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.subscribers[ch] = struct{}{}
}

// Unsubscribe removes ch from the hub.
func (h *hub[T]) Unsubscribe(ch chan T) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subscribers, ch)
}

// NewBus returns an empty in-memory output hub. It is exported so tests in other
// packages can build a runnable pub/sub without a real Manager.
func NewBus() Bus {
	return newHub[contract.Event]()
}
