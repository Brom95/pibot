package telegram

// A menu the reader never sees is a menu that was never registered, however correct its contents are.
//
// The measurement is in internal/telegram/command_scope_test.go: on 2026-11-08 the live bot held the curated
// 19 commands in the `default` scope and a foreign list of 20 emoji-described entries in `all_private_chats`,
// and a private chat resolves `all_private_chats` before it ever looks at `default`. Every registration
// `command-menu-carries-this-project` had built went to `default`, so the reader's answer to «is the list now
// your project's commands?» was correctly «no» while the journal he could not read said the offer was right.
//
// These tests hold the bridge's half of the fix: the offer is written to every scope the transport says a
// reader can be read in, the scope that shadows the rest is written first, and the narrowed fallback - the
// path that exists precisely so a refusal does not leave the reader with a stale menu - is written there too.

import (
	"context"
	"github.com/brom/pibot/internal/telegram"
	"testing"
)

// menuOffers counts the times the bridge offered a menu, however many scopes each offer was written into:
// a pass starts where the advertised scopes start, and the scope rule writes them in resolution order. Tests
// that ask "did the bridge re-ask Telegram for a list it already had" are asking about offers; the per-scope
// writes are what menu_scope_test.go holds down, and conflating the two would make every older count a lie
// about the offer rule.
func menuOffers(ft *fakeTransport) int {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	want := telegram.AdvertScopes()
	if len(want) == 0 {
		return 0
	}
	offers := 0
	for _, s := range ft.setCommandScopes {
		if s == want[0] {
			offers++
		}
	}
	return offers
}

// writtenScopes and writtenCommandsByScope read the registration record the fake transport keeps: the order
// the bridge wrote in, and the last list it wrote into each scope.
func (f *fakeTransport) writtenScopes() []telegram.CommandScope {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]telegram.CommandScope, len(f.setCommandScopes))
	copy(out, f.setCommandScopes)
	return out
}

func (f *fakeTransport) writtenCommandsByScope() map[telegram.CommandScope][]telegram.Command {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[telegram.CommandScope][]telegram.Command{}
	for i, s := range f.setCommandScopes {
		if i < len(f.setCommands) {
			out[s] = f.setCommands[i]
		}
	}
	return out
}

func commandNames(commands []telegram.Command) map[string]bool {
	names := map[string]bool{}
	for _, c := range commands {
		names[c.Command] = true
	}
	return names
}

// TestTheMenuIsRegisteredInEveryScopeTheReaderCouldBeReadIn is the rule in one reading: whatever the reader is
// offered, he is offered it in every scope the transport says a chat resolves, with the same entries each time.
// One scope written and another skipped is exactly how a stale list gets to be what he sees.
func TestTheMenuIsRegisteredInEveryScopeTheReaderCouldBeReadIn(t *testing.T) {
	ft := &fakeTransport{}
	b := menuBot(t, ft, agentCommandsForFallbackTest(6)...)

	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}

	want := telegram.AdvertScopes()
	scopes := ft.writtenScopes()
	if len(scopes) != len(want) {
		t.Fatalf("the menu was written to %d scope(s) %v, want each of the %d the transport declares %v",
			len(scopes), scopes, len(want), want)
	}
	for i, s := range want {
		if scopes[i] != s {
			t.Fatalf("scope %d written is %q, want %q: the bridge writes in the order the reader's chat resolves them",
				i, scopes[i], s)
		}
	}

	perScope := ft.writtenCommandsByScope()
	first := commandNames(perScope[want[0]])
	if len(first) == 0 {
		t.Fatalf("nothing was written to %q", want[0])
	}
	for _, s := range want[1:] {
		got := commandNames(perScope[s])
		if len(got) != len(first) {
			t.Fatalf("scope %q carries %d commands while %q carries %d: a reader whose chat resolves the wider scope is offered a different menu",
				s, len(got), want[0], len(first))
		}
		for name := range first {
			if !got[name] {
				t.Fatalf("scope %q is missing %q, which %q carries", s, name, want[0])
			}
		}
	}
}

// TestTheScopeTheReaderResolvesFirstIsWrittenFirst keeps the order honest. The first write is the one that
// decides what the reader sees, so a partial failure - the second scope refused, say - has to leave the
// visible scope holding the curated list rather than the shadow that was there before.
func TestTheScopeTheReaderResolvesFirstIsWrittenFirst(t *testing.T) {
	ft := &fakeTransport{}
	b := menuBot(t, ft, agentCommandsForFallbackTest(4)...)

	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	scopes := ft.writtenScopes()
	if len(scopes) == 0 {
		t.Fatal("no scope was written at all")
	}
	if scopes[0] != telegram.ScopeAllPrivateChats {
		t.Fatalf("the first write was %q, want %q: that is the scope a private chat reads before it looks anywhere else",
			scopes[0], telegram.ScopeAllPrivateChats)
	}
}

// TestTheNarrowedMenuIsRegisteredInEveryScopeToo is the fallback path, which exists precisely because a
// refusal must not leave the reader with whatever menu was registered before. Measuring that on one scope is
// part of what kept this defect standing: a narrowed list landing in `default` while `all_private_chats`
// keeps a foreign list is a stale menu under another name.
func TestTheNarrowedMenuIsRegisteredInEveryScopeToo(t *testing.T) {
	ft := &fakeTransport{}
	ft.setCommandsRefuseAbove = 30
	b := menuBot(t, ft, agentCommandsForFallbackTest(48)...)

	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands after a refusal: %v", err)
	}
	want := telegram.AdvertScopes()
	perScope := ft.writtenCommandsByScope()
	for _, s := range want {
		final := commandNames(perScope[s])
		if len(final) == 0 {
			t.Fatalf("scope %q ended unwritten: a refusal that fixes one scope leaves the others holding the old list", s)
		}
		if len(final) > 30 {
			t.Fatalf("scope %q ends with %d commands, past what this transport refuses at %d", s, len(final), 30)
		}
		if final["tool_0"] {
			t.Fatalf("the menu left in %q still carries the agent commands the refusal was about: %v", s, final)
		}
		for _, own := range []string{"start", "help", "new", "status", "stop", "restart", "reboot"} {
			if !final[own] {
				t.Fatalf("the narrowed menu written to %q lost the interface's own /%s", s, own)
			}
		}
	}
	if got := len(ft.writtenScopes()); got != 2*len(want) {
		t.Fatalf("the refused offer and the narrowed one should each cover %d scope(s), so %d writes; saw %d",
			len(want), 2*len(want), got)
	}
}
