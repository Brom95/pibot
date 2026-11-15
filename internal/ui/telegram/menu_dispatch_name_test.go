package telegram

import (
	"github.com/brom/pibot/internal/telegram"
	"testing"
)

// TestTheBridgesOwnDispatchNameIsDeclaredByTheInterface closes the one command name this bridge
// still holds as its own constant: /restart is answered by the bridge and registered by the
// menu, and the two spellings must not be allowed to drift apart into a control the reader taps
// and nothing answers, or an advertised name the bridge does not recognise. The rest of the
// bridge's callback and command spelling belongs to row 4.3.
func TestTheBridgesOwnDispatchNameIsDeclaredByTheInterface(t *testing.T) {
	declared := map[string]bool{}
	for _, c := range append(telegram.HomeCommands(), telegram.SessionCommands()...) {
		declared[c.Command] = true
	}
	if !declared[restartCommandName] {
		t.Fatalf("the bridge answers /%s while the interface advertises something else: %v", restartCommandName, declared)
	}
}
