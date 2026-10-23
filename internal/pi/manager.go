package pi

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

const TelegramPrefix = "[telegram]"

// DefaultIdleTimeout is the default window a detached session is kept alive
// after the agent settles before it is cleaned up.
const DefaultIdleTimeout = 10 * time.Minute

// Harness is the agent harness adapter boundary used by the telegram bridge.
// The concrete *Manager implements it; future harnesses (for example Qwen Code)
// implement the same interface behind the bridge.
type Harness interface {
	SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []ImageContent, attachments []string) error
	Abort(ctx context.Context, chatID int64) error
	Compact(ctx context.Context, chatID int64, instruction string) error
	State(ctx context.Context, chatID int64) (string, error)
	SetDir(ctx context.Context, chatID int64, dir string) error
	Close(ctx context.Context, chatID int64) error
	CloseAll(ctx context.Context)
	Create(ctx context.Context, chatID int64, dir string) (*Session, error)
	Detach(ctx context.Context, chatID int64) error
	Reattach(ctx context.Context, chatID int64, dir string) (*Session, error)
}

var _ Harness = (*Manager)(nil)

type Manager struct {
	mu           sync.Mutex
	sessions     map[int64]*Session
	detached     map[int64]*Session
	maxSessions  int
	cliPath      string
	args         []string
	cwd          string
	finalHandler func(chatID int64, text string, stopReason string, errMsg string)
	busyHandler  func(chatID int64, running bool)
	idleTimeout  time.Duration
}

func NewManager(cliPath string, args []string, cwd string, maxSessions int) *Manager {
	if maxSessions <= 0 {
		maxSessions = 8
	}
	return &Manager{
		sessions:     map[int64]*Session{},
		detached:     map[int64]*Session{},
		maxSessions:  maxSessions,
		cliPath:      cliPath,
		args:         args,
		cwd:          cwd,
		finalHandler: nil,
		busyHandler:  nil,
		idleTimeout:  DefaultIdleTimeout,
	}
}

func (m *Manager) SetFinalHandler(fn func(chatID int64, text string, stopReason string, errMsg string)) {
	m.finalHandler = fn
}

func (m *Manager) SetBusyHandler(fn func(chatID int64, running bool)) {
	m.busyHandler = fn
}

func (m *Manager) SetIdleTimeout(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if d <= 0 {
		d = DefaultIdleTimeout
	}
	m.idleTimeout = d
}

func (m *Manager) GetOrCreate(ctx context.Context, chatID int64, dir string) (*Session, error) {
	return m.GetSession(ctx, chatID, dir)
}

// GetSession returns the session for a chat, creating it in the given project
// directory when it does not exist yet.
func (m *Manager) GetSession(ctx context.Context, chatID int64, dir string) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[chatID]; ok {
		return s, nil
	}
	if len(m.sessions) >= m.maxSessions {
		var oldestVal *Session
		for _, v := range m.sessions {
			oldestVal = v
			break
		}
		if oldestVal != nil {
			m.removeLocked(ctx, oldestVal)
		}
	}
	return m.startLocked(ctx, chatID, dir)
}

// Create starts a new session for a chat in the given directory, replacing any
// previously known session for that chat.
func (m *Manager) Create(ctx context.Context, chatID int64, dir string) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[chatID]; ok {
		m.removeLocked(ctx, s)
	}
	return m.startLocked(ctx, chatID, dir)
}

// Detach clears the chat's routing entry and keeps the session alive until the
// agent settles; cleanup happens after the idle timeout elapses.
func (m *Manager) Detach(ctx context.Context, chatID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[chatID]
	if !ok {
		return nil
	}
	delete(m.sessions, chatID)
	s.mu.Lock()
	s.detached = true
	s.mu.Unlock()
	m.detached[chatID] = s
	return nil
}

