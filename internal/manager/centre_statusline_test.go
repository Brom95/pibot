package manager

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/ui"
)

// Row 5.2 asks the centre to answer the statusline half of the seam from the state it already
// holds. Row 5.1 moved the per-chat document here (ChatState, its ten statusline fields, and
// StateStore over the same keys the running daemon writes), and what the facade refused to answer
// was still the settings a reader changes through the menu. These tests are what that row is
// measured by: an ask that answers out of the centre's own store, a change that outlives the
// process that made it, and a name the centre does not know refused instead of stored.
//
// The shape of the answer is deliberately state-only. A callback key is how an interface hands a
// tap back to itself, and Telegram's rule (1 to 64 bytes of UTF-8) belongs to the interface layer
// that owns the transport, so the centre names the parts of a reader's status line and their
// settings, and the button that changes one is composed by whoever shows the menu.

func statuslineTestCentre(t *testing.T, chatID int64) (*Centre, *StateStore) {
	t.Helper()
	store := NewStateStore(filepath.Join(t.TempDir(), "pibot-state.json"))
	centre := NewCentre(NewBindings(), mustDetailStore(t), &recordingReporter{}).WithChatState(store)
	if centre == nil {
		t.Fatalf("WithChatState returned no centre")
	}
	return centre, store
}

func statuslineConv(chatID int64) contract.ConversationID {
	return contract.ConversationIDFromInt64(chatID)
}

// 1. The centre answers with the parts and the order it already owns.
func TestTheCentreAnswersStatuslineSettingsOutOfItsOwnChatState(t *testing.T) {
	centre, _ := statuslineTestCentre(t, 77)
	got, err := centre.StatusSettings(context.Background(), statuslineConv(77))
	if err != nil {
		t.Fatalf("StatusSettings refused: %v", err)
	}
	if !got.Enabled {
		t.Errorf("the centre answered a conversation's status line as switched off; the state it holds defaults to shown")
	}
	want := StatusElements()
	if len(got.Elements) != len(want) {
		t.Fatalf("the centre answered %d statusline parts, it holds %d: %v", len(got.Elements), len(want), want)
	}
	for i, element := range want {
		gotElement := got.Elements[i]
		if gotElement.Name != string(element) {
			t.Errorf("part %d of the answer is %q, the centre's own order says %q", i, gotElement.Name, element)
		}
		if !gotElement.Visible {
			t.Errorf("part %q is answered as hidden; the state it holds defaults to shown", element)
		}
		if gotElement.Position != string(PositionFooter) {
			t.Errorf("part %q is answered at %q, the state it holds defaults to %q", element, gotElement.Position, PositionFooter)
		}
	}
}

// 2. A setting the centre changed is still there when a different process reads the same document.
// This is the whole reason the seam asks the centre instead of keeping the answer in the interface:
// internal/ui/telegram may import internal/ui and internal/contract and nothing else, so an
// interface layer cannot hold a file-backed store, and a choice a reader made has to outlive the
// process that read it.
func TestAStatuslineSettingTheCentreChangedIsStillThereForTheNextProcess(t *testing.T) {
	centre, store := statuslineTestCentre(t, 91)
	ctx := context.Background()
	conv := statuslineConv(91)
	if err := centre.SetStatusEnabled(ctx, conv, false); err != nil {
		t.Fatalf("SetStatusEnabled refused: %v", err)
	}
	if err := centre.SetStatusElementVisibility(ctx, conv, "project", false); err != nil {
		t.Fatalf("SetStatusElementVisibility refused: %v", err)
	}
	if err := centre.SetStatusElementPosition(ctx, conv, "context", "header"); err != nil {
		t.Fatalf("SetStatusElementPosition refused: %v", err)
	}

	restarted := NewCentre(NewBindings(), mustDetailStore(t), &recordingReporter{}).WithChatState(NewStateStore(store.Path()))
	restarted.Bindings().Replace(mustReloadChats(t, store))
	got, err := restarted.StatusSettings(ctx, conv)
	if err != nil {
		t.Fatalf("the restarted centre refused StatusSettings: %v", err)
	}
	if got.Enabled {
		t.Errorf("the restarted centre answered the status line as shown; the reader switched it off before the process ended")
	}
	settings := map[string]ui.StatusElementState{}
	for _, element := range got.Elements {
		settings[element.Name] = element
	}
	if len(got.Elements) != len(StatusElements()) {
		t.Fatalf("the restarted centre answered %d parts, the document holds %d", len(got.Elements), len(StatusElements()))
	}
	if settings["project"].Visible {
		t.Errorf("the part the reader hid is answered as shown after a restart: %+v", settings["project"])
	}
	if settings["context"].Position != string(PositionHeader) {
		t.Errorf("the part the reader moved above the message is answered at %q after a restart", settings["context"].Position)
	}
	for _, name := range []string{"state", "tokens", "session"} {
		if !settings[name].Visible || settings[name].Position != string(PositionFooter) {
			t.Errorf("the part %q changed while the reader was changing another one: %+v", name, settings[name])
		}
	}
}

