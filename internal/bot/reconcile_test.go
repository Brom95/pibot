package bot

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/brom/pibot/internal/manager"
	tui "github.com/brom/pibot/internal/ui/telegram"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/pi"
	"github.com/brom/pibot/internal/telegram"
)

// chatWrites reports everything the bridge wrote to the chat: plain messages,
// drafts and edits. Reconciliation must write none of them.
//
// It takes the recorder's lock because a bridge can still be writing when a test looks:
// a scheduled resume fires from a timer goroutine, and a test that reads while that
// goroutine is live is reading a slice someone may be appending to.
func chatWrites(f *fakeTransport) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := append([]string{}, f.sentTexts...)
	for range f.drafts {
		out = append(out, "draft")
	}
	for range f.editedRichMessages {
		out = append(out, "edit")
	}
	return out
}

// resumingHarness is the adapter that can return a chat to a recorded session. It
// records what the centre handed it through the abstraction's own resume seam, so the
// tests can prove only data crossed: no prompt copy, no answer content, no composed
// restart text.
type resumingHarness struct {
	stubAgent
	refs     []string
	notices  []agent.ResumeRequest
	prompts  []string
	capable  bool
	switched []string
	// cutChats records what the bridge told the centre about runs the restart left open (row 12.7).
	cutChats []int64
}

func (h *resumingHarness) NoteCutRun(chatID int64, reason string) {
	if reason == "" {
		return
	}
	h.cutChats = append(h.cutChats, chatID)
}

func (h *resumingHarness) ResumeRun(ctx context.Context, req agent.ResumeRequest) error {
	h.notices = append(h.notices, req)
	h.refs = append(h.refs, string(req.Session))
	return nil
}

func (h *resumingHarness) SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []pi.ImageContent, attachments []string) error {
	h.prompts = append(h.prompts, text)
	return nil
}

// otherHarness resumes through its own door: different shape on purpose, so the
// bridge is proved not to depend on one harness's way of doing it.
type otherHarness struct {
	resumingHarness
	reopened []string
}

func (h *otherHarness) ResumeRun(ctx context.Context, req agent.ResumeRequest) error {
	h.reopened = append(h.reopened, "reopened:"+string(req.Session))
	return nil
}

func newReconcileBot(t *testing.T, harness allPorts) (*Bot, string) {
	t.Helper()
	dir := t.TempDir()
	return newBotWithState(filepath.Join(dir, "pibot-state.json"), harness), dir
}

// newBotWithState builds the bridge a restarted daemon would build, over the same
// state file, so a test can start twice over one ledger.
func newBotWithState(stateFile string, harness allPorts) *Bot {
	agentStub := harness
	b := &Bot{
		cfg: &config.Config{WorkingDir: filepath.Dir(stateFile), StateFile: stateFile},
		tg:  &fakeTransport{},

		drafts:         map[int64]*tui.Draft{},
		batches:        map[int64]*tui.BatchRun{},
		pendingDirName: map[int64]string{},
		bufferStates:   map[int64]*tui.BufferWindow{},
		stoppedChats:   map[int64]bool{}}
	wireAllPorts(b, agentStub)
	b.runs = newRunLedger(b.runLedgerFile())
	b.runs.Load()
	return b
}

func TestStartupReopensTheSessionOfAnUnfinishedRunAndTellsOnlyTheRestart(t *testing.T) {
	inner := &resumingHarness{}
	b, _ := newReconcileBot(t, inner)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")
	b.runs.RecordDelivery(chatRef(4242), contract.DeliveryRef("13837"))

	restarted := newRunLedger(b.runLedgerFile())
	restarted.Load()
	b.runs = restarted

	h := inner

	b.ReconcileRuns(context.Background())

	if len(h.notices) != 1 {
		t.Fatalf("resume attempts = %d, want 1", len(h.notices))
	}
	if h.notices[0].Session != "session-ref-1" {
		t.Fatalf("the adapter got %q, want the recorded reference", h.notices[0].Session)
	}
	if h.notices[0].Conversation != contract.ConversationIDFromInt64(4242) {
		t.Fatalf("request conversation = %q, want the chat's own identity 4242", h.notices[0].Conversation)
	}
	if h.notices[0].LastDelivery != "13837" {
		t.Fatalf("notice last delivery = %q, want 13837", h.notices[0].LastDelivery)
	}
	// Reconciliation drives the agent, not the chat: nothing was sent to Telegram.
	if writes := chatWrites(b.tg.(*fakeTransport)); len(writes) != 0 {
		t.Fatalf("reconciliation wrote to the chat: %+v", writes)
	}
	if len(h.prompts) != 0 {
		t.Fatalf("the bridge composed a prompt for the agent: %q", h.prompts)
	}
	// The continued run is the signal: the record stays open until the agent reports
	// its end, so no restart line is needed anywhere.
	if len(b.runs.OpenRuns()) != 1 {
		t.Fatalf("the reopened run was closed before it ended")
	}
}