// Reattach returns the session for a chat in the given directory, reusing a
// detached idle session within the idle window, or creating a new one.
func (m *Manager) Reattach(ctx context.Context, chatID int64, dir string) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[chatID]; ok {
		if s.Dir == dir {
			return s, nil
		}
		m.removeLocked(context.Background(), s)
	}
	for k, s := range m.detached {
		if s.ChatID == chatID && s.Dir == dir {
			delete(m.detached, k)
			s.mu.Lock()
			s.detached = false
			s.mu.Unlock()
			m.sessions[chatID] = s
			return s, nil
		}
	}
	return m.startLocked(ctx, chatID, dir)
}

func (m *Manager) startLocked(ctx context.Context, chatID int64, dir string) (*Session, error) {
	s := &Session{ChatID: chatID, Dir: dir, Status: "idle", Manager: m, ctx: ctx}
	cli, err := Start(ctx, m.cliPath, m.args, dir)
	if err != nil {
		return nil, err
	}
	s.Client = cli
	if m.finalHandler != nil {
		s.onFinal = m.finalHandler
	}
	if s.Client != nil {
		s.unsub = s.Client.Subscribe(func(ev map[string]any) {
			s.handleEvent(ev)
		})
	}
	m.sessions[chatID] = s
	return s, nil
}

func (m *Manager) removeLocked(ctx context.Context, s *Session) {
	if s.unsub != nil {
		s.unsub()
	}
	if s.Client != nil {
		_ = s.Client.Stop(ctx)
	}
	delete(m.sessions, s.ChatID)
}

// Get returns the session for a chat without creating it.
func (m *Manager) Get(chatID int64) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[chatID]
	if !ok {
		return nil, nil
	}
	return s, nil
}

func (m *Manager) Close(ctx context.Context, chatID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[chatID]
	if !ok {
		return nil
	}
	m.removeLocked(ctx, s)
	return nil
}

func (m *Manager) CloseAll(ctx context.Context) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.sessions {
		m.removeLocked(ctx, s)
	}
	m.sessions = map[int64]*Session{}
}

func (m *Manager) SetDir(ctx context.Context, chatID int64, dir string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[chatID]
	if !ok {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Dir = dir
	return nil
}

func (m *Manager) SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []ImageContent, attachments []string) error {
	s, err := m.GetSession(ctx, chatID, dir)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Status == "running" {
		s.queue = append(s.queue, text)
		return nil
	}
	s.Status = "running"
	s.textBuf.Reset()
	message := TelegramPrefix + " " + text
	if len(attachments) > 0 {
		message += "\n\nTelegram attachments were saved locally:\n- " + strings.Join(attachments, "\n- ")
	}
	resp, err := s.Client.Send(ctx, map[string]any{
		"type":    "prompt",
		"message": message,
		"images":  toImagesJSON(images),
	})
	if err != nil {
		s.Status = "idle"
		return err
	}
	if !resp.Success {
		s.Status = "idle"
		return fmt.Errorf("pi prompt failed: %s", resp.Error)
	}
	return nil
}

func (m *Manager) Abort(ctx context.Context, chatID int64) error {
	s, err := m.Get(chatID)
	if err != nil {
		return err
	}
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Status != "running" {
		return nil
	}
	s.Status = "running"
	_, abortErr := s.Client.Abort(ctx)
	if abortErr != nil {
		return abortErr
	}
	return nil
}

func (m *Manager) Compact(ctx context.Context, chatID int64, instruction string) error {
	s, err := m.Get(chatID)
	if err != nil {
		return err
	}
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Status != "running" {
		return nil
	}
	s.Status = "running"
	resp, err := s.Client.Compact(ctx, instruction)
	if err != nil {
		s.Status = "idle"
		return err
	}
	if !resp.Success {
		s.Status = "idle"
		return fmt.Errorf("pi compact failed: %s", resp.Error)
	}
	return nil
}

