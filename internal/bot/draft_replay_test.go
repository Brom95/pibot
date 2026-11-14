package bot

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
	tui "github.com/brom/pibot/internal/ui/telegram"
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

// TestDraftReplayLeavesADraftOfAChatWithNoOpenRunAndGivesItItsEndingOnce is the shape the journal of
// 2026-11-14 19:27:54 left behind: the run settled, its answer was delivered, the draft that carried it was
// closed and replaced (`draft closed chat 123456789: "232" -> "233" outcome=taken blocks=4`), and the successor
// draft — one block, no run behind it — was replayed at 19:28:24, 19:28:55, 19:29:25 and 19:29:55 and delivered
// only at 19:31:57. 4 min 3 s during which the chat was looking at a draft of a run that was over, ended not by
// any rule about endings but by the bridge's own patience.
//
// The pass that keeps a mid-run view alive has no business keeping a view of nothing: a chat with no open run
// gets its draft's content out once, through the door every other closed draft goes out by, and the draft stops
// being live.
func TestDraftReplayLeavesADraftOfAChatWithNoOpenRunAndGivesItItsEndingOnce(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	b.runs = newRunLedger(filepath.Join(t.TempDir(), "runs.json"))
	b.runs.Load()
	ctx := context.Background()

	b.runs.OpenRun(chatRef(137), "ref-settled")
	b.StreamStartHandler(ctx, 137)
	b.StreamUpdateHandler(ctx, 137, streamBlockForTag("answer", "the report this run wrote"))
	// The ending is recorded the way the interface records it, and what the draft holds afterwards is what a
	// block that arrived afterwards left there — one block in the successor draft, which is the live shape.
	b.runs.CloseRun(chatRef(137))

	b.draftMu.Lock()
	ds := b.drafts[137]
	if ds == nil {
		b.draftMu.Unlock()
		t.Fatal("the fixture left no draft behind: the live shape has one, closed and replaced at the ending")
	}
	// The live successor draft carried one block: the agent notice of the second the run closed. It is laid in
	// by hand here because streaming a block after its run is over is not what the run's own door does — and
	// a paragraph, because the block the bridge keeps in a draft and the block a message can carry are not the
	// same thing, and this one has to be able to reach the chat as a message.
	ds.Blocks = []map[string]any{tui.RichBlockParagraph("the notice that arrived after the ending")}
	ds.LastUpdated = time.Now().Add(-31 * time.Second)
	b.draftMu.Unlock()

	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	b.replayLiveDrafts(ctx)

	if n := strings.Count(logged.String(), "draft replayed chat=137"); n != 0 {
		t.Fatalf("the pass replayed a draft of a chat whose run had settled %d time(s): that is the 4 min 3 s heartbeat of 2026-11-14, measured here against a fixture instead of a clock", n)
	}
	if got := len(ft.finalizes); got != 1 {
		t.Fatalf("that draft's content went out %d time(s), want once: the block it carried had its ending", got)
	}
	if body := strings.Join(ft.sentTexts, " | "); !strings.Contains(body, "the notice that arrived after the ending") {
		t.Fatalf("the ending left the block the chat was looking at out of what it was given: %q", body)
	}
	b.draftMu.Lock()
	left := b.drafts[137]
	b.draftMu.Unlock()
	if left != nil && len(left.Blocks) > 0 {
		t.Fatalf("the chat still holds a live draft with %d block(s) and no run behind it", len(left.Blocks))
	}

	// The next turn of the pass has nothing to end twice.
	sent := len(ft.finalizes)
	b.replayLiveDrafts(ctx)
	if len(ft.finalizes) != sent {
		t.Fatalf("the ending went out again: the pass does not know this draft already had its ending")
	}
}
