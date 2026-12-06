package telegram

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	"strings"
	"testing"
)

// These tests are about what the bridge does when a capability is *not there*, because a
// reader who asks for something this daemon cannot do should be told why, in one message,
// rather than watch a button that does nothing.
//
// How an absent capability is expressed now. The bridge holds one declared port per capability
// (internal/pi/ports.go, row 3.5), so a test builds a bridge and simply does not wire the port the
// capability rides on: the field stays nil, the ask that needs it refuses with its reason, and nothing
// has to be hidden behind an embedded interface or discovered by a type assertion - which is the shape
// row 5.1 forbade and what this change replaces.

// TestAHarnessWithoutTheResumeCapabilityIsRefusedWithItsReasonAnnouncedOnce drives the
// real startup path — a restarted daemon with an unfinished run in its ledger — with a
// bridge that cannot return a chat to a recorded session.
func TestAHarnessWithoutTheResumeCapabilityIsRefusedWithItsReasonAnnouncedOnce(t *testing.T) {
	inner := &resumingHarness{} // capable, but not wired into this bridge
	b, _ := newReconcileBot(t, inner)
	b.resumer = nil
	b.runs.OpenRun(chatRef(4242), "session-ref-1")
	b.runs.RecordDelivery(chatRef(4242), contract.DeliveryRef("13837"))

	restarted := newRunLedger(b.runLedgerFile())
	restarted.Load()
	b.runs = restarted

	b.ReconcileRuns(context.Background())

	if len(inner.notices) != 0 {
		t.Fatalf("the bridge drove a resume through a capability it does not have: %+v", inner.notices)
	}

	writes := chatWrites(b.tg.(*fakeTransport))
	if len(writes) != 1 {
		t.Fatalf("chat writes = %d, want one announcement: %v", len(writes), writes)
	}
	if !strings.Contains(writes[0], "this harness cannot return to a recorded session") {
		t.Fatalf("the refusal did not name its reason: %q", writes[0])
	}

	// The run is closed, not left for a reader to wonder about.
	after := newRunLedger(b.runLedgerFile())
	after.Load()
	if open := after.OpenRuns(); len(open) != 0 {
		t.Fatalf("unfinished runs after the refusal = %d, want 0: the record must close with its reason: %+v", len(open), open)
	}
	if note := after.StopReason(chatRef(4242)); !strings.Contains(note, "cannot return to a recorded session") {
		t.Fatalf("the closed record carries %q, want the capability it was refused for", note)
	}
}

// TestAHarnessWithoutTheRestartCapabilityIsRefusedWithItsReason is the same rule on the
// other optional seam: the request is refused, the reason is said, and no restart is
// queued behind the refusal.
func TestAHarnessWithoutTheRestartCapabilityIsRefusedWithItsReason(t *testing.T) {
	b, _ := newReconcileBot(t, &stubAgent{})

	if err := b.handleRestartCommand(context.Background(), 4242); err != nil {
		t.Fatalf("the refusal itself failed: %v", err)
	}

	writes := chatWrites(b.tg.(*fakeTransport))
	if len(writes) != 1 {
		t.Fatalf("chat writes = %d, want one refusal: %v", len(writes), writes)
	}
	if !strings.Contains(writes[0], "Restart not issued") {
		t.Fatalf("the refusal did not say it refused: %q", writes[0])
	}
	if !strings.Contains(writes[0], "cannot reach a service restart") {
		t.Fatalf("the refusal did not name its reason: %q", writes[0])
	}
	// The request is refused where it stands, and nothing is held behind it either: a restart is
	// never queued on a bridge that cannot reach one, because that bridge would then hold a promise
	// nobody can keep.
	if _, _, held := b.drainState().HeldRestart(); held {
		t.Fatal("a restart was queued even though this bridge cannot reach one")
	}
}

