package bot

import (
	"context"
	"strconv"
	"testing"

	"github.com/brom/pibot/internal/contract"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/manager"
)

// TestADeliveryIdentityIsNotTheTransportOwnNumber is the red test for row 14.8.
//
// Row 14.6 decided the rule (2026-11-04, dialog token 7, option 1: the transport is known only to the
// interface). The value that crossed into agent.ResumeRequest.LastDelivery was still the number the delivery
// method returned, so the agent side held a value it could not interpret and could still recognise as a
// transport message. The bridge mints its own handle instead, the way row 12.2 mints a directory key.
//
// The transport in this harness answers a plain send with its own message identity, which is what the real
// delivery method does too (internal/telegram/response.go:19 reads it out of the answer).
func TestADeliveryIdentityIsNotTheTransportOwnNumber(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{
		cfg:  &config.Config{WorkingDir: t.TempDir()},
		tg:   ft,
		runs: manager.NewRunLedgerStore(t.TempDir() + "/delivery-identity-ledger.json"),
	}

	if err := b.SendNotifying(context.Background(), 4242, "the answer the reader gets"); err != nil {
		t.Fatalf("SendNotifying returned %v, want a delivered message", err)
	}

	got := b.runs.LastDelivery(chatRef(4242))
	if got == "" {
		t.Fatalf("the bridge recorded no delivery identity for a message it delivered")
	}
	if _, err := strconv.ParseInt(string(got), 10, 64); err == nil {
		t.Fatalf("delivery identity = %q: the bridge still records the transport's own number, and the value that crosses to the agent side is the transport's identifier (row 14.8)", got)
	}
}

// TestTheBridgeAloneReadsWhatItsDeliveryIdentityStandsFor is the other half of row 14.8: the handle means
// something to the side that minted it and nothing to anyone else. The stored value is what crosses to
// agent.ResumeRequest.LastDelivery, so the agent side receives a token it cannot read as a message.
func TestTheBridgeAloneReadsWhatItsDeliveryIdentityStandsFor(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{
		cfg:  &config.Config{WorkingDir: t.TempDir()},
		tg:   ft,
		runs: manager.NewRunLedgerStore(t.TempDir() + "/delivery-identity-ledger.json"),
	}

	if err := b.SendNotifying(context.Background(), 4242, "the answer the reader gets"); err != nil {
		t.Fatalf("SendNotifying returned %v, want a delivered message", err)
	}

	ref := b.runs.LastDelivery(chatRef(4242))
	id, ok := b.delivery.TransportID(ref)
	if !ok {
		t.Fatalf("the bridge cannot read its own delivery identity %q, which is the side it must mean something to", ref)
	}
	if id != "1" {
		t.Fatalf("delivery identity %q resolves to transport message %q, want the identity the transport returned (1)", ref, id)
	}
	if other, ok := b.delivery.TransportID(contract.DeliveryRef("d9")); ok {
		t.Fatalf("a handle this bridge never issued resolved to %q: the map answers only for handles this bridge minted", other)
	}
}

// TestTheHandleTheBridgeMintedIsWhatReachesTheAgentOnResume closes row 14.8 at the boundary it names: the
// value the agent receives for the last delivery is the bridge handle, and never the number the delivery
// method returned. The run is reopened from the ledger file the way a restarted daemon reads it.
func TestTheHandleTheBridgeMintedIsWhatReachesTheAgentOnResume(t *testing.T) {
	inner := &resumingHarness{}
	b, _ := newReconcileBot(t, inner)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")

	if err := b.SendNotifying(context.Background(), 4242, "the answer the reader got"); err != nil {
		t.Fatalf("SendNotifying returned %v, want a delivered message", err)
	}
	handle := b.runs.LastDelivery(chatRef(4242))
	if handle == "" {
		t.Fatalf("the bridge recorded no delivery identity for a message it delivered")
	}

	restarted := newRunLedger(b.runLedgerFile())
	restarted.Load()
	b.runs = restarted

	b.ReconcileRuns(context.Background())

	h := inner
	if len(h.notices) != 1 {
		t.Fatalf("resume attempts = %d, want 1", len(h.notices))
	}
	if h.notices[0].LastDelivery != handle {
		t.Fatalf("the agent got delivery %q, want the handle %q the bridge minted", h.notices[0].LastDelivery, handle)
	}
	if _, err := strconv.ParseInt(string(h.notices[0].LastDelivery), 10, 64); err == nil {
		t.Fatalf("the delivery that reached the agent is a bare number %q: a transport identity crossed the boundary (row 14.8)", h.notices[0].LastDelivery)
	}
}
