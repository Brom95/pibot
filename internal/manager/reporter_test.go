package manager

import (
	"context"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"testing"
)

// TestTheCenterAnswersTheDoorAnAdapterIsGiven is the compile-time half of 5.2 stated as
// a test as well: the value handed to something that only accepts agent.Reporter is the
// centre's own reporter, so an adapter's door is the centre's door and not a shape the
// adapter invented.
func TestTheCenterAnswersTheDoorAnAdapterIsGiven(t *testing.T) {
	t.Parallel()

	takes := func(r agent.Reporter) bool { return r != nil }
	bus := NewBus()
	if !takes(NewReporter(bus)) {
		t.Fatal("the centre's reporter is not an agent.Reporter")
	}

	var declared agent.Reporter = NewReporter(bus)
	if declared == nil {
		t.Fatal("declared as agent.Reporter, came back nil")
	}
}

// TestAReportReachesTheSideThatSubscribes checks the one thing a door must do: what goes
// in through the door arrives where the interface is listening, with the conversation the
// report was made about named on it.
func TestAReportReachesTheSideThatSubscribes(t *testing.T) {
	t.Parallel()

	bus := NewBus()
	heard := make(chan contract.Event, 4)
	bus.Subscribe(heard)
	defer bus.Unsubscribe(heard)

	conv := contract.ConversationID("62")
	reporter := NewReporter(bus)
	if err := reporter.Report(context.Background(), conv, contract.Event{
		Kind: contract.RunBlock,
		Run:  contract.RunRef("7"),
		Text: "half an answer",
	}); err != nil {
		t.Fatalf("report refused: %v", err)
	}

	got := <-heard
	if got.Kind != contract.RunBlock {
		t.Fatalf("kind = %q, want %q", got.Kind, contract.RunBlock)
	}
	if got.Conversation != conv {
		t.Fatalf("conversation = %q, want the conversation the report was handed: %q", got.Conversation, conv)
	}
	if got.Run != contract.RunRef("7") {
		t.Fatalf("run = %q, want the run the adapter named", got.Run)
	}
}

// TestAConversationNamedByTheEventIsNotOverwritten keeps the stamp from becoming a
// rewrite: the adapter named a conversation on the event, so that is the one kept.
func TestAConversationNamedByTheEventIsNotOverwritten(t *testing.T) {
	t.Parallel()

	bus := NewBus()
	heard := make(chan contract.Event, 2)
	bus.Subscribe(heard)
	defer bus.Unsubscribe(heard)

	if err := NewReporter(bus).Report(context.Background(), contract.ConversationID("1"), contract.Event{
		Kind:         contract.RunEnd,
		Conversation: contract.ConversationID("2"),
	}); err != nil {
		t.Fatalf("report refused: %v", err)
	}

	if got := <-heard; got.Conversation != contract.ConversationID("2") {
		t.Fatalf("conversation = %q, want the one the event already named: %q", got.Conversation, contract.ConversationID("2"))
	}
}

// TestAReportAboutNoConversationIsRefused is the refusal half: an event that names no
// chat on either side cannot be filed anywhere, and quietly publishing it is how a
// report goes missing without anyone being told.
func TestAReportAboutNoConversationIsRefused(t *testing.T) {
	t.Parallel()

	bus := NewBus()
	heard := make(chan contract.Event, 2)
	bus.Subscribe(heard)
	defer bus.Unsubscribe(heard)

	err := NewReporter(bus).Report(context.Background(), contract.ConversationID(""), contract.Event{Kind: contract.RunError, Text: "oops"})
	if err == nil {
		t.Fatal("a report naming no conversation was accepted")
	}
	select {
	case got := <-heard:
		t.Fatalf("a refused report still reached the subscriber: %+v", got)
	default:
	}
}

// TestAReporterOnNoBusRefusesInsteadOfDroppingQuietly is the other refusal: an adapter
// holding a door built on nothing must find out on the first report, not after its
// events have been vanishing for a session.
func TestAReporterOnNoBusRefusesInsteadOfDroppingQuietly(t *testing.T) {
	t.Parallel()

	if err := NewReporter(nil).Report(context.Background(), contract.ConversationID("62"), contract.Event{Kind: contract.RunStart}); err == nil {
		t.Fatal("a reporter built on no bus accepted a report")
	}
	var empty *BusReporter
	if err := empty.Report(context.Background(), contract.ConversationID("62"), contract.Event{Kind: contract.RunStart}); err == nil {
		t.Fatal("a nil reporter accepted a report")
	}
}

// TestAReporterDeliversEveryEventToASlowListener puts the adapter's reports on a bus
// that no longer drops: a listener that cannot keep up holds the reporter instead of
// losing the report, so every report the centre sends arrives. The reports run while the
// listener drains, so a reporter that waited for the listener completes rather than
// deadlocking, and a bus that still threw reports away would leave the count short.
func TestAReporterDeliversEveryEventToASlowListener(t *testing.T) {
	t.Parallel()

	bus := NewHub[contract.Event]()
	slow := make(chan contract.Event, 1)
	bus.Subscribe(slow)
	defer bus.Unsubscribe(slow)

	reporter := NewReporter(bus)
	const total = 3
	errCh := make(chan error, 1)
	go func() {
		for i := 0; i < total; i++ {
			if err := reporter.Report(context.Background(), contract.ConversationID("62"), contract.Event{Kind: contract.RunBlock, Text: "x"}); err != nil {
				errCh <- err
				return
			}
		}
		errCh <- nil
	}()

	received := 0
	for received < total {
		got := <-slow
		if got.Kind != contract.RunBlock {
			t.Fatalf("the event kept should have been a %q, got %q", contract.RunBlock, got.Kind)
		}
		received++
	}
	if err := <-errCh; err != nil {
		t.Fatalf("a report was blocked or refused: %v", err)
	}
	if got := received; got != total {
		t.Fatalf("the listener received %d of %d reports", got, total)
	}
}