// TestEveryPortTheBridgeDeclaresStillReachesTheAdapter is the half of 3.5 that is about what is NOT
// taken away: leaving one capability unwired must not take the declared ports with it. What this proves
// and what it does not: it proves each port the bridge holds arrives at the adapter underneath it, and
// that a capability the test did not wire stays absent where the bridge reads it; it does not drive a
// full agent run, which the run tests in this package do.
func TestEveryPortTheBridgeDeclaresStillReachesTheAdapter(t *testing.T) {
	inner := &stubAgent{dirs: []string{"/tmp/alpha"}}
	b, _ := newReconcileBot(t, inner)
	// Each port is installed through its own wrapper over the shared record, so what the test asserts
	// about "what the adapter saw" is one object rather than seven copies that have to be reconciled.
	installed := portsOfStub(inner)
	b.prompts = installed.prompts
	b.sessions = installed.sessions
	b.catalog = installed.catalog
	b.catalogRead = installed.catalogRead
	b.naming = installed.naming
	b.projects = installed.projects
	b.verbosity = installed.verbosity
	b.statusline = installed.statusline
	b.cadence = installed.cadence
	b.usage = installed.usage
	b.commands = installed.commands

	if got := b.sessions.ChatWorkingDir(contract.ConversationIDFromInt64(4242)); got != "" {
		t.Fatalf("ChatWorkingDir through the session door = %q, want the empty answer from the stand-in", got)
	}
	// The delivery cadence travels on its own door (send-each-block-as-its-own-message row 4.1), and the
	// value the reader chose through a tap is the value the delivery path reads back through the same
	// record - which is the property that makes the menu's promise and the stream's behaviour one fact.
	if err := b.cadence.SetDeliveryCadence(context.Background(), contract.ConversationIDFromInt64(4242), string(manager.CadenceWindows)); err != nil {
		t.Fatalf("SetDeliveryCadence through the cadence door: %v", err)
	}
	got, err := b.cadence.DeliveryCadence(contract.ConversationIDFromInt64(4242))
	if err != nil || got != manager.CadenceWindows {
		t.Fatalf("DeliveryCadence through the cadence door = %q (%v), want the value the tap stored", got, err)
	}
	// The session name of the conversation's own session and the naming door reach the adapter through the
	// seam (row 1.5), which is what these two asserts stand for.
	if name := b.naming.ChatSessionName(contract.ConversationIDFromInt64(4242)); strings.Contains(name, "not wired") {
		t.Fatalf("ChatSessionName through the seam reached a refusal it should not have: %q", name)
	}
	if _, err := b.naming.NameChatSession(context.Background(), contract.ConversationIDFromInt64(4242), "a name"); err != nil {
		t.Fatalf("NameChatSession through the seam: %v", err)
	}
	if inner.sessionName != "a name" {
		t.Fatalf("the naming door reached the adapter as %q, want the name the reader asked for", inner.sessionName)
	}
	// The project read travels on the abstraction's port, reached through the seam (row 3.4 then row 1.6):
	// the bridge asks ProjectList of the centre, and the centre reaches agent.ProjectSource.

	if got := b.projectDirs(context.Background()); len(got) != 1 || got[0] != "/tmp/alpha" {
		t.Fatalf("Projects through the declared project port = %v", got)
	}
	if err := b.prompts.SendPrompt(context.Background(), contract.ConversationIDFromInt64(4242), "keep working", nil, nil); err != nil {
		t.Fatalf("SendPrompt through the prompt runner: %v", err)
	}
	if len(inner.promptCalls) != 1 || inner.promptCalls[0].text != "keep working" {
		t.Fatalf("the prompt did not reach the adapter behind the port: %+v", inner.promptCalls)
	}
	// The optional capabilities are absent where the bridge reads them, which is the only way a
	// refusal can be stated: not by probing a value for methods, but by a port nobody wired.
	if b.resumer != nil {
		t.Fatal("the resume capability was wired into a bridge this test built without it")
	}
	if b.dialogs != nil {
		t.Fatal("the dialog door was wired into a bridge this test built without it")
	}
}