func TestStartupResumesNothingForAFinishedDeliveredRun(t *testing.T) {
	h := &resumingHarness{}
	b, _ := newReconcileBot(t, h)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")
	b.runs.RecordDelivery(chatRef(4242), contract.DeliveryRef("13837"))
	b.runs.CloseRun(chatRef(4242))

	b.ReconcileRuns(context.Background())

	if len(h.notices) != 0 {
		t.Fatalf("a settled run was resumed: %+v", h.notices)
	}
	if writes := chatWrites(b.tg.(*fakeTransport)); len(writes) != 0 {
		t.Fatalf("a settled run wrote to the chat: %+v", writes)
	}
	if string(b.runs.LastDelivery(chatRef(4242))) != "13837" {
		t.Fatalf("the delivered identity was not kept for reconciliation")
	}
}

func TestASpentBurstStopsAndSaysSoOnce(t *testing.T) {
	h := &resumingHarness{}
	b, _ := newReconcileBot(t, h)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")
	for i := 0; i < manager.DefaultResumeBurst; i++ {
		b.runs.ChargeResume(chatRef(4242))
	}

	b.ReconcileRuns(context.Background())

	if len(h.notices) != 0 {
		t.Fatalf("a spent burst attempted another resume: %+v", h.notices)
	}
	if reason := b.runs.StopReason(chatRef(4242)); reason == "" {
		t.Fatalf("the stop was not recorded with a reason")
	}
	writes := chatWrites(b.tg.(*fakeTransport))
	if len(writes) != 1 {
		t.Fatalf("a run the bridge gave up on wrote %d lines to the chat, want the one line that says it stopped: %+v", len(writes), writes)
	}
	if !strings.Contains(writes[0], "stopped") || !strings.Contains(writes[0], "resume attempts exhausted") {
		t.Fatalf("the line the chat got does not say what stopped and why: %q", writes[0])
	}
	if len(b.runs.OpenRuns()) != 0 {
		t.Fatalf("an abandoned run is still open for the next restart: %+v", b.runs.OpenRuns())
	}
}

// A refused attempt is not a given-up run. The bridge still means to continue, so the
// chat hears nothing about the refusal: the line belongs to the giving up, not to a
// single failure.
func TestARefusedResumeAttemptStaysSilentInTheChat(t *testing.T) {
	h := &failingHarness{failFor: 4242}
	b, _ := newReconcileBot(t, h)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")

	b.ReconcileRuns(context.Background())

	if len(h.notices) != 1 {
		t.Fatalf("the attempt did not reach the adapter: %+v", h.notices)
	}
	if writes := chatWrites(b.tg.(*fakeTransport)); len(writes) != 0 {
		t.Fatalf("a refusal the bridge meant to retry reached the chat: %+v", writes)
	}
	if reason := b.runs.StopReason(chatRef(4242)); reason != "" {
		t.Fatalf("a chat the bridge still means to resume was abandoned: %q", reason)
	}
}

func TestASecondRestartDoesNotNotifyTheSameRunTwice(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "pibot-state.json")

	first := &resumingHarness{}
	b1 := newBotWithState(state, first)
	b1.runs.OpenRun(chatRef(4242), "session-ref-1")
	b1.ReconcileRuns(context.Background())
	if len(first.notices) != 1 {
		t.Fatalf("the first restart did not resume: %d attempts", len(first.notices))
	}

	second := &resumingHarness{}
	b2 := newBotWithState(state, second)
	b2.ReconcileRuns(context.Background())

	if len(second.notices) != 0 {
		t.Fatalf("the same run was resumed twice: %+v", second.notices)
	}
	if writes := chatWrites(b2.tg.(*fakeTransport)); len(writes) != 0 {
		t.Fatalf("the second restart wrote to the chat: %+v", writes)
	}
	if b2.runs.ResumeDelay(chatRef(4242)) <= 0 {
		t.Fatalf("the next attempt was not scheduled for later: %v", b2.runs.ResumeDelay(chatRef(4242)))
	}
}

