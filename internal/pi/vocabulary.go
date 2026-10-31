package pi

import "sync"

// Universal vocabulary and buses.
//
// The manager is the centre of the system: every other layer depends on it and
// it depends on nothing outside this package. The manager owns the universal
// vocabulary below and the two pub/sub buses that connect its layers:
//
//   - pi (agent)     -> agent bus  -> manager  (raw agent lifecycle events)
//   - manager        -> output bus -> ui       (universal run output)
//
// Each layer owns its own block vocabulary and maps at the boundary, in the
// direction the data moves:
//
//   - pi -> manager:  the manager maps the agent's internal block shapes into
//     the universal kinds below (interpreting what the agent produced).
//   - manager -> ui:  the ui maps the universal kinds into transport blocks
//     (deciding how to render them).
//
// The manager operates only with universal concepts internally; it never
// references the agent's internal types nor Telegram's block types. The
// universal vocabulary is the lingua franca on the output bus.

// BlockKind is a universal content kind produced by the manager and consumed by
// the ui.
type BlockKind string

const (
	// BlockThinking is the agent's reasoning.
	BlockThinking BlockKind = "thinking"
	// BlockToolCall is a tool action the agent performed.
	BlockToolCall BlockKind = "tool_call"
	// BlockAnswer is the final assistant text.
	BlockAnswer BlockKind = "answer"
	// BlockHeading is a section heading within a run's stream.
	BlockHeading BlockKind = "heading"
	// BlockReport is a mid-run status report (e.g. compaction, retry).
	BlockReport BlockKind = "report"
)

// Block is a universal content unit.
type Block struct {
	// Kind is the universal content kind.
	Kind BlockKind
	// Text carries the content for Thinking and Answer blocks, and the full raw
	// tool-call payload (JSON) for ToolCall blocks.
	Text string
	// ToolName and Summary describe a ToolCall block.
	ToolName string
	Summary  string
}

// EventKind enumerates the events carried by the two buses.
type EventKind string

const (
	// Agent-bus kinds are the agent process's raw lifecycle events. They carry
	// the source Session and the raw payload.
	agentStartEvent EventKind = "agent_start"
	agentToolEvent  EventKind = "tool_execution_start"
	agentEndEvent   EventKind = "agent_end"
	agentDoneEvent  EventKind = "agent_settled"
	agentExitEvent  EventKind = "agent_exit"

	// Output-bus kinds are the universal run output delivered to the ui. They
	// carry the target ChatID and the universal block/text.
	RunStart EventKind = "run_start"
	RunBlock EventKind = "run_block"
	RunEnd   EventKind = "run_end"
	RunError EventKind = "error"
)

// Event is the universal message passed between layers.
//
// On the agent bus it carries the source Session and the raw agent payload
// (Raw); on the output bus it carries the target ChatID and the universal
// block/text. The Kind discriminates the specific event.
type Event struct {
	Kind       EventKind
	Session    *Session       // agent bus: the source session
	ChatID     int64          // output bus: target chat
	Raw        map[string]any // agent bus: raw agent payload
	Block      *Block         // run_block: the universal block
	Text       string         // run_end: answer / error text
	StopReason string         // run_end: why the run finished
	// DraftID binds an output-bus event to the ephemeral draft the run streamed
	// into. It is set on run_start / run_block / run_end so the ui layer can map
	// the universal run output back onto the Telegram draft lifecycle.
	DraftID string
	// TraceID correlates an output-bus event with the delivery correlation id of
	// the Telegram update that delivered the prompt whose run produced it, so
	// final answer delivery can be traced back to the originating update.
	TraceID string
}

// Bus is a pub/sub hub for universal events. It is modelled as an interface
// from the start so it can grow to multiple subscribers or a distributed
// transport without a contract rewrite.
type Bus interface {
	// Publish delivers e to every current subscriber. It is non-blocking: a
	// slow subscriber drops the event rather than stalling the publisher (for
	// example the pi read-loop goroutine).
	Publish(e Event)
	// Subscribe registers ch to receive future events.
	Subscribe(ch chan Event)
	// Unsubscribe removes ch.
	Unsubscribe(ch chan Event)
}

// bus is the in-memory Bus implementation.
type bus struct {
	mu          sync.Mutex
	subscribers map[chan Event]struct{}
}

// newBus returns an empty bus.
func newBus() *bus {
	return &bus{subscribers: map[chan Event]struct{}{}}
}

// NewBus returns an empty in-memory Bus. It is exported so tests in other
// packages can build a runnable pub/sub without a real Manager.
func NewBus() Bus {
	return newBus()
}

// Publish broadcasts e to every subscriber without blocking.
func (b *bus) Publish(e Event) {
	b.mu.Lock()
	subs := make([]chan Event, 0, len(b.subscribers))
	for ch := range b.subscribers {
		subs = append(subs, ch)
	}
	b.mu.Unlock()
	for _, ch := range subs {
		select {
		case ch <- e:
		default:
			// A slow subscriber drops this event rather than stalling the
			// publisher. The manager's single event loop is fast, so this only
			// happens under pathological back-pressure.
		}
	}
}

// Subscribe registers ch to receive future events.
func (b *bus) Subscribe(ch chan Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subscribers[ch] = struct{}{}
}

// Unsubscribe removes ch from the hub.
func (b *bus) Unsubscribe(ch chan Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.subscribers, ch)
}
