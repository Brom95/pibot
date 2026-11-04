package bot

import (
	"bytes"
	"context"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
)

// The Master asked on 2026-11-03 what happens to a reader who walks back into a chat in the
// middle of a long run: «Стрим будет перезапускаться время от времени, чтобы я мог
// подключиться к нему? Если выйти из чата и зайти снова, то ты не увидишь стрим, пока он не
// будет создан снова. Раны у тебя долгие, так что я могу не видеть стрима довольно долго». He
// chose the timer path when I offered the alternatives.
//
// The mechanism behind his observation: a run draft is a Bot API draft (sendRichMessageDraft,
// draft_id, can_stop) shown in the chat composer, not a message in the chat history, so the
// client drops it when he leaves the chat. The bridge sent a draft only when new content
// arrived, and saveDraft refuses to re-send identical content - so a run that thinks for a
// minute leaves a re-entered chat with no live view at all until the next block or the next
// run.
func TestLiveRunDraftIsReplayedForAReaderWhoRejoinsTheRun(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 131)
	b.StreamUpdateHandler(ctx, 131, streamBlockForTag("thinking", "reading the daemon journal"))
	sent := len(ft.drafts)

	// The run has been quiet for longer than the window: the reader walked out and back in.
	b.draftMu.Lock()
	if ds := b.drafts[131]; ds != nil {
		ds.LastUpdated = time.Now().Add(-31 * time.Second)
	}
	b.draftMu.Unlock()

	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	b.replayLiveDrafts(ctx)

	if len(ft.drafts) == sent {
		t.Fatal("the live draft was not replayed: a reader who re-entered the chat mid-run still has no live view")
	}
	replay := ft.drafts[len(ft.drafts)-1]
	body := dumpText(replay.rm)
	if !strings.Contains(body, "reading the daemon journal") {
		t.Fatalf("the replay carried no working text the run had already produced: %q", body)
	}

	// And the replay is a heartbeat, not a spam loop: a draft that is still fresh is left alone.
	justSent := len(ft.drafts)
	b.replayLiveDrafts(ctx)
	if len(ft.drafts) != justSent {
		t.Fatalf("a fresh draft was replayed again (%d sends instead of %d): the heartbeat must wait for its window", len(ft.drafts), justSent)
	}

	// The live proof this row is owed is a journal measurement, so the replay has to leave a line of its
	// own there: one line per replay, and none while the draft is fresh.
	lines := strings.Count(logged.String(), "draft replayed chat=131")
	if lines != 1 {
		t.Fatalf("the replay left %d journal lines instead of 1 (%q): a reader of the daemon journal cannot tell a heartbeat replay from a stream update", lines, logged.String())
	}
	if !strings.Contains(logged.String(), "draft_id=") || !strings.Contains(logged.String(), "quiet=") {
		t.Fatalf("the replay line does not name what a reader needs (draft_id and quiet window): %q", logged.String())
	}
}
