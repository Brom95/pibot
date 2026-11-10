package bot

// The typing indicator belongs to the run, not to the first block of it.
//
// The capability telegram-typing-status used to state the opposite: the indicator was cleared once the
// first stream block reached the chat. The reader asked for the reverse on 2026-11-10 («ставить статус
// typing, пока агент находится в статусе working»), and the transport agrees that the old rule left the
// chat looking idle in the middle of the work: a Telegram chat action lapses after about five seconds,
// so the single report sent when a run began had stopped showing long before the call the reader was
// waiting on came back (openspec change show-tool-calls-whole-while-they-run).

import (
	"context"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"

	tui "github.com/brom/pibot/internal/ui/telegram"
)

// TestTypingIsRenewedWhileTheDraftLivesAndStopsWithIt pins both halves of the rule: a run that is
// working has its indicator put back up when the old one is close to lapsing, and a run that ended -
// which is the same as its draft being gone - renews nothing, so the chat is never left announcing an
// agent that has stopped.
func TestTypingIsRenewedWhileTheDraftLivesAndStopsWithIt(t *testing.T) {
	ft := &fakeTransport{}
	ds := &tui.Draft{DraftID: "1"}
	b := &Bot{
		cfg:         &config.Config{},
		tg:          ft,
		drafts:      map[int64]*tui.Draft{100: ds},
		typingRenew: time.Hour, // a whole hour: what this test measures is the decision, not a wait.
	}
	ctx := context.Background()

	b.keepTypingAlive(ctx)
	if ft.chatActions != 1 {
		t.Fatalf("a working run was not given a typing indicator: %d chat actions", ft.chatActions)
	}
	if ft.lastChatActionChatID != 100 || ft.lastChatActionAction != "typing" {
		t.Fatalf("the indicator was not for this chat and not of this kind: chat=%d action=%q",
			ft.lastChatActionChatID, ft.lastChatActionAction)
	}

	// The indicator is still standing, so a second report would be the bridge talking over itself.
	b.keepTypingAlive(ctx)
	if ft.chatActions != 1 {
		t.Fatalf("the typing indicator was renewed while the one already sent was still standing: %d chat actions", ft.chatActions)
	}

	// Telegram lets the indicator lapse. The run is still working, so the next turn of the loop puts it
	// back up - and that is the whole difference from the rule this change replaces, which said the
	// first block ended the indicator and nothing renewed it.
	ds.LastTyping = time.Now().Add(-2 * time.Hour)
	b.keepTypingAlive(ctx)
	if ft.chatActions != 2 {
		t.Fatalf("a lapsed indicator was not put back up while the run works: %d chat actions", ft.chatActions)
	}

	// The draft is what says the run is working. It is gone, so the run is over, and the indicator ends
	// with it rather than being renewed by the timer.
	b.draftMu.Lock()
	delete(b.drafts, 100)
	b.draftMu.Unlock()
	ds.LastTyping = time.Now().Add(-2 * time.Hour)
	b.keepTypingAlive(ctx)
	if ft.chatActions != 2 {
		t.Fatalf("a run whose draft is gone still renews the typing indicator: %d chat actions", ft.chatActions)
	}
}

// TestTypingCoversEveryChatWithALiveRun is the same rule seen from the process rather than from one
// chat: several runs are working at once, and each of them gets its own indicator - a reader who is
// watching two chats is not watching one.
func TestTypingCoversEveryChatWithALiveRun(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{
		cfg:         &config.Config{},
		tg:          ft,
		drafts:      map[int64]*tui.Draft{200: {DraftID: "1"}, 201: {DraftID: "2"}},
		typingRenew: time.Hour,
	}
	b.keepTypingAlive(context.Background())
	if ft.chatActions != 2 {
		t.Fatalf("two live runs were given %d typing indicators, want one each", ft.chatActions)
	}
}
