package pi

import (
	"path/filepath"
	"testing"
)

// TestTheTwoStatusLineNamesAreOnePathAndAnUnknownNameIsRefused is the seam-level cover
// for the consolidation: the bridge reads a status line through StatusLineOption and
// writes it through SetStatusLineOption in some places, and through StatusLineVisibility
// and SetStatusLineVisibility in others. Those names used to be separate copies of the
// same element switch, so they could disagree about what "context" means, and one setter
// accepted a name that held nothing.
//
// The defaults a reader gets before choosing anything are asserted here too, because they
// are the centre's now and a chat with no record is the common case, not an edge case.
func TestTheTwoStatusLineNamesAreOnePathAndAnUnknownNameIsRefused(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(t.TempDir(), "pibot-state.json"))
	const chat int64 = 4242

	if !m.StatusLineEnabled(chat) {
		t.Fatal("a chat that never touched the settings menu has its status line off")
	}
	if !m.StatusLineVisibility(chat, "context") {
		t.Fatal("an element is hidden in a chat that never hid it")
	}
	if got := m.StatusLinePosition(chat, "state"); got != "footer" {
		t.Fatalf("a chat that never moved an element put it at %q; want footer", got)
	}

	if err := m.SetStatusLineOption(chat, "context", false); err != nil {
		t.Fatalf("hiding the context element failed: %v", err)
	}
	if m.StatusLineVisibility(chat, "context") {
		t.Fatal("the element hidden under one name is still visible under the other")
	}
	if m.StatusLineOption(chat, "context") {
		t.Fatal("the two names disagree about the same element")
	}
	// Pinned, not praised: once a chat has a record, that record reports what it holds,
	// so an element the reader never touched reads as hidden. The documented default
	// (status line on, every element visible) only applies while the chat has no record
	// at all, and binding a project writes one. internal/pi/state_golden_test.go shows the
	// same shape in the live document for a chat that never configured anything. Changing
	// this is a decision about what a chat that never chose should display, recorded as
	// open in openspec/changes/layered-module-architecture/tasks.md rather than made here.
	if m.StatusLineVisibility(chat, "tokens") {
		t.Fatal("a record written by one settings press reported an element it does not hold")
	}

	if err := m.SetStatusLinePosition(chat, "tokens", "header"); err != nil {
		t.Fatalf("moving an element failed: %v", err)
	}
	if got := m.StatusLinePosition(chat, "tokens"); got != "header" {
		t.Fatalf("the reader moved an element to the header and it reads back at %q", got)
	}
	if got := m.StatusLinePosition(chat, "project"); got != "footer" {
		t.Fatalf("an element the reader never moved sits at %q", got)
	}

	if err := m.SetStatusLineVisibility(chat, "model", true); err == nil {
		t.Fatal("an element the daemon does not have was accepted in silence")
	}
	if err := m.SetStatusLineOption(chat, "model", true); err == nil {
		t.Fatal("the other name accepted an element the daemon does not have in silence")
	}
	if err := m.SetStatusLinePosition(chat, "state", "middle"); err == nil {
		t.Fatal("a position that is neither header nor footer was accepted")
	}
	if got := m.StatusLinePosition(chat, "state"); got != "footer" {
		t.Fatalf("the refused position still moved the element to %q", got)
	}
	if m.StatusLineEnabled(chat) {
		t.Fatal("a record created by a settings press reads as on; today only a missing record reads as on")
	}
}
