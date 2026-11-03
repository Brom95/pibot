package manager

import (
	"bytes"
	"context"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/ui"
)

// Row 5.2 is the centre answering the interface side of the seam rather than the bridge being
// reached into. What is verified here is what the row states: the compile-time assertions in
// centre.go, the asks the centre can answer from components it already holds, and - because an
// empty answer is the failure this change exists to stop - the asks it cannot answer yet, refused
// with the capability they need and the task that moves it, said once rather than on every call.

// recordingReporter stands for the bus the centre publishes run events onto: it records what an
// adapter pushed in, which is the only thing the adapter is allowed to do.
type recordingReporter struct {
	events []contract.Event
}

func (r *recordingReporter) Report(_ context.Context, _ contract.ConversationID, ev contract.Event) error {
	r.events = append(r.events, ev)
	return nil
}

func TestACentreIsWhatTheInterfaceAsksThroughAndWhatAnAdapterReportsInto(t *testing.T) {
	bus := &recordingReporter{}
	centre := NewCentre(NewBindings(), mustDetailStore(t), bus)

	// The seam is satisfied by the centre itself, not by a hand-written adapter standing in for
	// it: taking the value as the interface type is the runtime half of the compile-time assertion.
	var host ui.Host = centre
	var door agent.Reporter = centre
	if host == nil || door == nil {
		t.Fatal("the centre is not the seam value")
	}
	if err := door.Report(context.Background(), contract.ConversationIDFromInt64(42), contract.Event{Kind: contract.RunStart}); err != nil {
		t.Fatalf("an adapter's report into the centre failed: %v", err)
	}
	if len(bus.events) != 1 {
		t.Fatalf("the centre took %d adapter reports where it should have carried 1 to the bus", len(bus.events))
	}
}

func mustDetailStore(t *testing.T) *DetailStore {
	t.Helper()
	ds, err := LoadDetailStore("")
	if err != nil {
		t.Fatalf("cannot build the verbosity store the centre answers with: %v", err)
	}
	return ds
}

func TestTheCentreAnswersTheVerbosityAskWithItsOwnStreamAndLevelVocabulary(t *testing.T) {
	centre := NewCentre(NewBindings(), mustDetailStore(t), &recordingReporter{})
	rows, err := centre.Details(context.Background(), contract.ConversationIDFromInt64(42))
	if err != nil {
		t.Fatalf("Details refused: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("the centre answered %d verbosity rows where its own store holds two streams: %v", len(rows), rows)
	}
	wantStreams := map[string]bool{StreamThinking: true, StreamToolAction: true}
	for _, row := range rows {
		if !wantStreams[row.Stream] {
			t.Fatalf("the centre named stream %q, which is not one of the streams it holds: %v", row.Stream, rows)
		}
		if strings.Join(row.Levels, ",") != strings.Join([]string{string(DetailOff), string(DetailSummary), string(DetailFull)}, ",") {
			t.Fatalf("the centre offered levels %v, which are not the names its own store recognises", row.Levels)
		}
		if row.Active == "" {
			t.Fatalf("the centre named no level in force for stream %q: %v", row.Stream, rows)
		}
	}
}

func TestTheCentreSetsALevelAndRefusesAnUnknownOneByNameRatherThanDefaultingIt(t *testing.T) {
	centre := NewCentre(NewBindings(), mustDetailStore(t), &recordingReporter{})
	if err := centre.SetDetail(context.Background(), contract.ConversationIDFromInt64(42), StreamToolAction, string(DetailFull)); err != nil {
		t.Fatalf("SetDetail refused a level the store knows: %v", err)
	}
	err := centre.SetDetail(context.Background(), contract.ConversationIDFromInt64(42), StreamToolAction, "verbose")
	if err == nil {
		t.Fatal("the centre accepted a level name it does not know, which is how a setting starts meaning something other than what a reader wrote")
	}
	if !strings.Contains(err.Error(), "verbose") || !strings.Contains(err.Error(), string(DetailFull)) {
		t.Fatalf("the refusal does not name what was asked and what the centre knows: %v", err)
	}
	rows, err := centre.Details(context.Background(), contract.ConversationIDFromInt64(42))
	if err != nil {
		t.Fatalf("Details refused: %v", err)
	}
	for _, row := range rows {
		if row.Stream == StreamToolAction && row.Active != string(DetailFull) {
			t.Fatalf("the refused change still moved the level in force to %q", row.Active)
		}
	}
}

func TestAnAskWhoseCapabilityTheCentreDoesNotHoldIsRefusedWithThatCapabilityAndTheTask(t *testing.T) {
	centre := NewCentre(NewBindings(), mustDetailStore(t), &recordingReporter{})
	asks := []string{"Menu", "Screens", "Sessions", "ForgetSession", "Submit", "StartRun", "EndRun", "Pressed", "StatusChoices", "SetStatusChoice"}
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	_, screensErr := centre.Screens(context.Background(), contract.ConversationIDFromInt64(42))
	_, sessionsErr := centre.Sessions(context.Background(), contract.ConversationIDFromInt64(42))
	_, statusErr := centre.StatusChoices(context.Background(), contract.ConversationIDFromInt64(42))
	answers := map[string]error{
		"Menu":            errOf(centre.Menu(context.Background(), contract.ConversationIDFromInt64(42))),
		"Screens":         screensErr,
		"Sessions":        sessionsErr,
		"ForgetSession":   centre.ForgetSession(context.Background(), contract.ConversationIDFromInt64(42), "session-handle"),
		"Submit":          centre.Submit(context.Background(), contract.ConversationIDFromInt64(42), "what a reader said", nil),
		"StartRun":        centre.StartRun(context.Background(), contract.ConversationIDFromInt64(42)),
		"EndRun":          centre.EndRun(context.Background(), contract.ConversationIDFromInt64(42), contract.RunRef("run-1")),
		"Pressed":         centre.Pressed(context.Background(), contract.ConversationIDFromInt64(42), ui.CallbackKey("dlg:1:1")),
		"StatusChoices":   statusErr,
		"SetStatusChoice": centre.SetStatusChoice(context.Background(), contract.ConversationIDFromInt64(42), ui.CallbackKey("statusline:thinking"), "off"),
	}
	for _, ask := range asks {
		err := answers[ask]
		if err == nil {
			t.Fatalf("%s answered without an error: an ask whose capability lives elsewhere must be refused rather than answered with emptiness", ask)
		}
		text := err.Error()
		if !strings.Contains(text, ask) || !strings.Contains(text, "; ") {
			t.Fatalf("%s refused without naming the ask and the task that ends the gap: %v", ask, err)
		}
	}
	recorded := buf.String()
	if strings.Count(recorded, "the centre cannot answer Menu") != 1 {
		t.Fatalf("the refusal of Menu was announced %d times in the journal, where an ask that is refused on every delivery should be said once: %q", strings.Count(recorded, "the centre cannot answer Menu"), recorded)
	}
	if !strings.Contains(recorded, "the centre cannot answer Submit") {
		t.Fatalf("the journal does not carry the gap this centre has, so a reader of the log sees only the symptom: %q", recorded)
	}
}

func errOf(_ ui.Menu, err error) error { return err }