func TestResumeHandsTheAdapterNoPromptAndNoAnswerContent(t *testing.T) {
	h := &resumingHarness{}
	b, _ := newReconcileBot(t, h)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")
	b.runs.ChargeResume(chatRef(4242)) // the wait is what a second attempt must respect
	b.runs.SetResumeBudget(chatRef(4242), 0, time.Time{})

	b.ReconcileRuns(context.Background())

	if len(h.notices) != 1 {
		t.Fatalf("attempts = %d, want 1", len(h.notices))
	}
	notice := h.notices[0]
	fields, err := json.Marshal(notice)
	if err != nil {
		t.Fatalf("marshal notice: %v", err)
	}
	var keys map[string]any
	if err := json.Unmarshal(fields, &keys); err != nil {
		t.Fatalf("notice is not data: %v", err)
	}
	// The request is the abstraction's own data, and nothing else: no prompt copy,
	// no answer text, no history. Its fields are agent.ResumeRequest's, and the
	// adapter's directory binding stays the adapter's (Dir arrives empty).
	for key := range keys {
		switch key {
		case "Conversation", "Session", "Dir", "LastDelivery":
		default:
			t.Fatalf("the request carries a field the abstraction does not own: %q in %s", key, fields)
		}
	}
	// The bridge never prompts the agent on the chat's behalf during reconciliation.
	if len(h.prompts) != 0 {
		t.Fatalf("the bridge sent a prompt of its own: %q", h.prompts)
	}
}

func TestADeliberatelyDifferentHarnessAdapterResumesTheSameRun(t *testing.T) {
	other := &otherHarness{}
	b, _ := newReconcileBot(t, other)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")

	b.ReconcileRuns(context.Background())

	if len(other.reopened) != 1 || other.reopened[0] != "reopened:session-ref-1" {
		t.Fatalf("the second adapter was driven its own way: %+v", other.reopened)
	}
	if len(other.notices) != 0 {
		t.Fatalf("the bridge reached into the first adapter's door: %+v", other.notices)
	}
}

func TestAnUnresumableAdapterIsRecordedWithAReason(t *testing.T) {
	plain := &stubAgent{}
	b, _ := newReconcileBot(t, plain)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")

	b.ReconcileRuns(context.Background())

	if reason := b.runs.StopReason(chatRef(4242)); reason == "" {
		t.Fatalf("an unresumable harness was not recorded with a reason")
	}
	if b.runs.ResumeAllowed(chatRef(4242)) {
		t.Fatalf("an unresumable chat was left open for endless attempts")
	}
	writes := chatWrites(b.tg.(*fakeTransport))
	if len(writes) != 1 {
		t.Fatalf("a run the bridge gave up on wrote %d lines to the chat, want the one line that says it stopped: %+v", len(writes), writes)
	}
	if !strings.Contains(writes[0], "stopped") || !strings.Contains(writes[0], "harness cannot return to a recorded session") {
		t.Fatalf("the line the chat got does not say what stopped and why: %q", writes[0])
	}
}

// failingHarness is the adapter that can resume but fails for one chat: the shape a
// real harness takes when one of its sessions is gone.
type failingHarness struct {
	resumingHarness
	failFor int64
}

func (h *failingHarness) ResumeRun(ctx context.Context, req agent.ResumeRequest) error {
	h.notices = append(h.notices, req)
	if req.Conversation == contract.ConversationIDFromInt64(h.failFor) {
		return fmt.Errorf("the recorded session is gone")
	}
	return nil
}

func TestOneChatResumeFailureDoesNotDragAnotherChat(t *testing.T) {
	h := &failingHarness{failFor: 4242}
	b, _ := newReconcileBot(t, h)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")
	b.runs.OpenRun(chatRef(99), "session-ref-2")

	b.ReconcileRuns(context.Background())

	if len(h.notices) != 2 {
		t.Fatalf("attempts = %d, want one per chat", len(h.notices))
	}
	if reason := b.runs.StopReason(chatRef(99)); reason != "" {
		t.Fatalf("the healthy chat was abandoned too: %q", reason)
	}
	if b.runs.BurstSpent(chatRef(4242)) {
		t.Fatalf("one failure spent the whole burst")
	}
	if b.runs.ResumeDelay(chatRef(4242)) <= 0 {
		t.Fatalf("the failed chat was not scheduled for later")
	}
	if writes := chatWrites(b.tg.(*fakeTransport)); len(writes) != 0 {
		t.Fatalf("the resume failure reached the chat: %+v", writes)
	}
	if len(b.runs.OpenRuns()) != 2 {
		t.Fatalf("a run was settled without the agent reporting its end: %+v", b.runs.OpenRuns())
	}
}

