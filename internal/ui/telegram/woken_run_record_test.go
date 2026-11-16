package telegram

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// The five tests below are the shape measured in this machine's live journal on 2026-11-16.
//
// 11:46:35 the service restarted; 11:46:39 the new process woke this chat's session and the run began -
// `emit run_start chat=123456789 draft="1"` - and one `sendRichMessageDraft status=200` went out. At 11:47:09 the
// replay pass closed that draft: `draft closed instead of replayed chat=123456789 draft_id=1 blocks=4 delivered=
// true: no run of this chat is open, so the pass that keeps a run visible has nothing to keep`. The run kept
// working - `emit run_block` lines until 11:52:47 - and its ending went out to the draft that was no longer there
// (`emit run_end chat=123456789 draft="1" stop="stop"` with the whole answer in the line), with no send after it.
// The reader saw nothing from that turn.
//
// What the fixture below reproduces is the one missing fact: a run that did not arrive through an incoming
// message wrote no record in the run journal, and every reader of that record then said the run had settled.

func newLedgerBot(t *testing.T, ft *fakeTransport) *Bot {
	t.Helper()
	b := &Bot{cfg: &Settings{}, tg: ft}
	b.runs = newRunLedger(filepath.Join(t.TempDir(), "runs.json"))
	b.runs.Load()
	return b
}

func runEvent(kind contract.EventKind, chatID int64, text string) contract.Event {
	return contract.Event{Kind: kind, Conversation: contract.ConversationIDFromInt64(chatID), Text: text}
}

// Row 1.1: a run that began with no door writing a record must still be a run the journal counts as open, or the
// bridge's own reading of the journal calls it settled while it is working.
func TestARunThatBeginsWithoutAMessageOpensItsRecord(t *testing.T) {
	ft := &fakeTransport{}
	b := newLedgerBot(t, ft)
	ctx := context.Background()

	// No incoming message, no resume director: only the fact that a run of this chat began.
	b.handleStreamEvent(ctx, runEvent(contract.RunStart, 141, ""))

	if !b.runs.HasOpenRun(chatRef(141)) {
		t.Fatal("the run journal holds no open run for a chat whose run began on the output bus: this is the 11:47:09 closing of a live draft, written here against a fixture")
	}
}

// Row 1.2: a record the message door opened is the run's own start and the session the door named; reopening it
// would move the start out from under the drain window that is already waiting for it.
func TestARecordAlreadyOpenIsLeftAloneByARunStart(t *testing.T) {
	ft := &fakeTransport{}
	b := newLedgerBot(t, ft)
	ctx := context.Background()

	b.runs.OpenRun(chatRef(142), "session-the-message-named")
	before := b.runs.OpenRuns()
	if len(before) != 1 {
		t.Fatalf("the fixture left %d open run(s), want 1", len(before))
	}

	b.handleStreamEvent(ctx, runEvent(contract.RunStart, 142, ""))

	after := b.runs.OpenRuns()
	if len(after) != 1 {
		t.Fatalf("the run start wrote %d open records instead of leaving the one the door wrote", len(after))
	}
	if after[0].SessionRef != "session-the-message-named" {
		t.Fatalf("the record lost the session the message door named: it reads %q", after[0].SessionRef)
	}
	if !after[0].StartedAt.Equal(before[0].StartedAt) {
		t.Fatalf("the run start moved the record's start from %s to %s: the drain window is measured from that start", before[0].StartedAt, after[0].StartedAt)
	}
}

// Row 1.3: the pass that keeps a run visible must not close the draft of a run the journal now knows is open.
func TestTheReplayPassKeepsTheDraftOfAWokenRun(t *testing.T) {
	ft := &fakeTransport{}
	b := newLedgerBot(t, ft)
	ctx := context.Background()

	// The wake's shape: the run start opens the draft, the run produces one block, then it is quiet.
	b.handleStreamEvent(ctx, runEvent(contract.RunStart, 143, ""))
	b.StreamUpdateHandler(ctx, 143, streamBlockForTag("thinking", "reading the journal of a restarted bridge"))

	b.draftMu.Lock()
	if ds := b.drafts[143]; ds != nil {
		ds.LastUpdated = time.Now().Add(-31 * time.Second)
	}
	b.draftMu.Unlock()

	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	b.replayLiveDrafts(ctx)

	journal := logged.String()
	if n := strings.Count(journal, "draft closed instead of replayed chat=143"); n != 0 {
		t.Fatalf("the replay pass closed the draft of a run the journal counts as open: it wrote %d closing line(s): %q", n, journal)
	}
	if n := strings.Count(journal, "draft replayed chat=143"); n != 1 {
		t.Fatalf("the live draft of a woken run was replayed %d time(s), want 1: the reader of a run that thinks for a minute sees nothing at all: %q", n, journal)
	}
	if len(ft.finalizes) != 0 {
		t.Fatalf("the pass delivered the draft of a live run as a message %d time(s): a run still working has no ending to deliver", len(ft.finalizes))
	}
}

