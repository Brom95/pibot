package pi

import (
	"strings"
	"testing"
)

// TestSavedAttachmentsReachTheAgentAsPathsIs the carriage half of the scenario "A notice about saved
// attachments". The fact this tree actually acts on is that a document the reader sent was written to disk
// before the agent saw it, and the agent has to be able to open it: so the paths cross, in the agent-facing
// message the adapter composes, and nothing is invented for the reader.
//
// Two rules are pinned here. The paths arrive whole and in order, because an agent that is told a file was
// saved and is not told where cannot act on the sentence. And the words around them name no transport:
// the adapter's own prose is read by pi, and a transport name inside it is an assumption about how the
// reader reached the daemon - which is exactly what 14.x refuses, and what TestNoTransportNameIsSpelledAs
// ProseOnTheAgentSideOrTheCore in internal/app now guards across the whole tree.
func TestSavedAttachmentsReachTheAgentAsPaths(t *testing.T) {
	message := AgentFacingMessage("read the document I sent", []string{"/tmp/attachments/one.pdf", "/tmp/attachments/two.txt"})

	for _, path := range []string{"/tmp/attachments/one.pdf", "/tmp/attachments/two.txt"} {
		if !strings.Contains(message, path) {
			t.Fatalf("the saved attachment path %q never reached the agent: %q", path, message)
		}
	}
	if strings.Index(message, "/tmp/attachments/one.pdf") > strings.Index(message, "/tmp/attachments/two.txt") {
		t.Fatalf("the paths arrived out of the order the reader sent them: %q", message)
	}
	if !strings.Contains(message, "read the document I sent") {
		t.Fatalf("the attachment note displaced the reader's own words: %q", message)
	}
	// The note itself, not the message: the [telegram] marker the adapter prefixes is a carried
	// value and a different question (row 14.6 names it). What this test owns is the sentence the adapter
	// composes about the saved file.
	note := message[strings.Index(message, "Attachments"):]
	if note == message {
		t.Fatalf("no attachment note was composed at all: %q", message)
	}
	if strings.Contains(strings.ToLower(note), "telegram") {
		t.Fatalf("the attachment note names a transport (%q): the adapter would be assuming how the reader arrived", note)
	}
}
