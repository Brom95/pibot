package telegram

import (
	"context"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
	"sync"
	"testing"
	"time"
)

// This file holds rows 2.2 and 2.3 of stale-question-controls-and-late-callback-answers. What the reader
// reported is the acceptance test: a press must react visibly even while the daemon is busy working. The
// measured shape (row 1.1) was one loop that both reads Telegram and works on what it read: a run held that
// loop for 122 seconds, the presses made during it were read only afterwards, and every answer the daemon
// then tried to send was refused as too old - eight presses with no reaction at all.
//
// The seam these tests drive is the poll loop itself (Bot.Run), because that is where a press either waits
// behind run work or does not.

// pressRecorder keeps the order of events the two stubs produce, and lets a test wait for one event instead
// of sleeping and hoping.
type pressRecorder struct {
	mu     sync.Mutex
	events []string
	Signal chan string
}

func newPressRecorder() *pressRecorder { return &pressRecorder{Signal: make(chan string, 64)} }

func (r *pressRecorder) add(event string) {
	r.mu.Lock()
	r.events = append(r.events, event)
	r.mu.Unlock()
	select {
	case r.Signal <- event:
	default:
	}
}

func (r *pressRecorder) order() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.events...)
}

// waitForPressEvent waits for one named event and reports where in the order it landed. It only ever blocks
// up to the deadline, and a deadline that passes is itself the failure these tests are about: the press went
// without a reaction.
func waitForPressEvent(t *testing.T, r *pressRecorder, want string, within time.Duration) int {
	t.Helper()
	deadline := time.After(within)
	seen := 0
	for {
		select {
		case event := <-r.Signal:
			if event == want {
				return seen
			}
			seen++
		case <-deadline:
			t.Fatalf("no %q happened within %s; the events this daemon produced in order: %v", want, within, r.order())
		}
	}
}

// eventPos reports where one event landed in the recorded order, and -1 when it never happened. The order is
// read from one snapshot: comparing positions across separately awaited events would compare counters that each
// started at zero, and that is a measurement of the test rather than of the daemon.
func eventPos(order []string, want string) int {
	for i, event := range order {
		if event == want {
			return i
		}
	}
	return -1
}

// pressQueueTransport is the Telegram this test talks to. It hands out the batches it was given, one per
// poll, and then parks in the long poll until the test cancels the context - the way a real long poll sits
// open while nothing arrives.
type pressQueueTransport struct {
	rec     *pressRecorder
	batches [][]telegram.TelegramUpdate
	blank   chan struct{}
	mu      sync.Mutex
}

func (s *pressQueueTransport) GetUpdates(ctx context.Context, offset int64, limit int, timeoutSec int, allowedUpdates []string) ([]telegram.TelegramUpdate, error) {
	s.mu.Lock()
	if len(s.batches) > 0 {
		batch := s.batches[0]
		s.batches = s.batches[1:]
		s.mu.Unlock()
		return batch, nil
	}
	s.mu.Unlock()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-s.blank:
		return nil, nil
	}
}

func (s *pressQueueTransport) AnswerCallbackQuery(ctx context.Context, callbackID string) error {
	s.rec.add("ack:" + callbackID)
	return nil
}

func (s *pressQueueTransport) EditMessageTextWithMarkup(ctx context.Context, chatID int64, messageID int64, text string, parseMode string, replyMarkup map[string]any) error {
	s.rec.add("edit")
	return nil
}

func (s *pressQueueTransport) DeleteWebhook(ctx context.Context, dropPendingUpdates bool) error {
	return nil
}

func (s *pressQueueTransport) UploadPhoto(ctx context.Context, chatID int64, data []byte, filename string, mimeType string, caption string, disableNotification bool) (string, int64, error) {
	return "stub-file-id", 1, nil
}

func (s *pressQueueTransport) DeleteMessage(ctx context.Context, chatID int64, messageID int64) error {
	return nil
}
func (s *pressQueueTransport) SendMessage(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool, replyTo int64) (any, error) {
	return map[string]any{"message_id": 1}, nil
}
func (s *pressQueueTransport) SendMessageWithMarkup(ctx context.Context, chatID int64, text string, parseMode string, disableNotification bool, replyMarkup map[string]any) (any, error) {
	return map[string]any{"message_id": 1}, nil
}
func (s *pressQueueTransport) SendRichMessage(ctx context.Context, chatID int64, richMessage map[string]any, disableNotification bool, replyMarkup map[string]any, replyTo int64) (any, error) {
	return map[string]any{"message_id": 1}, nil
}
func (s *pressQueueTransport) SendRichMessageDraft(ctx context.Context, chatID int64, DraftID int64, richMessage map[string]any, canStop bool) (any, error) {
	return map[string]any{"message_id": 1}, nil
}
func (s *pressQueueTransport) EditMessageTextRich(ctx context.Context, chatID int64, messageID int64, richMessage map[string]any, replyMarkup map[string]any) error {
	return nil
}
func (s *pressQueueTransport) DownloadFile(ctx context.Context, fileID string, destPath string) error {
	return nil
}