func mustReloadChats(t *testing.T, store *StateStore) map[int64]*ChatState {
	t.Helper()
	chats, err := store.Load()
	if err != nil {
		t.Fatalf("the state document the centre wrote cannot be read back: %v", err)
	}
	return chats
}

// 3. A name the centre does not know is refused with the names it does, and nothing is changed.
// The element names and the position words are the centre's vocabulary (StatusElements,
// StatusPositions), so a misspelled name is not stored under a name that happens to be free: a
// setting quietly kept where nothing reads it is how a configuration stops meaning what it says.
func TestAStatuslineAskRefusesANameTheCentreDoesNotKnowAndChangesNothing(t *testing.T) {
	centre, _ := statuslineTestCentre(t, 42)
	ctx := context.Background()
	conv := statuslineConv(42)

	err := centre.SetStatusElementVisibility(ctx, conv, "progress-bar", false)
	if err == nil {
		t.Fatalf("the centre accepted a part of a status line it does not hold, and would have kept it where nothing reads it")
	}
	if !strings.Contains(err.Error(), "progress-bar") || !strings.Contains(err.Error(), "project") {
		t.Errorf("the refusal does not name both what was asked and the names the centre knows: %v", err)
	}
	err = centre.SetStatusElementPosition(ctx, conv, "state", "middle")
	if err == nil {
		t.Fatalf("the centre accepted a position it does not hold")
	}
	if !strings.Contains(err.Error(), "header") || !strings.Contains(err.Error(), "footer") {
		t.Errorf("the refusal does not name the positions the centre knows: %v", err)
	}

	got, err := centre.StatusSettings(ctx, conv)
	if err != nil {
		t.Fatalf("StatusSettings refused after a refusal: %v", err)
	}
	for _, element := range got.Elements {
		if !element.Visible || element.Position != string(PositionFooter) {
			t.Errorf("a refused ask still changed the state: %+v", element)
		}
	}
	if !got.Enabled {
		t.Errorf("a refused ask switched the status line off: %+v", got)
	}
}

// 4. A centre built without the state document says so instead of answering with defaults a
// reader could never change: a silent empty or default answer is the failure this row exists to
// avoid, because the reader would be shown a menu that cannot keep anything.
func TestACentreWithoutTheChatStateDocumentSaysItCannotHoldAStatuslineChoice(t *testing.T) {
	centre := NewCentre(NewBindings(), mustDetailStore(t), &recordingReporter{})
	conv := statuslineConv(7)
	got, err := centre.StatusSettings(context.Background(), conv)
	if err == nil {
		t.Fatalf("a centre with no state document answered statusline settings anyway: %+v", got)
	}
	if !strings.Contains(err.Error(), "status line") && !strings.Contains(err.Error(), "statusline") {
		t.Errorf("the refusal does not name what it cannot answer: %v", err)
	}
	err = centre.SetStatusElementVisibility(context.Background(), conv, "project", false)
	if err == nil {
		t.Fatalf("a centre with no state document accepted a statusline change it cannot keep")
	}
}

// 5. A conversation the reader never touched is answered, not refused: the document holds a
// default state for a chat rather than nothing at all, so opening the menu on a fresh conversation
// shows what would happen rather than an error.
func TestAConversationNobodyConfiguredIsAnsweredFromTheDefaultsTheCentreHolds(t *testing.T) {
	centre, _ := statuslineTestCentre(t, 5)
	got, err := centre.StatusSettings(context.Background(), statuslineConv(5))
	if err != nil {
		t.Fatalf("StatusSettings refused a conversation nobody configured: %v", err)
	}
	if !got.Enabled || len(got.Elements) != len(StatusElements()) {
		t.Fatalf("a fresh conversation was not answered from the defaults: %+v", got)
	}
	// An identity that is not a decimal chat number is a caller's bug rather than a chat with no
	// settings: ConversationID is a name, and Int64 reports which names came from a chat at all, so a
	// centre that keyed state by it would keep a reader's setting under a name nothing can read back.
	if _, err := centre.StatusSettings(context.Background(), contract.ConversationID("session-handle")); err == nil {
		t.Errorf("a conversation identity that is not a chat number was accepted: the centre keys a reader's settings by a chat")
	}
}
