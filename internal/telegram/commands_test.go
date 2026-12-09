package telegram

import (
	"regexp"
	"strings"
	"testing"
)

// telegramCommandNameRule is Telegram's own rule for a BotCommand name, read from the Bot API:
// 1-32 characters of lowercase English letters, digits and underscores.
var telegramCommandNameRule = regexp.MustCompile(`^[a-z0-9_]{1,32}$`)

// TestDeclaredCommandSetsAreThingsTheInterfaceOwns is row 4.12's declaration half: the command
// names a Telegram reader is offered are the interface's own vocabulary, declared where the
// Telegram shape of a command lives, rather than assembled by the bridge that hands them to
// setMyCommands. The two contextual sets the daemon has always offered have to be reachable
// with no session, no agent process and no chat state, because that is the state a freshly
// restarted daemon has to rebuild a menu from.
func TestDeclaredCommandSetsAreThingsTheInterfaceOwns(t *testing.T) {
	home := HomeCommands()
	session := SessionCommands()
	if len(home) == 0 || len(session) == 0 {
		t.Fatalf("the interface declares no command sets: home=%d session=%d", len(home), len(session))
	}
	for name, set := range map[string][]Command{"home": home, "session": session} {
		for _, c := range set {
			if !telegramCommandNameRule.MatchString(c.Command) {
				t.Fatalf("%s declares %q, which Telegram would not accept as a command name", name, c.Command)
			}
			if reason := AdvertRefusal(c); reason != "" {
				t.Fatalf("%s declares /%s the transport cannot carry: %s", name, c.Command, reason)
			}
		}
	}
	// The names this daemon offers a reader today. /help, /project, /info, /status and /restart left
	// the menu with this change, so the guard pins the survivors: a declaration that quietly drops one,
	// or keeps one of the five, is caught rather than admired.
	wanted := map[string]int{
		"start": 0, "new": 0, "logs": 0,
		"compact": 0, "stop": 0, "detach": 0,
		// /name is the one name the guard was told about rather than remembered: it arrived with row 13.4 of
		// layered-module-architecture (the session naming door the Master asked for), and it is in the set
		// because Bot::HandleUpdate answers it, not because a declaration felt like a good place to write it.
		"name": 0,
		// /reboot joins the guard the way /name did, and for the same reason: it is in the set because this
		// daemon answers it - in two shapes, the command text and the tap on the start screen's emergency row -
		// and not because a declaration felt like a good place to write a name (emergency-stop-for-runs row 8).
		"reboot": 0,
		// /files is told to the guard the way /name and /reboot were: it is in the set because this daemon answers it
		// (Bot::HandleUpdate case "files"), and the spec chat-file-transfer requires the bridge to own a command that
		// lists the files of the project the chat works in (files-travel-between-the-chat-and-the-project row 2.1).
		"files": 0,
		// /thinking joins the guard the way /files was: it is in the set because this daemon answers it
		// (Bot::HandleUpdate case "thinking"), and the spec thinking-level-selection requires the bridge to own
		// a command that offers the reasoning levels the current model accepts.
		"thinking": 0,
	}
	offered := map[string]bool{}
	for _, set := range [][]Command{home, session} {
		for _, c := range set {
			if _, ok := wanted[c.Command]; !ok {
				t.Fatalf("the declaration invented /%s, a name no reader of this daemon has ever been offered", c.Command)
			}
			wanted[c.Command]++
			offered[c.Command] = true
		}
	}
	if len(offered) != len(wanted) {
		for name := range wanted {
			if wanted[name] == 0 {
				t.Fatalf("/%s has been offered by this daemon since before this change and is now missing from the declaration", name)
			}
		}
	}
	// The two contextual sets are registered together while a session is bound, so a shared
	// name has to carry one description rather than two competing ones - the menu
	// deduplicates by name and would keep whichever it met first.
	seen := map[string]string{}
	for _, c := range append(append([]Command{}, home...), session...) {
		if prior, ok := seen[c.Command]; ok && prior != c.Description {
			t.Fatalf("/%s is declared with two descriptions: %q and %q", c.Command, prior, c.Description)
		}
		seen[c.Command] = c.Description
	}
}

// TestADeclaredSetIsNotSharedOut guards the declaration itself: a caller assembles a contextual
// menu by appending to what it is given, and that must not be able to write into the declared
// set a later reader of this package depends on.
func TestADeclaredSetIsNotSharedOut(t *testing.T) {
	first := HomeCommands()
	before := len(first)
	first[0] = Command{Command: "wrecked", Description: "a caller wrote into the declaration"}
	first = append(first, Command{Command: "invented", Description: "a caller grew the declaration"})
	if len(first) != before+1 {
		t.Fatalf("the copy handed out grew the declaration: %d -> %d", before, len(first))
	}
	again := HomeCommands()
	if len(again) != before {
		t.Fatalf("the declaration changed length between two calls: %d then %d", before, len(again))
	}
	for _, c := range again {
		if c.Command == "wrecked" || c.Command == "invented" {
			t.Fatalf("a caller's write reached the declaration: %q", c.Command)
		}
	}
}

// TestAdvertRefusalNamesWhatTelegramCannotCarry: a declared entry the transport cannot carry
// has to be refused by name, before the send, because a list Telegram rejects outright is not
// a shortened menu - it is no menu at all, and the reader keeps whatever menu was there.
func TestAdvertRefusalNamesWhatTelegramCannotCarry(t *testing.T) {
	for _, c := range []Command{
		{Command: "Goal_List", Description: "uppercase name"},
		{Command: "goal-list", Description: "hyphen in a declared name"},
		{Command: strings.Repeat("a", 33), Description: "name past 32 characters"},
		{Command: "goal", Description: ""},
		{Command: "goal", Description: strings.Repeat("d", 257)},
	} {
		reason := AdvertRefusal(c)
		if reason == "" {
			t.Fatalf("Telegram cannot carry %#v and the interface called it advertisable", c)
		}
		if !strings.Contains(reason, c.Command) {
			t.Fatalf("the refusal does not name the entry it refused (%q): %q", c.Command, reason)
		}
	}
	if reason := AdvertRefusal(Command{Command: "goal_list", Description: "Work a goal"}); reason != "" {
		t.Fatalf("an entry Telegram can carry was refused: %s", reason)
	}
}
