package manager

import (
	"path/filepath"
	"testing"
)

// Row 4.1 of send-each-block-as-its-own-message: the delivery cadence is a chat's setting, it defaults to
// per-block for a chat that never chose, and it lives through the state document like the statusline
// toggle does. These are the three facts that claim, stated where the document is the fact - the same
// ground centre_statusline_test.go covers for the status line.
//
// The empty field matters on its own: a record written before the cadence existed is not a record of a
// chat that chose nothing, and reading it as one would make every existing chat a chat configured to
// nothing at all.

func TestCadenceModeOfAChatThatNeverChoseIsTheDefault(t *testing.T) {
	fresh := NewChatState()
	if got := fresh.DeliveryCadence(); got != CadenceDefault {
		t.Fatalf("a chat that never chose is answered %q, want the default %q", got, CadenceDefault)
	}
	// The default is the cadence the reader asked for on 2026-11-10, stated once for the state record,
	// the centre and the bridge to read.
	if CadenceDefault != CadenceEachBlock {
		t.Fatalf("the default cadence is %q; the reader asked for every block as a message of its own", CadenceDefault)
	}
	// A record written before the cadence was a setting carries an empty field.
	before := &ChatState{}
	if got := before.DeliveryCadence(); got != CadenceDefault {
		t.Fatalf("a record that predates the cadence is answered %q, want the default %q", got, CadenceDefault)
	}
	if CadenceDefault == Cadence("") {
		t.Fatal("the default cadence is the empty string, which is also the mark of a record that holds nothing")
	}
}

func TestCadenceModeIsTheOnlyCadenceTheCentreHolds(t *testing.T) {
	for _, cadence := range Cadences() {
		if _, ok := ParseCadence(string(cadence)); !ok {
			t.Fatalf("the cadence the menu lists, %q, is refused by the centre's own parse", cadence)
		}
	}
	for _, name := range []string{"", "each-block", "30s", "EVERYTHING", "windows "} {
		if got, ok := ParseCadence(name); ok {
			t.Fatalf("the centre accepted %q as %q; a name the menu never sends must be named back as unknown", name, got)
		}
	}
}

func TestCadenceModeSurvivesTheStateDocument(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-state.json")
	store := NewStateStore(path)
	const chat int64 = 4242

	states := map[int64]*ChatState{chat: NewChatState(), 4243: NewChatState()}
	states[chat].SetCadence(CadenceWindows)
	if err := store.Save(states); err != nil {
		t.Fatalf("the state document could not be written: %v", err)
	}

	// A different process reads the same document: the cadence the reader chose is still the cadence
	// that chat gets, and a chat that chose nothing still gets the default.
	restarted := NewStateStore(path)
	loaded, err := restarted.Load()
	if err != nil {
		t.Fatalf("the state document could not be read back: %v", err)
	}
	if got := loaded[chat].DeliveryCadence(); got != CadenceWindows {
		t.Fatalf("the chat the reader switched to windows reads back as %q", got)
	}
	if got := loaded[4243].DeliveryCadence(); got != CadenceDefault {
		t.Fatalf("a chat that chose nothing reads back as %q, want the default %q", got, CadenceDefault)
	}
	// A cadence is not a setting that leaks into its neighbours: the same document carries the chat's
	// other settings, and switching the delivery cadence changes none of them.
	if loaded[chat].StatusLineEnabled != loaded[4243].StatusLineEnabled {
		t.Fatalf("choosing a delivery cadence moved the statusline setting with it: %v vs %v",
			loaded[chat].StatusLineEnabled, loaded[4243].StatusLineEnabled)
	}
}
