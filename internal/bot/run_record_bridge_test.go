package bot

// The run record's durability moved to the centre together with its rules (task 5.4 of
// layered-module-architecture). What stays pinned here is what the centre cannot state for
// itself: the order this bridge has to keep between putting a run on the record and handing the
// prompt to the adapter, where this deployment puts the record document, and the rule that this
// package holds no part of the record any more.

import (
	"context"
	tui "github.com/brom/pibot/internal/ui/telegram"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/pi"
	"github.com/brom/pibot/internal/telegram"
)

// newRecordBot is a bridge whose run record document sits beside its state document, with the
// adapter and the chat transport faked.
func newRecordBot(t *testing.T) (*Bot, *stubAgent) {
	t.Helper()
	dir := t.TempDir()
	h := &stubAgent{}
	agentStub := h
	b := &Bot{
		cfg: &config.Config{WorkingDir: "/tmp", StateFile: filepath.Join(dir, "pibot-state.json")},
		tg:  &fakeTransport{},

		drafts:         map[int64]*tui.Draft{},
		batches:        map[int64]*tui.BatchRun{},
		pendingDirName: map[int64]string{},
		bufferStates:   map[int64]*tui.BufferWindow{},
		stoppedChats:   map[int64]bool{}}
	wireAllPorts(b, agentStub)
	b.runs = newRunLedger(b.runLedgerFile())
	return b, h
}

// promptOrderProbe is the adapter fake that asks the centre what it holds at the exact moment a
// prompt reaches the adapter.
type promptOrderProbe struct {
	stubAgent
	peek func(chatID int64) bool
	seen bool
}

func (p *promptOrderProbe) SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []pi.ImageContent, attachments []string) error {
	if p.peek != nil {
		p.seen = p.peek(chatID)
	}
	return nil
}

// TestTheRunIsOnTheRecordBeforeThePromptReachesTheAdapter is the order an agent manager cannot
// state for itself, because it is this layer's call that crosses the boundary: from the moment
// the run is on the record there is a fact, durable through a crash, that this chat has a run
// that has not reported its end. A prompt sent first would let a second press in the same chat
// reach the adapter while the centre still said the chat was idle -- waiting for the end of a
// run it never booked, and reconciled as a chat with nothing open, so its session would be
// continued as a chat that never started a turn.
func TestTheRunIsOnTheRecordBeforeThePromptReachesTheAdapter(t *testing.T) {
	b, _ := newRecordBot(t)
	probe := &promptOrderProbe{}
	probe.peek = func(chatID int64) bool {
		return b.runs.HasOpenRun(chatRef(chatID))
	}
	wireAllPorts(b, probe)

	msg := &telegram.TelegramMessage{Chat: telegram.TelegramChat{ID: 4242}, Text: "do the thing"}
	if err := b.HandlePrompt(context.Background(), msg); err != nil {
		t.Fatalf("prompt dispatch failed: %v", err)
	}
	if !probe.seen {
		t.Fatalf("the centre held no open run at the moment the prompt reached the adapter")
	}
	open := b.runs.OpenRuns()
	if len(open) != 1 {
		t.Fatalf("open runs = %d, want the one this prompt opened: %+v", len(open), open)
	}
	if open[0].Chat != chatRef(4242) {
		t.Fatalf("the run on the record belongs to %s, want this chat", open[0].Chat)
	}
	if open[0].StartedAt.IsZero() {
		t.Fatalf("the record does not say when the run started")
	}
}

// TestTheRunRecordDocumentSitsBesideTheStateDocument pins this deployment's choice: the record
// shares the state directory, the naming, and the privacy of the poll offset and the chat state.
// Where state lives is the bridge's business; what the file holds and how it is written is the
// centre's, and the centre's own tests pin those.
func TestTheRunRecordDocumentSitsBesideTheStateDocument(t *testing.T) {
	b, _ := newRecordBot(t)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")
	path := b.runLedgerFile()
	if filepath.Dir(path) != filepath.Dir(b.cfg.StateFile) {
		t.Fatalf("record dir %q, want beside %q", filepath.Dir(path), filepath.Dir(b.cfg.StateFile))
	}
	if filepath.Base(path) != "pibot-runs.json" {
		t.Fatalf("record name = %q, want pibot-runs.json", filepath.Base(path))
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat the record: %v", err)
	}
	if perm := st.Mode().Perm(); perm != 0600 {
		t.Fatalf("record mode = %o, want 0600", perm)
	}
}

// TestTheBridgeKeepsNoRunRecordRules walks the source of this package and asserts that what
// task 5.4 moved did not leave a copy behind: no document writer, no record field shape, no
// resume ladder and no stop-note budget in internal/bot, and all of them present in the centre
// file that took them over. It reads source rather than behaviour because the point of the move
// is where a rule can be changed -- a second writer or a second ladder would keep working until
// the two disagreed, which is after a crash.
func TestTheBridgeKeepsNoRunRecordRules(t *testing.T) {
	// The writer's shape, the document's field names, the ladder, and the note budget: each is a
	// rule the centre states once.
	// Each token is written without its closing quote on purpose: a field name the centre spells
	// out is carried with a tag whatever the tag's options are, and a shape copied into this
	// package would spell the same names out.
	forbidden := []string{
		`json:"session_ref`, `json:"chat_id`, `json:"started_at`,
		`json:"attempts`, `json:"next`, `json:"reason`, `json:"at`,
		"MarshalIndent", "os.Rename", "ResumePolicy{", "DefaultResumeUnit", "DefaultStopNoteLimit",
		"MaxStopNotes",
	}

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read the package directory: %v", err)
	}
	scanned := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		scanned++
		source, err := os.ReadFile(entry.Name())
		if err != nil {
			t.Fatalf("read %s: %v", entry.Name(), err)
		}
		for _, token := range forbidden {
			if strings.Contains(string(source), token) {
				t.Fatalf("%s still holds part of the run record: %q", entry.Name(), token)
			}
		}
	}
	if scanned == 0 {
		t.Fatalf("no source of this package was scanned")
	}

	centre, err := os.ReadFile(filepath.Join("..", "manager", "runledger_store.go"))
	if err != nil {
		t.Fatalf("read the centre's record: %v", err)
	}
	// The writer and the shape are here now; a move that only copied them would leave both sides
	// free to drift.
	for _, token := range []string{"MarshalIndent", "os.Rename", `json:"session_ref`, `json:"started_at`} {
		if !strings.Contains(string(centre), token) {
			t.Fatalf("the centre's record no longer holds %q: the move lost it instead of carrying it", token)
		}
	}
}
