package telegram

// The scope a command list is registered in is not a detail - it decides whether the reader ever sees the
// list. Measured against the live Bot API on 2026-11-08, reading every scope this bot holds with
// `getMyCommands` for each one:
//
//	scope default            -> the 19 curated entries this bridge composes
//	scope all_private_chats  -> 20 foreign entries ("c00".."c19") whose descriptions are walls of 😀
//	scope all_group_chats    -> empty
//	scope chat 123456789     -> empty   (the reader's own chat; measured with his chat id)
//
// The Bot API states the resolution order for a private chat: botCommandScopeChat, then
// botCommandScopeAllPrivateChats, then botCommandScopeDefault, each first with a language code and then
// without (core.telegram.org/bots/api, "Determining list of commands", read on 2026-11-08). A non-empty list
// in a wider-but-narrower-than-default scope therefore shadows the default one, and the reader keeps seeing
// the shadow no matter what the bridge registered last.
//
// This is the mechanism behind what the reader reported on 2026-11-06 («my session command list is filled
// with unfamiliar commands with smileys instead of descriptions») and repeated on 2026-11-08 after the offer rule was
// built and verified against the journal: `command-menu-carries-this-project` wrote its curated offer to the
// default scope, which his chat never reads. The emoji list was not written by this codebase - `c00`, the
// emoji walls and `all_private_chats` appear nowhere in the tree or its history - but a menu that is
// invisible where the reader looks is this bridge's defect whatever put it there.

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// captureBody records the JSON body of the one call a test makes, and answers the way Telegram answers an
// accepted setMyCommands.
func captureBody(t *testing.T, got *map[string]any) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if err := json.Unmarshal(body, got); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}
		w.Write([]byte(`{"ok":true,"result":true}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestTheAdvertScopesAreTheScopesAPrivateChatResolves pins the transport's own account of the resolution
// order: the scopes this daemon is told to write, spelled as the API spells them, narrowest first, so the
// caller cannot write the visible one last by accident.
func TestTheAdvertScopesAreTheScopesAPrivateChatResolves(t *testing.T) {
	scopes := AdvertScopes()
	// The spellings are written out, not taken from the constants: they are the wire names the API answers
	// for, and a constant that drifted away from them registers a list no chat looks for.
	want := []CommandScope{"all_private_chats", "default"}
	if len(scopes) != len(want) {
		t.Fatalf("the transport declares %d scopes (%v), want the %d a private chat resolves",
			len(scopes), scopes, len(want))
	}
	for i, s := range scopes {
		if s != want[i] {
			t.Fatalf("scope %d is %q, want %q: the order is the order the reader's chat resolves, and the first "+
				"one is the one a stale list in can shadow everything below it", i, s, want[i])
		}
	}
}

// TestSetMyCommandsCarriesTheScopeItRegisters is the wire half: a call that means "the private-chat list"
// has to say so on the wire, because a call that says nothing registers the default list - which is the
// defect this row fixes.
func TestSetMyCommandsCarriesTheScopeItRegisters(t *testing.T) {
	for _, scope := range AdvertScopes() {
		t.Run(string(scope), func(t *testing.T) {
			var got map[string]any
			srv := captureBody(t, &got)
			c := NewWithBase("TESTTOKEN", srv.URL)

			commands := []Command{{Command: "status", Description: "Show agent status"}}
			if err := c.SetMyCommands(context.Background(), scope, commands); err != nil {
				t.Fatalf("SetMyCommands(%q): %v", scope, err)
			}

			scoped, ok := got["scope"].(map[string]any)
			if !ok {
				t.Fatalf("the call carried no scope object, so it would register the default list while asking for %q: %v", scope, got)
			}
			if gotType, _ := scoped["type"].(string); gotType != string(scope) {
				t.Fatalf("the scope on the wire is %v, asked for %q", scoped["type"], scope)
			}
			list, ok := got["commands"].([]any)
			if !ok || len(list) != 1 {
				t.Fatalf("the scope went in and the command list did not: %v", got["commands"])
			}
			entry, _ := list[0].(map[string]any)
			if entry["command"] != "status" || entry["description"] != "Show agent status" {
				t.Fatalf("BotCommand keys changed shape: %v", entry)
			}
		})
	}
}

// TestSetMyCommandsRefusesAScopeItDoesNotDeclare keeps a typo off the wire. A scope name the transport did
// not declare registers a list where no chat looks for it, and the caller is told "ok" while the reader keeps
// the old menu - the same silent invisibility that made this defect last two days.
func TestSetMyCommandsRefusesAScopeItDoesNotDeclare(t *testing.T) {
	var called bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer srv.Close()
	c := NewWithBase("TESTTOKEN", srv.URL)

	err := c.SetMyCommands(context.Background(), "all_privatechat", []Command{{Command: "status", Description: "Show agent status"}})
	if err == nil {
		t.Fatal("an undeclared scope was accepted: the list would be registered where no chat resolves it")
	}
	if called {
		t.Fatal("the request went to the wire despite the refused scope")
	}
	for _, s := range AdvertScopes() {
		if !strings.Contains(err.Error(), string(s)) {
			t.Fatalf("the refusal does not name the scope %q the caller could have meant: %q", s, err.Error())
		}
	}
}
