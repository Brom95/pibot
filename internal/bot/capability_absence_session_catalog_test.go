package bot

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/telegram"
)

// Row 5.5 of layered-module-architecture, the half of it that exists as an ask today: the session
// listing, the one-session lookup behind a label, and opening a session are three asks the bridge
// makes through agent.SessionCatalog, and a daemon wired without that port has to refuse them the way
// it refuses every other capability it does not have - the reason named, said once, and no crash a
// reader has to interpret. The third capability 5.5 names, ModelCatalog, has no ask in this tree at
// all (measured: agent.ModelCatalog appears in non-test code only as the declaration itself), and the
// Resumer half is already held by TestAHarnessWithoutTheResumeCapabilityIsRefusedWithItsReasonAnnouncedOnce.

func cataloglessBridge(t *testing.T, dir string) (*Bot, *stubAgent, *fakeTransport) {
	t.Helper()
	h := &stubAgent{
		dirs: []string{dir},
		sessions: []agent.SessionMeta{
			{Ref: agent.SessionRef(dir + "/one.jsonl"), FirstPrompt: "the first question", LastActiveAt: time.Date(2026, 11, 4, 9, 0, 0, 0, time.UTC)},
		},
	}
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: dir}, tg: ft}
	agentStubAbsent := h
	wireAllPorts(b, agentStubAbsent)
	// The capability this test removes: the core session port is simply not wired.
	b.catalogRead = nil
	return b, h, ft
}

// TestASessionListAskOnABridgeWithoutTheSessionCapabilityIsRefusedWithItsReason presses the sessions
// button on a daemon that has no session catalog. The press is answered once, in words that name the
// missing capability, and the asks this daemon can answer keep working - which is the half of 5.5 that
// says an absent capability must not take the rest of the bridge with it.
func TestASessionListAskOnABridgeWithoutTheSessionCapabilityIsRefusedWithItsReason(t *testing.T) {
	dir := "/tmp/alpha"
	b, _, ft := cataloglessBridge(t, dir)

	if err := b.SendSessionList(context.Background(), 42, dir, 1, nil); err != nil {
		t.Fatalf("the refusal itself failed: %v", err)
	}

	writes := chatWrites(ft)
	if len(writes) != 1 {
		t.Fatalf("chat writes = %d, want one refusal: %v", len(writes), writes)
	}
	if !strings.Contains(writes[0], "session catalog is not wired") {
		t.Fatalf("the refusal did not name its reason: %q", writes[0])
	}
	if len(ft.lastMarkup) != 0 {
		t.Fatalf("a session keyboard was rendered by a bridge that has no sessions to list: %v", ft.lastMarkup)
	}

	// The other asks this bridge was wired for still answer.
	if got := b.mergedProjectDirs(context.Background()); len(got) != 1 || got[0] != dir {
		t.Fatalf("merged projects = %v, want the project this bridge was wired for", got)
	}
	if name := b.catalog.SessionName(42); strings.Contains(name, "not wired") {
		t.Fatalf("the refusal leaked into a capability this bridge does have: %q", name)
	}
}

// TestOpeningASessionOnABridgeWithoutTheSessionCapabilityRefusesBeforeTouchingTheChat is the press that
// opens a session. The refusal has to land before the bridge reattaches the chat and switches the
// session: a capability it does not have must not leave the reader's chat moved onto a session whose
// answers the bridge cannot read.
func TestOpeningASessionOnABridgeWithoutTheSessionCapabilityRefusesBeforeTouchingTheChat(t *testing.T) {
	dir := "/tmp/alpha"
	b, h, ft := cataloglessBridge(t, dir)
	path := dir + "/one.jsonl"
	key := b.sessionKeys().KeyFor(path, dir)
	cb := &telegram.TelegramCallbackQuery{
		ID:   "1",
		Data: "session:" + key,
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "Sessions",
		},
	}

	if err := b.startSession(context.Background(), cb, key); err != nil {
		t.Fatalf("the refusal itself failed: %v", err)
	}

	writes := chatWrites(ft)
	if len(writes) != 1 {
		t.Fatalf("chat writes = %d, want one refusal: %v", len(writes), writes)
	}
	if !strings.Contains(writes[0], "session catalog is not wired") {
		t.Fatalf("the refusal did not name its reason: %q", writes[0])
	}
	if len(h.attachedSessions) != 0 {
		t.Fatalf("the chat was reattached (%v) by a bridge that cannot read the session it moved onto", h.attachedSessions)
	}
	if len(ft.editedTexts) != 0 {
		t.Fatalf("the bridge confirmed a session it refused to open: %v", ft.editedTexts)
	}
}

// TestASessionLabelOnABridgeWithoutTheSessionCapabilityStaysSilent is the internal half of the same
// missing port: a label is not an ask a reader made, so this path says nothing at all - no message, no
// label - rather than announcing a refusal in the middle of another screen.
func TestASessionLabelOnABridgeWithoutTheSessionCapabilityStaysSilent(t *testing.T) {
	dir := "/tmp/alpha"
	b, _, ft := cataloglessBridge(t, dir)

	if label := b.sessionLabelForPath(dir + "/one.jsonl"); label != "" {
		t.Fatalf("label = %q, want nothing from a bridge that cannot look a session up", label)
	}
	if writes := chatWrites(ft); len(writes) != 0 {
		t.Fatalf("chat writes = %v, want none: an internal lookup announces nothing", writes)
	}
}
