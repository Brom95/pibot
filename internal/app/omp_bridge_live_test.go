package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	agentpi "github.com/brom/pibot/internal/agent/pi"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	tgapi "github.com/brom/pibot/internal/telegram"
	bridge "github.com/brom/pibot/internal/ui/telegram"
)

// mockTelegramTransport stands in for the Telegram Bot API on the bridge's side of the seam. It records
// every message the bridge would have written to the chat, so a test can say what the reader would have
// read without a single request leaving the machine. The reply the bridge sends is the answer the centre's
// output bus carried, rendered into rich blocks; this transport keeps the words of each send.
type mockTelegramTransport struct {
	mu sync.Mutex
	// sentTexts is the words of every send and every rich edit, in order, however the bridge shaped them.
	sentTexts []string
	// finalAnswers is the words of the notifying rich messages (disable_notification=false): the run's final
	// answer travels this way, distinct from the silent interim blocks.
	finalAnswers []string
}

func (m *mockTelegramTransport) DeleteWebhook(context.Context, bool) error { return nil }

func (m *mockTelegramTransport) UploadPhoto(_ context.Context, _ int64, _ []byte, _ string, _ string, _ string, _ bool) (string, int64, error) {
	return "mock-file-id", 1, nil
}

func (m *mockTelegramTransport) DeleteMessage(_ context.Context, _ int64, _ int64) error { return nil }

func (m *mockTelegramTransport) GetUpdates(context.Context, int64, int, int, []string) ([]tgapi.TelegramUpdate, error) {
	return nil, nil
}

func (m *mockTelegramTransport) SendMessage(_ context.Context, _ int64, text string, _ string, _ bool, _ int64) (any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sentTexts = append(m.sentTexts, text)
	return map[string]any{"message_id": 1}, nil
}

func (m *mockTelegramTransport) SendMessageWithMarkup(_ context.Context, _ int64, text string, _ string, _ bool, _ map[string]any) (any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sentTexts = append(m.sentTexts, text)
	return map[string]any{"message_id": 1}, nil
}

func (m *mockTelegramTransport) SendRichMessage(_ context.Context, _ int64, rich map[string]any, disable bool, _ map[string]any, _ int64) (any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	txt := mockRichText(rich)
	m.sentTexts = append(m.sentTexts, txt)
	if !disable {
		m.finalAnswers = append(m.finalAnswers, txt)
	}
	return nil, nil
}

func (m *mockTelegramTransport) SendRichMessageDraft(context.Context, int64, int64, map[string]any, bool) (any, error) {
	return nil, nil
}

func (m *mockTelegramTransport) EditMessageTextRich(_ context.Context, _ int64, _ int64, rich map[string]any, _ map[string]any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sentTexts = append(m.sentTexts, mockRichText(rich))
	return nil
}

func (m *mockTelegramTransport) EditMessageTextWithMarkup(_ context.Context, _ int64, _ int64, text string, _ string, _ map[string]any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sentTexts = append(m.sentTexts, text)
	return nil
}

func (m *mockTelegramTransport) DownloadFile(context.Context, string, string) error { return nil }

func (m *mockTelegramTransport) SendDocumentFromPath(context.Context, int64, string, string, string, string) error {
	return nil
}

func (m *mockTelegramTransport) AnswerCallbackQuery(context.Context, string) error { return nil }

func (m *mockTelegramTransport) SetMyCommands(context.Context, tgapi.CommandScope, []tgapi.Command) error {
	return nil
}

func (m *mockTelegramTransport) SendChatAction(context.Context, int64, string) error { return nil }

// delivered returns every word the mocked chat received, joined, so a test can ask whether the answer
// reached the reader however the bridge shaped it.
func (m *mockTelegramTransport) delivered() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return strings.Join(m.sentTexts, "\n")
}

// finalAnswer returns the notifying rich messages (the run's final answer), or "" if none arrived.
func (m *mockTelegramTransport) finalAnswer() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return strings.Join(m.finalAnswers, "\n")
}

func mockRichText(rich map[string]any) string {
	blocks, _ := rich["blocks"].([]map[string]any)
	out := []string{}
	for _, block := range blocks {
		out = append(out, mockBlockText(block))
	}
	return strings.Join(out, "\n")
}

func mockBlockText(block map[string]any) string {
	switch body := block["text"].(type) {
	case string:
		return body
	case []map[string]any:
		parts := []string{}
		for _, piece := range body {
			if t, ok := piece["text"].(string); ok {
				parts = append(parts, t)
			}
		}
		return strings.Join(parts, "")
	}
	if items, ok := block["items"].([]map[string]any); ok {
		parts := []string{}
		for _, item := range items {
			parts = append(parts, mockBlockText(item))
		}
		return strings.Join(parts, "\n")
	}
	return ""
}

// memSettingsStore is the bridge's settings store held in memory: the test asks nothing of a settings file.
type memSettingsStore struct{}

func (s *memSettingsStore) KeepAllowedUser(int64) error { return nil }
func (s *memSettingsStore) KeepHarness(string) error    { return nil }