func TestTheSessionReferenceIsCarriedWithoutBeingRead(t *testing.T) {
	h := &resumingHarness{}
	b, _ := newReconcileBot(t, h)
	odd := "opaque-thing://not-a-path"
	b.runs.OpenRun(chatRef(4242), odd)

	b.ReconcileRuns(context.Background())

	if len(h.notices) != 1 || h.refs[0] != odd {
		t.Fatalf("the reference was not carried verbatim: %+v", h.refs)
	}
	data, err := os.ReadFile(b.runLedgerFile())
	if err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	if !strings.Contains(string(data), odd) {
		t.Fatalf("the ledger did not store the reference as given: %s", data)
	}
}

// 7.4: the mechanical guard that the rule cannot decay quietly.
func TestTheBridgeCarriesNoAgentVocabulary(t *testing.T) {
	for _, file := range []string{"ledger.go", "reconcile.go"} {
		data, err := os.ReadFile(filepath.Join("."+string(os.PathSeparator), file))
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		text := string(data)
		// Comment lines are excluded: the rule is about what the code names.
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			for _, banned := range []string{"switch_session", ".jsonl", "transcript", "tool_call", "tool_use", "claude", "anthropic", "openai", "/sessions/"} {
				if strings.Contains(strings.ToLower(line), banned) {
					t.Fatalf("%s names agent-specific machinery (%q): %s", file, banned, strings.TrimSpace(line))
				}
			}
		}
	}
}

func TestAPromptArrivingWhileAContinuationIsInFlightJoinsIt(t *testing.T) {
	h := &resumingHarness{}
	b, _ := newReconcileBot(t, h)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")

	b.ReconcileRuns(context.Background())

	if err := b.HandlePrompt(context.Background(), &telegram.TelegramMessage{
		Chat: telegram.TelegramChat{ID: 4242}, Text: "while you are at it, also check the tests",
	}); err != nil {
		t.Fatalf("prompt dispatch: %v", err)
	}
	// The new message goes through the ordinary hand-off: one prompt, no competing
	// run beside the continuation and no second reopen of the same session.
	if len(h.prompts) != 1 {
		t.Fatalf("prompts sent = %d, want the one ordinary hand-off", len(h.prompts))
	}
	if len(h.notices) != 1 {
		t.Fatalf("the session was reopened a second time: %+v", h.notices)
	}
}

func TestTheLedgerNotesReasonsAndKeepsOnlyTheFactsAskedFor(t *testing.T) {
	b, _ := newReconcileBot(t, &stubAgent{})
	b.runs.OpenRun(chatRef(4242), "session-ref-1")
	b.ReconcileRuns(context.Background())

	data, err := os.ReadFile(b.runLedgerFile())
	if err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("ledger is not one document: %v", err)
	}
	for key := range doc {
		switch key {
		case "open", "last", "resumed", "notes", "owed":
		default:
			t.Fatalf("the ledger grew a field nobody asked for: %q", key)
		}
	}
	text := strings.ToLower(string(data))
	for _, forbidden := range []string{"answer", "prompt text", "unfinished content", "snapshot", "transcript"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("the ledger stores %q: %s", forbidden, data)
		}
	}
}

// A drained outcome is settled work: the process that died delivered it and recorded
// that it was sent, so the bridge that starts next has nothing to reconcile and
// nothing to repeat.
func TestADrainedOutcomeLeavesNothingToReconcile(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "pibot-state.json")

	dying := newBotWithState(state, &resumingHarness{})
	dying.runs.OpenRun(chatRef(4242), "session-ref-1")
	dying.runs.RecordDelivery(chatRef(4242), contract.DeliveryRef("13837")) // the outcome line the dying process delivered
	dying.runs.CloseRun(chatRef(4242))                                      // and recorded as settled

	nextInner := &resumingHarness{}
	next := newBotWithState(state, nextInner)
	next.ReconcileRuns(context.Background())

	if len(nextInner.notices) != 0 {
		t.Fatalf("settled work was resumed again: %+v", nextInner.notices)
	}
	if writes := chatWrites(next.tg.(*fakeTransport)); len(writes) != 0 {
		t.Fatalf("the outcome line was repeated in the chat: %+v", writes)
	}
	if string(next.runs.LastDelivery(chatRef(4242))) != "13837" {
		t.Fatalf("the identity of the delivered outcome was lost")
	}
	if len(next.runs.OpenRuns()) != 0 {
		t.Fatalf("settled work was left open for reconciliation: %+v", next.runs.OpenRuns())
	}
}

