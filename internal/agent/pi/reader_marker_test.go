package pi

import (
	"testing"
)

// TestTextTheAgentSideHandsPiNamesNoTransport is 14.6's red step, and the Master answered the
// decision it rests on at 19:18:33 on 2026-11-04 (dialog token 7, option 1): a transport fact stays
// with the concrete interface side, so the agent is not told which interface its reader arrived on.
// The marker this adapter stamped in front of a reader's words named Telegram in plain text, and pi
// both read it and stored it in its own session record - an assumption about one transport written
// into text another reader would later have to un-say. The check runs on what leaves the package
// rather than on a constant name, because what pi is given is the text: no word in it may name a
// transport. The command path is checked in the same breath because that is the other half of why
// the marker exists at all - pi reads a leading "/" as its own command.
func TestTextTheAgentSideHandsPiNamesNoTransport(t *testing.T) {
	got := AgentFacingMessage("Проверяющий текст", nil)
	if got != "[reader] Проверяющий текст" {
		t.Errorf("AgentFacingMessage = %q, want the reader marker followed by the reader's words", got)
	}
	command := AgentFacingMessage("/help", nil)
	if command != "/help" {
		t.Errorf("AgentFacingMessage for a command = %q, want the command untouched so pi keeps its own detection", command)
	}
}
