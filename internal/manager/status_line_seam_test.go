package manager

import (
	"path/filepath"
	"testing"
)

// TestTheStatusLineNameIsOnePathAndAnUnknownNameIsRefused is the seam-level cover for the one spelling of
// the element switch. It used to be named for two: the bridge read a status line through
// StatusLineOption and wrote it through SetStatusLineOption in some places, and through
// StatusLineVisibility and SetStatusLineVisibility in others. Those names had been separate copies of the
// same switch, so they could disagree about what "context" means, and one setter accepted a name that
// held nothing; the consolidation made them one path, and the debt slice of row 5.2 (2026-11-15) removed
// the bridge's second spelling, which by then was a two-line delegation to the first. One name for one
// ask is what this test now holds, and the assertions are the ones the two-name version made.
//
// The defaults a reader gets before choosing anything are asserted here too, because they
// are the centre's now and a chat with no record is the common case, not an edge case.
func TestTheStatusLineNameIsOnePathAndAnUnknownNameIsRefused(t *testing.T) {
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

	if err := m.SetStatusLineVisibility(chat, "context", false); err != nil {
		t.Fatalf("hiding the context element failed: %v", err)
	}
	if m.StatusLineVisibility(chat, "context") {
		t.Fatal("the element hidden under one name is still visible under the other")
	}
	if m.StatusLineVisibility(chat, "context") {
		t.Fatal("the two names disagree about the same element")
	}
	// How a chat that never configured anything must look is known in advance: one setting
	// for every chat, so a record written while binding a project starts from the
	// documented shape, not from an empty one. An element the reader hid stays hidden; an
	// element the reader never touched stays visible.
	if !m.StatusLineVisibility(chat, "tokens") {
		t.Fatal("the reader hid one element and the elements they never touched went hidden with it")
	}
	if !m.StatusLineVisibility(chat, "state") || !m.StatusLineVisibility(chat, "project") {
		t.Fatal("a record written by a settings press starts with elements hidden that nobody hid")
	}
	if !m.StatusLineEnabled(chat) {
		t.Fatal("a chat that never turned its status line off has it off")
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
	if err := m.SetStatusLineVisibility(chat, "model", true); err == nil {
		t.Fatal("the other name accepted an element the daemon does not have in silence")
	}
	if err := m.SetStatusLinePosition(chat, "state", "middle"); err == nil {
		t.Fatal("a position that is neither header nor footer was accepted")
	}
	if got := m.StatusLinePosition(chat, "state"); got != "footer" {
		t.Fatalf("the refused position still moved the element to %q", got)
	}

}
