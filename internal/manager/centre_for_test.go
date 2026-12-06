package manager

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestACentreRaisedOverTheOrchestrationAnswersTheDetailAsksFromTheSameStore is the proof the seam is not
// a second answer: a centre raised by NewCentreFor over a running orchestration reaches the verbosity
// store that orchestration holds, in both directions. A level set through the settings port is what the
// seam's ask answers, and a level set through the seam is what the port answers afterwards.
//
// Fails when: NewCentreFor wires a store of its own, when the seam's answers stop following the
// orchestration's state, or when the raise forgets a door and the ask that needs it starts refusing.
func TestACentreRaisedOverTheOrchestrationAnswersTheDetailAsksFromTheSameStore(t *testing.T) {
	m := NewManager("", nil, "", 4)
	// The verbosity store arrives with the state file, which is what the composition root sets before it
	// raises the centre (app.go: centre.SetStateFile at :120, NewCentreFor at :204). Without that order
	// the raise would have nothing to point the seam's answers at, and the ask would refuse - said here so
	// the ordering is a tested fact rather than a coincidence of call sites.
	m.SetStateFile(filepath.Join(t.TempDir(), "pibot-state.json"))
	runs := NewRunLedgerStore(t.TempDir() + "/pibot-runs.json")
	centre := NewCentreFor(m, runs)
	ctx := context.Background()
	conv := contract.ConversationIDFromInt64(42)

	// Written through the orchestration's port, read through the seam.
	m.SetDetailLevel(42, StreamToolAction, DetailFull)
	rows, err := centre.Details(ctx, conv)
	if err != nil {
		t.Fatalf("the raised centre refused its own Details ask: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("Details answered %d rows, want the two streams the centre names: %+v", len(rows), rows)
	}
	var toolAction, thinking string
	for _, row := range rows {
		switch row.Stream {
		case StreamToolAction:
			toolAction = row.Active
		case StreamThinking:
			thinking = row.Active
		}
	}
	if toolAction != string(DetailFull) {
		t.Errorf("the seam answered the tool-action stream %q, want %q set through the port", toolAction, string(DetailFull))
	}
	if thinking != string(DetailOff) {
		t.Errorf("the seam answered the thinking stream %q, want the off default the store holds", thinking)
	}

	// Written through the seam, read through the orchestration's port.
	if err := centre.SetDetail(ctx, conv, StreamThinking, string(DetailSummary)); err != nil {
		t.Fatalf("the raised centre refused its own SetDetail ask: %v", err)
	}
	if got := m.DetailLevels(42).Thinking; got != DetailSummary {
		t.Errorf("the port reads %q after the seam set it, want %q: two stores, or one of them not wired", got, DetailSummary)
	}

	// The doors are handed by the raise, not left for a caller to remember: the command ask answers with
	// the orchestration's own (unwarmed, so empty) answer instead of refusing for a missing door.
	menu, err := centre.Menu(ctx, conv)
	if err != nil {
		t.Fatalf("the raised centre refused Menu, which means the raise left a door unhanded: %v", err)
	}
	if len(menu.Entries) != 0 {
		t.Errorf("an unwarmed conversation answered %d commands, want none: %+v", len(menu.Entries), menu.Entries)
	}

	// And the run record the raise was handed is the one the seam writes into.
	if err := centre.StartRun(ctx, conv); err != nil {
		t.Fatalf("StartRun refused with a run record handed by the raise: %v", err)
	}
	if !runs.HasOpenRun(conv) {
		t.Error("StartRun did not open the run in the record the raise was handed")
	}
	if err := centre.EndRun(ctx, conv, contract.RunRef("interface-run-1")); err != nil {
		t.Fatalf("EndRun refused an open run: %v", err)
	}
	if runs.HasOpenRun(conv) {
		t.Error("EndRun left the run open in the record")
	}
}

// TestACentreRaisedBeforeTheStateFileRefusesTheAsksThatNeedTheStore states the ordering the daemon must
// keep, from the other side: raise the seam over an orchestration that has no verbosity store yet, and
// the detail asks refuse with their reason instead of inventing a store or answering with defaults.
//
// Fails when: a centre raised too early answers a detail ask, or refuses without saying what is missing.
func TestACentreRaisedBeforeTheStateFileRefusesTheAsksThatNeedTheStore(t *testing.T) {
	centre := NewCentreFor(NewManager("", nil, "", 4), nil)
	_, err := centre.Details(context.Background(), contract.ConversationIDFromInt64(42))
	if err == nil {
		t.Fatal("a centre raised before any verbosity store existed answered the detail ask")
	}
	if !strings.Contains(err.Error(), "no verbosity store") {
		t.Errorf("the refusal %q does not name what is missing", err.Error())
	}
}

// TestANilRunRecordIsStillADoorHandedCentre makes one boundary explicit rather than leaving it to be
// discovered: a centre raised without a run record is still a centre, and the asks that need the record
// refuse by name instead of answering as if a run had been opened.
//
// Fails when: a raised centre with no run record answers StartRun or EndRun with success.
func TestANilRunRecordIsStillADoorHandedCentre(t *testing.T) {
	centre := NewCentreFor(NewManager("", nil, "", 4), nil)
	ctx := context.Background()

	if err := centre.StartRun(ctx, contract.ConversationIDFromInt64(42)); err == nil {
		t.Error("StartRun answered without a run record to open a run in")
	}
	if err := centre.EndRun(ctx, contract.ConversationIDFromInt64(42), contract.RunRef("x")); err == nil {
		t.Error("EndRun answered without a run record to close a run in")
	}
}
