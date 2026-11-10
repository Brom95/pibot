package pi

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/manager"
)

// The cadence seam: the bridge asks the centre how one chat wants its run delivered, and the centre
// answers out of the state it already keeps. Row 4.1 of send-each-block-as-its-own-message.

func TestCadenceModeAnswersTheDefaultForAChatThatNeverChose(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(t.TempDir(), "pibot-state.json"))

	if got := m.CadenceMode(4242); got != manager.CadenceDefault {
		t.Fatalf("a chat that never chose is answered %q, want the centre's own default %q", got, manager.CadenceDefault)
	}
	if err := m.SetCadenceMode(4242, string(manager.CadenceWindows)); err != nil {
		t.Fatalf("the reader's tap could not store windows: %v", err)
	}
	if got := m.CadenceMode(4242); got != manager.CadenceWindows {
		t.Fatalf("after the tap the same chat is answered %q", got)
	}
	if err := m.SetCadenceMode(4242, string(manager.CadenceEachBlock)); err != nil {
		t.Fatalf("the reader's tap back could not store each block: %v", err)
	}
	if got := m.CadenceMode(4242); got != manager.CadenceEachBlock {
		t.Fatalf("after the second tap the same chat is answered %q", got)
	}
	// A chat the reader never touched keeps the default while another chat is configured.
	if got := m.CadenceMode(9999); got != manager.CadenceDefault {
		t.Fatalf("configuring one chat moved another chat's cadence to %q", got)
	}
}

func TestCadenceModeRefusesANameTheCentreDoesNotHold(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(t.TempDir(), "pibot-state.json"))
	const chat int64 = 4243

	err := m.SetCadenceMode(chat, "every-ten-seconds")
	if err == nil {
		t.Fatal("the centre accepted a cadence it does not hold; the reader would be shown a setting nothing reads")
	}
	if !strings.Contains(err.Error(), "every-ten-seconds") {
		t.Errorf("the refusal does not name the value it was given: %v", err)
	}
	if got := m.CadenceMode(chat); got != manager.CadenceDefault {
		t.Fatalf("a refused cadence changed the chat's setting to %q", got)
	}
}