func (m *Manager) State(ctx context.Context, chatID int64) (string, error) {
	s, err := m.Get(chatID)
	if err != nil {
		return "idle", err
	}
	if s == nil {
		return "idle", nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Status == "running" {
		return "running", nil
	}
	return "idle", nil
}

func (m *Manager) OnSessionSettled(s *Session) {
	s.mu.Lock()
	detached := s.detached
	status := s.Status
	s.mu.Unlock()
	if !detached || status != "idle" {
		return
	}
	go m.runIdleCleanup(s)
}

func (m *Manager) runIdleCleanup(s *Session) {
	m.mu.Lock()
	idleTimeout := m.idleTimeout
	_, stillDetached := m.detached[s.ChatID]
	m.mu.Unlock()
	if !stillDetached {
		return
	}
	timer := time.NewTimer(idleTimeout)
	defer timer.Stop()
	<-timer.C
	m.mu.Lock()
	delete(m.detached, s.ChatID)
	m.mu.Unlock()
	s.mu.Lock()
	s.detached = false
	s.mu.Unlock()
	if s.unsub != nil {
		s.unsub()
	}
	if s.Client != nil {
		_ = s.Client.Stop(context.Background())
	}
}

func (m *Manager) notifyBusy(chatID int64, running bool) {
	if m.busyHandler == nil {
		return
	}
	m.busyHandler(chatID, running)
}

func toImagesJSON(images []ImageContent) []map[string]any {
	if len(images) == 0 {
		return nil
	}
	converted := make([]map[string]any, 0, len(images))
	for _, img := range images {
		converted = append(converted, map[string]any{"type": img.Type, "data": img.Data, "mimeType": img.MimeType})
	}
	return converted
}

type Session struct {
	ChatID   int64
	Dir      string
	Client   *Client
	Manager  *Manager
	ctx      context.Context
	Status   string
	mu       sync.Mutex
	textBuf  strings.Builder
	queue    []string
	onFinal  func(chatID int64, text string, stopReason string, errMsg string)
	unsub    func()
	detached bool
}

func (s *Session) handleEvent(ev map[string]any) {
	t, _ := ev["type"].(string)
	switch t {
	case "agent_start":
		s.mu.Lock()
		s.Status = "running"
		s.mu.Unlock()
		if s.Manager != nil {
			s.Manager.notifyBusy(s.ChatID, true)
		}
	case "agent_end":
		s.finish(ev)
	case "agent_settled":
		s.mu.Lock()
		if s.Status == "running" {
			s.Status = "idle"
		}
		s.mu.Unlock()
		if s.Manager != nil {
			s.Manager.notifyBusy(s.ChatID, false)
			s.Manager.OnSessionSettled(s)
		}
	}
}

func (s *Session) finish(ev map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Status != "running" {
		return
	}
	s.Status = "idle"
	if s.Manager != nil {
		s.Manager.notifyBusy(s.ChatID, false)
	}
	messages, _ := ev["messages"].([]any)
	text, stopReason, errMsg := extractAssistantText(messages)
	if s.onFinal != nil {
		s.onFinal(s.ChatID, text, stopReason, errMsg)
	}
	if len(s.queue) > 0 {
		next := s.queue[0]
		s.queue = s.queue[1:]
		go func() {
			_ = s.Manager.SendPrompt(s.ctx, s.ChatID, s.Dir, next, nil, nil)
		}()
	}
}

func extractAssistantText(messages []any) (string, string, string) {
	var lastText string
	stopReason := ""
	var errMsg string
	for _, mRaw := range messages {
		m, ok := mRaw.(map[string]any)
		if !ok {
			continue
		}
		role, _ := m["role"].(string)
		if role != "assistant" {
			continue
		}
		sr, _ := m["stopReason"].(string)
		stopReason = sr
		if em, ok := m["errorMessage"].(string); ok {
			errMsg = em
		}
		content, ok := m["content"].([]any)
		if !ok {
			continue
		}
		for _, cRaw := range content {
			c, ok := cRaw.(map[string]any)
			if !ok {
				continue
			}
			if t, ok := c["type"].(string); ok && t == "text" {
				if ts, ok := c["text"].(string); ok {
					lastText += ts
				}
			}
		}
	}
	return lastText, stopReason, errMsg
}