// Row 2.1: a block arriving for a chat whose draft the bridge deleted is not an update after a finalised run
// while the journal counts that run as open - measured 11:47:38 to 11:52:47, when blocks went on arriving and no
// send of any kind followed them.
func TestABlockArrivingWithNoOpenDraftReopensTheLiveView(t *testing.T) {
	ft := &fakeTransport{}
	b := newLedgerBot(t, ft)
	ctx := context.Background()

	b.runs.OpenRun(chatRef(144), "session-144")
	b.StreamStartHandler(ctx, 144)
	b.StreamUpdateHandler(ctx, 144, streamBlockForTag("thinking", "the block that was streamed before the close"))
	// The bridge closed its own view: the pass of row 1.3, a reader's reply, any of the doors that delete a draft.
	b.draftMu.Lock()
	delete(b.drafts, 144)
	b.draftMu.Unlock()

	sent := len(ft.drafts)
	b.StreamUpdateHandler(ctx, 144, streamBlockForTag("thinking", "the block that arrived after the view was closed"))

	if len(ft.drafts) == sent {
		t.Fatal("a block of a run the journal counts as open was dropped because no draft was open: the 11:47:38 to 11:52:47 silence of this machine's journal, reproduced")
	}
	body := dumpText(ft.drafts[len(ft.drafts)-1].rm)
	if !strings.Contains(body, "the block that arrived after the view was closed") {
		t.Fatalf("the reopened live view carries no such block: %q", body)
	}
}

// Row 2.2: an ending whose draft is gone still owes the reader its answer - measured at 11:52:47, where the
// `emit run_end` line carried the whole answer text and no send followed it anywhere in the journal.
func TestARunEndingWithNoOpenDraftDeliversItsAnswer(t *testing.T) {
	ft := &fakeTransport{}
	b := newLedgerBot(t, ft)
	ctx := context.Background()

	b.runs.OpenRun(chatRef(145), "session-145")
	b.StreamStartHandler(ctx, 145)
	b.StreamUpdateHandler(ctx, 145, streamBlockForTag("thinking", "work the reader watched"))
	b.draftMu.Lock()
	delete(b.drafts, 145)
	b.draftMu.Unlock()

	sent := len(ft.finalizes)
	b.handleStreamEvent(ctx, runEvent(contract.RunEnd, 145, "the answer the woken run wrote at the end"))

	if len(ft.finalizes) == sent {
		t.Fatal("a run ended with no draft open and its answer reached nobody: the 11:52:47 ending of this machine's journal, reproduced")
	}
	body := dumpText(ft.finalizes[len(ft.finalizes)-1].rm)
	if !strings.Contains(body, "the answer the woken run wrote at the end") {
		t.Fatalf("the delivery that went out did not carry the answer: %q", body)
	}
	if b.runs.HasOpenRun(chatRef(145)) {
		t.Fatal("the ending left an open run in the journal: the next process would resume a run that is over")
	}
	if ref := string(b.runs.LastDelivery(chatRef(145))); ref == "" {
		t.Fatal("the journal holds no delivery for that answer: a starting process cannot tell the chat was shown it")
	}
}

// Row 2.3: the drain's list of chats it must wait for is built from the same record (manager/drain.go:363
// unions OpenRuns with the delivery windows). Measured at 11:46:35 on 2026-11-16, the line `drain: nothing was
// in flight` was written while a run of this chat had been working since the wake: the drain was not wrong about
// the record, the record was empty.
func TestADrainCountsAWokenRunAsInFlight(t *testing.T) {
	ft := &fakeTransport{}
	b := newLedgerBot(t, ft)
	ctx := context.Background()

	b.handleStreamEvent(ctx, runEvent(contract.RunStart, 146, ""))

	d := manager.NewDrain(b.runs, nil, nil, manager.DrainWindow{Total: 350 * time.Millisecond, Grace: 60 * time.Millisecond}, nil, nil)
	if got := d.Unsettled(); got != 1 {
		t.Fatalf("the drain counts %d chat(s) unsettled after a run of this chat began with no incoming message: it waits for nothing and cuts a run that is working", got)
	}
}