// TestScheduledResumeAttemptsKeepComing pins the live defect the daemon showed: an
// attempt was planned, the timer woke, and nothing came of it -- the bridge fell silent
// after one attempt instead of spending the budget it had. A planned attempt is an
// appointment the bridge keeps, and the whole burst is spent before the run is let go.
func TestScheduledResumeAttemptsKeepComing(t *testing.T) {
	h := &failingHarness{failFor: 4242}
	b, _ := newReconcileBot(t, h)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")
	// The shape a restarted bridge inherits from the process that died: one attempt
	// already paid for, its short wait ending in 40ms, the run still unfinished.
	b.runs.SetBackoffUnit(40 * time.Millisecond)
	b.runs.SetResumeBudget(chatRef(4242), 1, time.Now().Add(40*time.Millisecond))

	b.ReconcileRuns(context.Background())

	// The ledger records the reason and the bridge then writes the line that says it stopped, and under a
	// loaded machine the second half can arrive a beat after the first. Waiting for both halves is not a
	// softened assertion: what is asserted below is still exactly one line, and it still has to say it
	// stopped.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && (b.runs.StopReason(chatRef(4242)) == "" || len(chatWrites(b.tg.(*fakeTransport))) == 0) {
		time.Sleep(20 * time.Millisecond)
	}
	if got := b.runs.ResumeAttempts(chatRef(4242)); got != manager.DefaultResumeBurst {
		t.Fatalf("attempts = %d, want the whole burst spent: a planned attempt was dropped", got)
	}
	if reason := b.runs.StopReason(chatRef(4242)); reason == "" {
		t.Fatal("the exhausted budget was not recorded in the ledger")
	}
	if open := b.runs.OpenRuns(); len(open) != 0 {
		t.Fatalf("an exhausted run stayed unfinished: %+v", open)
	}
	// Spending the burst is allowed to reach the chat exactly once: the line that says the
	// bridge stopped, not one line per attempt.
	writes := chatWrites(b.tg.(*fakeTransport))
	if len(writes) != 1 || !strings.Contains(writes[0], "stopped") {
		t.Fatalf("the bridge spoke about the budget %d times, want the one line that says it stopped:\n%s", len(writes), writes)
	}
}

// TestAContinuedRunIsNotDrivenTwiceAndStaysReconcilable holds the two halves of what a
// live restart showed. The bridge does not push a second agent into a chat whose run it
// has just continued -- the continued run is the signal it waits for. And the run it
// continued is still recorded as unfinished, so if that run dies too, a later start has
// something to reconcile instead of forgetting it.
func TestAContinuedRunIsNotDrivenTwiceAndStaysReconcilable(t *testing.T) {
	h := &resumingHarness{}
	b, dir := newReconcileBot(t, h)
	b.runs.OpenRun(chatRef(4242), "session-ref-1")
	b.runs.SetBackoffUnit(40 * time.Millisecond)
	b.runs.Save()

	b.ReconcileRuns(context.Background())

	if got := len(h.notices); got != 1 {
		t.Fatalf("resume attempts = %d, want exactly one: the bridge drove an agent into a chat it had just continued", got)
	}
	if !b.runs.HasOpenRun(chatRef(4242)) {
		t.Fatal("the continued run was not recorded as unfinished: its death would be forgotten")
	}
	time.Sleep(250 * time.Millisecond)
	if got := len(h.notices); got != 1 {
		t.Fatalf("attempts = %d after the wait, want the run left alone to work", got)
	}
	if writes := chatWrites(b.tg.(*fakeTransport)); len(writes) != 0 {
		t.Fatalf("the bridge spoke over the continued run:\n%s", writes)
	}

	// A later start over the same ledger finds the continued run and pays the rest of
	// its budget for it.
	h2 := &resumingHarness{}
	b2 := newBotWithState(filepath.Join(dir, "pibot-state.json"), h2)
	b2.ReconcileRuns(context.Background())
	if got := len(h2.notices); got != 1 {
		t.Fatalf("the later bridge made %d attempts, want one for the run the earlier one continued", got)
	}
	if h2.notices[0].Session != "session-ref-1" {
		t.Fatalf("the later bridge returned the chat to %q, want the recorded reference", h2.notices[0].Session)
	}
	if got := b2.runs.ResumeAttempts(chatRef(4242)); got != 2 {
		t.Fatalf("attempts = %d, want the budget carried across starts", got)
	}
}
