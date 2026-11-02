package bot

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/pi"
)

// These tests are about what the bridge does when a capability is *not there*, because a
// reader who asks for something this daemon cannot do should be told why, in one message,
// rather than watch a button that does nothing.
//
// The wrappers below are how an absent capability is expressed in Go. Embedding an
// interface value promotes only that interface's methods, so the value inside may well be
// a harness that could resume a session or restart the service, and the bridge still
// cannot see the capability — which is exactly the shape of an adapter that does not
// implement an optional port.

// harnessWithoutResume hides the optional resume door.
type harnessWithoutResume struct{ pi.Harness }

// harnessWithoutRestart hides the optional service-restart door.
type harnessWithoutRestart struct{ pi.Harness }

// TestAHarnessWithoutTheResumeCapabilityIsRefusedWithItsReasonAnnouncedOnce drives the
// real startup path — a restarted daemon with an unfinished run in its ledger — with a
// bridge that cannot return a chat to a recorded session.
func TestAHarnessWithoutTheResumeCapabilityIsRefusedWithItsReasonAnnouncedOnce(t *testing.T) {
	inner := &resumingHarness{} // capable, but invisible to the bridge
	b, _ := newReconcileBot(t, harnessWithoutResume{inner})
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
	b, _ := newReconcileBot(t, harnessWithoutRestart{&fakeHarness{}})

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

// TestEverythingTheHarnessInterfaceRequiresStillReachesAWrappedAdapter is the half of 5.5
// that is about what is NOT taken away: hiding an optional seam must leave every required
// method working. What this proves and what it does not: it proves the required methods
// still arrive at the adapter through the wrapper, on the bridge's own harness field; it
// does not drive a full agent run, which the run tests in this package do.
func TestEverythingTheHarnessInterfaceRequiresStillReachesAWrappedAdapter(t *testing.T) {
	inner := &fakeHarness{dirs: []string{"/tmp/alpha"}}
	b, _ := newReconcileBot(t, harnessWithoutResume{inner})

	if got := b.pi.LastDir(4242); got != "" {
		t.Fatalf("LastDir through the wrapper = %q, want the empty answer from the fake", got)
	}
	if got := b.pi.ProjectDirs(); len(got) != 1 || got[0] != "/tmp/alpha" {
		t.Fatalf("ProjectDirs through the wrapper = %v", got)
	}
	if err := b.pi.SendPrompt(context.Background(), 4242, "/tmp/alpha", "keep working", nil, nil); err != nil {
		t.Fatalf("SendPrompt through the wrapper: %v", err)
	}
	if len(inner.promptCalls) != 1 || inner.promptCalls[0].text != "keep working" {
		t.Fatalf("the prompt did not reach the adapter behind the wrapper: %+v", inner.promptCalls)
	}
	if _, ok := b.pi.(agent.Resumer); ok {
		t.Fatal("the wrapper leaked the resume capability it was meant to hide")
	}
	if _, ok := b.pi.(pi.ServiceRestarter); ok {
		t.Fatal("the wrapper leaked the restart capability it was meant to hide")
	}
}