// SendDocumentFromPath takes the document send the seam now carries and records nothing: these tests stand on
// the press queue, not on what reached the chat.
func (s *pressQueueTransport) SendDocumentFromPath(ctx context.Context, chatID int64, path string, filename string, mimeType string, caption string) error {
	return nil
}
func (s *pressQueueTransport) SetMyCommands(ctx context.Context, scope telegram.CommandScope, commands []telegram.Command) error {
	return nil
}
func (s *pressQueueTransport) SendChatAction(ctx context.Context, chatID int64, action string) error {
	return nil
}

// blockingHarness is the centre these tests stand on. Its first job is to be the work that keeps the daemon
// busy - the shape a run has in the real bridge - and it does that by standing in SetRegistered until the
// test releases it. Its second job is to answer question taps, and to say in which order the taps were worked.
type blockingHarness struct {
	allPorts
	rec     *pressRecorder
	entered chan struct{}
	release chan struct{}
	// promptHold, when set, is a prompt handoff that does not finish on its own: the shape a real run has
	// while the agent is still thinking. A prompt held here is what the other side must not share a worker with.
	promptHold chan struct{}
	mu         sync.Mutex
}

func (h *blockingHarness) SetRegistered(chatID int64, project string) error {
	h.rec.add("busy:work")
	select {
	case h.entered <- struct{}{}:
	default:
	}
	<-h.release
	return nil
}

func (h *blockingHarness) AnswerDialogIndex(chatID int64, token string, index int) bool {
	h.rec.add("answer:" + token)
	return true
}