// TestTheRealOmpHarnessAnswersThroughTheBridgeWithTelegramMocked drives a reader's message through the
// real bridge with the Telegram Bot API stood in by mockTelegramTransport, and the centre raising the real
// omp binary. Nothing is faked on the agent side: the words travel message -> bridge -> centre -> omp ->
// centre output bus -> bridge -> the mocked chat, and the test reads the answer back off the mock.
//
// Set PIBOT_REAL_HARNESS_TEST=1 to let it raise; a real run spends model tokens and needs omp installed.
func TestTheRealOmpHarnessAnswersThroughTheBridgeWithTelegramMocked(t *testing.T) {
	if os.Getenv("PIBOT_REAL_HARNESS_TEST") != "1" {
		t.Skip("set PIBOT_REAL_HARNESS_TEST=1 to raise the real omp harness; a real run spends model tokens")
	}
	if _, err := exec.LookPath("omp"); err != nil {
		t.Skip("omp is not on the search path, so there is no real harness to raise")
	}

	dir := t.TempDir()
	centre := manager.NewManager("omp", nil, dir, 4)
	centre.SetLiveAgent(agentpi.NewLauncher("omp", nil))
	centre.SetStateFile(filepath.Join(dir, "pibot-state.json"))
	centre.SetWorkSource(workReader{})

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	if err := centre.Init(ctx); err != nil {
		t.Fatalf("the centre refused to initialise: %v", err)
	}
	defer centre.CloseAll(context.WithoutCancel(ctx))

	const chatID int64 = 555001
	if _, err := centre.GetOrCreate(ctx, chatID, dir); err != nil {
		t.Fatalf("the centre could not raise the omp session: %v", err)
	}

	// The run record and the centre's side of the seam are raised the way the composition root raises them.
	runs := manager.NewRunLedgerStore(filepath.Join(dir, "runs.json"))
	host := manager.NewCentreFor(centre, runs).WithDefaultDir(dir)

	const allowedUser int64 = 555001
	mock := &mockTelegramTransport{}
	cfg := &bridge.Settings{
		WorkingDir:            dir,
		TelegramAllowedUserID: allowedUser,
		MaxSessions:           4,
		TempDir:               dir,
		Harness:               "omp",
		Harnesses:             []string{"omp"},
	}
	bot, err := bridge.New(cfg, mock, &memSettingsStore{}, runs, host)
	if err != nil {
		t.Fatalf("the bridge could not be built: %v", err)
	}
	// Join the bridge to the centre's output bus the way the composition root does, so the run's events are
	// carried onto the mocked chat.
	bot.JoinRunStream(centre.OutputBus())

	// Capture the run's ending on the same bus, independently of the bridge, to read the answer the centre
	// produced.
	events := make(chan contract.Event, 512)
	centre.OutputBus().Subscribe(events)

	const prompt = "Привет! Это проверка живого вызова omp через мост с замоченным телеграмом. Ответь одним коротким предложением."
	update := &tgapi.TelegramUpdate{
		UpdateID: 1,
		Message: &tgapi.TelegramMessage{
			ID:   100,
			From: &tgapi.TelegramUser{ID: allowedUser},
			Chat: tgapi.TelegramChat{ID: chatID, Type: "private"},
			Text: prompt,
		},
	}
	if err := bot.HandleUpdate(ctx, update); err != nil {
		t.Fatalf("the bridge could not handle the reader's message: %v", err)
	}

	// The run's ending carries the answer the real omp wrote.
	deadline := time.After(3 * time.Minute)
	var answer string
	for answer == "" {
		select {
		case ev := <-events:
			switch ev.Kind {
			case contract.RunEnd:
				answer = ev.Text
			case contract.RunError:
				t.Fatalf("the run ended in error rather than an answer: %s", ev.Text)
			}
		case <-deadline:
			t.Fatal("the run never reached an ending within the bound")
		case <-ctx.Done():
			t.Fatalf("the context ended before the run did: %v", ctx.Err())
		}
	}
	if strings.TrimSpace(answer) == "" {
		t.Fatal("the run reached an ending but carried no answer text")
	}
	t.Logf("the real omp harness answered: %q", answer)

	// The answer must travel on to the mocked chat. The bridge renders after the ending, asynchronously, so
	// wait for words to land on the mock, then say whether they carry the answer.
	if !waitFor(func() bool { return strings.TrimSpace(mock.delivered()) != "" }, 30*time.Second) {
		t.Fatalf("nothing reached the mocked Telegram chat after the run")
	}
	delivered := mock.delivered()
	t.Logf("the mocked Telegram received: %q", snippet(delivered, 400))
	t.Logf("the mocked Telegram's notifying final answer: %q", snippet(mock.finalAnswer(), 400))
	if !sharesSubstance(answer, delivered) {
		t.Fatalf("the words the mocked chat received do not carry the answer: answer=%q delivered=%q", answer, snippet(delivered, 400))
	}
}

func waitFor(cond func() bool, bound time.Duration) bool {
	deadline := time.After(bound)
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-deadline:
			return false
		case <-tick.C:
			if cond() {
				return true
			}
		}
	}
}

// sharesSubstance says whether the delivered text carries the answer: a word of substance (more than two
// runes, not a particle) of the answer appears in what the mocked chat received. The bridge may re-shape the
// answer's markup on the way out, so an exact match is the wrong test; shared substance is the right one.
func sharesSubstance(answer, delivered string) bool {
	got := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(delivered)) {
		got[w] = true
	}
	for _, w := range strings.Fields(strings.ToLower(answer)) {
		w = strings.Trim(w, " .!?,;:\n\t«»\"")
		if len([]rune(w)) <= 2 {
			continue
		}
		if got[w] {
			return true
		}
	}
	return false
}

func snippet(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > n {
		s = s[:n]
	}
	return s
}
