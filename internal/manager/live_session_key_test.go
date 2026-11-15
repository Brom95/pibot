package manager

import (
	"reflect"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestTheLiveSessionRegistryIsKeyedByConversation is row 14.5 step 2a of the plan, written red against the
// tree it describes. The row says what the split has to leave behind: a centre that asks the generalized
// agent for what it needs. A centre that keeps its live processes under a key one transport invented cannot
// ask anything about a run in the core vocabulary, and the tree already pays for it: Manager.EmitRunStart
// (manager.go:2053) converts the chat number into a contract.ConversationID on the way out of the centre, and
// the restartNotices field says "per conversation" in its own comment while its key is int64.
//
// The shape the guard holds is the one the four implementations agreed on (row 14.5, measured 2026-11-05): pi,
// opencode, dsh and qwen-code each name a live session by an identity that side issues, and qwen-code states
// plainly that live-ness is a registry of its own beside the saved record. So the pools that say which
// conversation has a live agent process are keyed by the centre own conversation identity, and the session
// value carries that identity rather than a Telegram number.
func TestTheLiveSessionRegistryIsKeyedByConversation(t *testing.T) {
	conv := reflect.TypeOf(contract.ConversationID(""))
	sessionPtr := reflect.TypeOf((*Session)(nil))
	typ := reflect.TypeOf(NewManager("", nil, "", 0)).Elem()

	pools := 0
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.Type.Kind() != reflect.Map || f.Type.Elem() != sessionPtr {
			continue
		}
		pools++
		if f.Type.Key() != conv {
			t.Errorf("the live session pool %s is keyed by %s; row 14.5 step 2a keys it by %s", f.Name, f.Type.Key(), conv)
		}
	}
	if pools == 0 {
		t.Error("this centre holds no map of *Session, so the live session registry the row names is not here")
	}

	notices, ok := typ.FieldByName("restartNotices")
	if !ok {
		t.Error("the centre holds no restartNotices field")
	} else if notices.Type.Kind() != reflect.Map {
		t.Errorf("restartNotices is %s, not a map a conversation keys", notices.Type)
	} else if notices.Type.Key() != conv {
		t.Errorf("restartNotices is keyed by %s, while its own comment says it owes row 12.7 per conversation", notices.Type.Key())
	}

	self, ok := reflect.TypeOf(Session{}).FieldByName("ConvID")
	if !ok {
		t.Error("Session carries no ConvID, so a live process is named by what its transport calls it")
	} else if self.Type != conv {
		t.Errorf("Session.ConvID is %s, not %s", self.Type, conv)
	}
}