// SendPrompt is how upstream reaches the agent: a real centre can stand in this call for as long as the run
// thinks. Held open, it is exactly the work that used to hold the side that also works out control answers.
func (h *blockingHarness) SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []agent.Image, attachments []string) error {
	h.rec.add("prompt:" + text)
	if h.promptHold != nil {
		select {
		case <-h.promptHold:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	h.rec.add("promptdone:" + text)
	return nil
}

func (h *blockingHarness) RefuseDialog(chatID int64, token string) bool { return true }
func (h *blockingHarness) AnswerSoleQuestion(int64, string) (manager.OpenDialog, bool) {
	return manager.OpenDialog{}, false
}
func (h *blockingHarness) OpenAnswerableQuestionCount(int64) int              { return 0 }
func (h *blockingHarness) OpenAnswerableQuestions(int64) []manager.OpenDialog { return nil }
func (h *blockingHarness) StatusLineEnabled(int64) bool                       { return false }
func (h *blockingHarness) SetStatusLineEnabled(int64, bool) error             { return nil }

// ListSessions is answered with an empty list: this test is about when a press is answered, not about what a
// session screen looks like.
func (h *blockingHarness) Sessions(context.Context, string) ([]agent.SessionMeta, error) {
	return nil, nil
}

// The rest of the centre this test stands on answers with emptiness: the screens the bridge builds out of
// these answers are not what this test is about, and a stub that panics the moment the bridge asks a question
// it never promised to answer would hide the fact these tests drive the poll loop at all.
func (h *blockingHarness) AgentCommands(context.Context, int64) ([]agent.CommandSpec, error) {
	return nil, nil
}
func (h *blockingHarness) RefreshAgentCommands(context.Context, int64) error { return nil }
func (h *blockingHarness) HasAgentCommands(int64) bool                       { return false }
func (h *blockingHarness) PersistedChats() []manager.PersistedChat           { return nil }
func (h *blockingHarness) WarmAgentCommands(context.Context, int64) error    { return nil }
func (h *blockingHarness) DetailLevels(int64) manager.DetailLevels           { return manager.DetailLevels{} }
func (h *blockingHarness) ProjectDirs() []string                             { return nil }
func (h *blockingHarness) MergedProjectDirs() []string                       { return nil }
func (h *blockingHarness) LastDir(int64) string                              { return "" }
func (h *blockingHarness) LastSession(int64) string                          { return "" }
func (h *blockingHarness) SessionName(int64) string                          { return "" }
func (h *blockingHarness) SessionCount() int                                 { return 0 }

// privateCallback builds the callback as this interface actually delivers it: a private chat carrying the
// question message the control was pressed on.
func privateCallback(id string, data string, messageID int64) *telegram.TelegramCallbackQuery {
	return &telegram.TelegramCallbackQuery{
		ID:   id,
		Data: data,
		Message: &telegram.TelegramMessage{
			ID:   messageID,
			Text: tappedQuestionText,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
		},
	}
}

func pressQueueBot(t *testing.T, tg *pressQueueTransport, h *blockingHarness) *Bot {
	t.Helper()
	b := &Bot{
		cfg:            &Settings{WorkingDir: t.TempDir(), StateFile: t.TempDir() + "/pibot-state.json", TelegramAllowedUserID: 0},
		tg:             tg,
		drafts:         map[int64]*Draft{},
		batches:        map[int64]*BatchRun{},
		pendingDirName: map[int64]string{},
		bufferStates:   map[int64]*BufferWindow{},
		runs:           manager.NewRunLedgerStore(t.TempDir() + "/press-ledger.json"),
	}
	wireAllPorts(b, h)
	return b
}

// TestAPressMadeWhileTheDaemonIsBusyIsAcknowledgedAnyway is row 2.2. It puts a press behind work that does
// not finish on its own, and holds one rule: the reader must still be told that its press was seen - the
// client spinner has to end - while that work is standing in the way. Until the reading side and the working
// side are two different sides, the press cannot even be read, and nothing answers it.
func TestAPressMadeWhileTheDaemonIsBusyIsAcknowledgedAnyway(t *testing.T) {
	rec := newPressRecorder()
	h := &blockingHarness{rec: rec, entered: make(chan struct{}, 1), release: make(chan struct{})}
	tg := &pressQueueTransport{rec: rec, blank: make(chan struct{}), batches: [][]telegram.TelegramUpdate{
		{{UpdateID: 11, Callback: &telegram.TelegramCallbackQuery{ID: "busy-1", Data: "dir:proj", Message: &telegram.TelegramMessage{ID: 900, Chat: telegram.TelegramChat{ID: 42, Type: "private"}}}}},
		{{UpdateID: 12, Callback: privateCallback("press-2", "dlg:7:1", 901)}},
	}}
	b := pressQueueBot(t, tg, h)

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() { runDone <- b.Run(ctx) }()

	// The work that keeps the daemon busy has begun, and it is not finished.
	select {
	case <-h.entered:
	case <-time.After(3 * time.Second):
		cancel()
		<-runDone
		t.Fatalf("the busy work never began, so this test proved nothing: %v", rec.order())
	}

	// The press made behind that work has to be answered while the work is still standing there - the test has
	// not released that work yet, and the acknowledgement has already landed.
	waitForPressEvent(t, rec, "ack:press-2", 3*time.Second)

	close(h.release)

	waitForPressEvent(t, rec, "answer:7", 3*time.Second)
	waitForPressEvent(t, rec, "edit", 3*time.Second)
	order := rec.order()
	ackPos, answerPos, editPos := eventPos(order, "ack:press-2"), eventPos(order, "answer:7"), eventPos(order, "edit")
	if ackPos > answerPos {
		t.Fatalf("the press was acknowledged only after its own answer was worked out (%d then %d in %v): the reader waited on a spinner for the work behind it", ackPos, answerPos, order)
	}
	if answerPos > editPos {
		t.Fatalf("the question message was written before its tap was resolved (%d before %d in %v)", answerPos, editPos, order)
	}

	cancel()
	if err := <-runDone; err != nil && ctx.Err() == nil {
		t.Fatalf("the poll loop ended with a failure: %v", err)
	}
}

// TestPressesOfTheSameChatAreWorkedInArrivalOrder keeps the other half honest: acknowledging a press early
// must not reorder the work behind the presses, because a chat that answered a question twice in a row means
// the first answer was meant for the first question it was aimed at.
func TestPressesOfTheSameChatAreWorkedInArrivalOrder(t *testing.T) {
	rec := newPressRecorder()
	h := &blockingHarness{rec: rec, entered: make(chan struct{}, 1), release: make(chan struct{})}
	tg := &pressQueueTransport{rec: rec, blank: make(chan struct{}), batches: [][]telegram.TelegramUpdate{
		{
			{UpdateID: 21, Callback: privateCallback("press-a", "dlg:7:1", 910)},
			{UpdateID: 22, Callback: privateCallback("press-b", "dlg:8:2", 911)},
		},
	}}
	b := pressQueueBot(t, tg, h)

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() { runDone <- b.Run(ctx) }()

	waitForPressEvent(t, rec, "answer:7", 3*time.Second)
	waitForPressEvent(t, rec, "answer:8", 3*time.Second)
	order := rec.order()
	if eventPos(order, "answer:7") > eventPos(order, "answer:8") {
		t.Fatalf("the two presses of one chat were worked out of arrival order: %v", order)
	}
	if eventPos(order, "ack:press-b") > eventPos(order, "answer:7") {
		t.Fatalf("a press was left unacknowledged behind the work of an earlier press: %v", order)
	}

	cancel()
	if err := <-runDone; err != nil && ctx.Err() == nil {
		t.Fatalf("the poll loop ended with a failure: %v", err)
	}
}
