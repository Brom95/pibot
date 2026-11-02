package manager

import (
	"context"
	"errors"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// BusReporter is the centre's side of the one door an adapter is given for what it
// observes while a run is in flight: the adapter reports to the centre, and the centre
// decides which bus the interface layer hears it on. The adapter is never handed a
// subscriber, a handler registration or a transport's name, so it cannot reach an
// interface by accident — the only way out of it is this door.
//
// It is deliberately small. Everything about what a report means is already in
// contract.Event, and everything about what happens when a listener cannot keep up is
// already the hub's rule (drop it, count it): this type adds the conversation stamp and
// the two refusals below, and nothing else.
type BusReporter struct {
	bus OutputHub
}

// NewReporter builds the door for one bus.
func NewReporter(bus OutputHub) *BusReporter { return &BusReporter{bus: bus} }

// The compile-time half of the seam: the centre answers the door an adapter is given,
// in the shared vocabulary, and it is a compile that proves it rather than a test that
// happens to call one method.
var _ agent.Reporter = (*BusReporter)(nil)

// Report publishes what an adapter observed about one conversation. When the event does
// not name its conversation, the conversation the report was handed is stamped onto it:
// a centre that filed a run event under no chat is a centre that lost it.
//
// It does not block, because the hub behind it does not block — a listener with a full
// buffer has its event dropped and the drop is counted, which is the same rule the bus
// already applies to its own publishes.
//
// ctx is named and deliberately not consulted. A run's last report — the one that says
// the run ended — arrives after the context that drove the run was cancelled, and that
// report is the fact a settlement waits for. A door that refused reports because its
// context was done would lose exactly the end every drain and every reconciliation
// depends on.
func (r *BusReporter) Report(ctx context.Context, conv contract.ConversationID, ev contract.Event) error {
	if r == nil || r.bus == nil {
		return errors.New("center: reporter built on no bus, so nothing can be reported")
	}
	if conv == "" && ev.Conversation == "" {
		return errors.New("center: a report about no conversation is refused")
	}
	if ev.Conversation == "" {
		ev.Conversation = conv
	}
	r.bus.Publish(ev)
	return nil
}
