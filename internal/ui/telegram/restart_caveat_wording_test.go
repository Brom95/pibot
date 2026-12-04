package telegram

// The interface half of row 6.3 of restart-ends-the-host-and-stop-ends-the-bridge: when the emergency restart
// did not rebuild the binary, the conversation is told so and hears the door own reason, not a sentence this
// layer invented about a deployment it knows nothing about.

import (
	"strings"
	"testing"
)

func TestTheRebootCaveatNamesTheBinaryTheReaderIsGettingBack(t *testing.T) {
	line := Failure(RebootBinaryNotRebuilt, "this deployment cannot rebuild it: no directory recorded")
	if !strings.Contains(line, "The binary was not rebuilt") {
		t.Fatalf("the line does not say the plain fact: %q", line)
	}
	if !strings.Contains(line, "this deployment cannot rebuild it: no directory recorded") {
		t.Fatalf("the door own reason never reached the chat: %q", line)
	}
	if strings.Contains(line, ReasonSlot) {
		t.Fatalf("the reason slot was never filled: %q", line)
	}
}
