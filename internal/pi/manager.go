package pi

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const TelegramPrefix = "[telegram]"

// toolSummaryMaxLen bounds the length of a tool-argument summary shown in the
// tool-action surface. It is intentionally small so a single action stays on
// one visual line.
const toolSummaryMaxLen = 60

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
	GetOrCreate(ctx context.Context, chatID int64, dir string) (*Session, error)
	Create(ctx context.Context, chatID int64, dir string) (*Session, error)
	LastDir(chatID int64) string
	Detach(ctx context.Context, chatID int64) error
	Reattach(ctx context.Context, chatID int64, dir string) (*Session, error)
	Init(ctx context.Context) error
	SetRegistered(chatID int64, dir string) error
	ProjectDirs() []string
	LastSession(chatID int64) string
	SessionKey(path, dir string) string
	SessionFromKey(key string) (path, dir string, ok bool)
	ListSessions(projectDir string) ([]SessionEntry, error)
	DeleteCompletedSessions(projectDir string, active map[string]struct{}) error
	SwitchSession(ctx context.Context, chatID int64, sessionPath string) error
	DetailLevels(chatID int64) DetailLevels
	SetDetailLevel(chatID int64, stream string, level DetailLevel)
}

var _ Harness = (*Manager)(nil)

// ChatState is the persisted per-chat binding: the project directory and the
// last session file path captured from the pi session store.
type ChatState struct {
	Dir     string `json:"dir"`
	Session string `json:"session"`
}

// sessionKeyEntry maps a short Telegram callback key to a session file path and
// its project directory.
type sessionKeyEntry struct {
	Key  string
	Path string
	Dir  string
}

type Manager struct {
	mu           sync.Mutex
	sessions     map[int64]*Session
	detached     map[int64]*Session
	maxSessions  int
	cliPath      string
	args         []string
	cwd          string
	// Stream handlers deliver an agent run as a single Telegram rich-message
	// draft: streamStart creates the draft, streamUpdate appends an interim
	// block, streamFinalise finalises it with the answer. They are delivery
	// callbacks the bridge supplies; any of them may be nil.
	streamStart    func(chatID int64, draftID, firstText string)
	streamUpdate   func(chatID int64, draftID, tag, text string)
	streamFinalise func(chatID int64, draftID, text, stopReason string)

	// draftSeq generates the per-run draft id. It is a monotonically increasing
	// non-zero integer so Telegram animates the stream instead of replacing the
	// message on every update.
	draftSeq uint64

	idleTimeout time.Duration

	// stateMu guards the persisted state and the merged working set. It is
	// separate from mu so that RPC calls made while persisting do not hold the
	// session lock.
	stateMu     sync.Mutex
	stateFile   string
	sessionsDir string

	// detailStore holds the global detail levels for the thinking and tool-action
	// streams. It is nil until SetDetailStore is called.
	detailStore *DetailStore

	// toolActionAccum buffers tool actions for chats at the summary level so
	// they can be collapsed into a single status. Guarded by toolActionMu.
	toolActionMu sync.Mutex
	toolActions  map[int64][]ToolAction

	overlay     map[int64]*ChatState
	workingDirs map[string]struct{}
	loaded      bool

	// sessionKeys maps a session file path to a short callback key plus its
	// project directory, and the reverse. Telegram callback_data is limited to
	// 64 bytes, so the raw (often long) session path is never embedded in a
	// callback; a short key is used instead and resolved back on click.
	sessionKeysByPath map[string]sessionKeyEntry
	sessionKeysByKey  map[string]sessionKeyEntry
}

func NewManager(cliPath string, args []string, cwd string, maxSessions int) *Manager {
	if maxSessions <= 0 {
		maxSessions = 8
	}
	return &Manager{
		sessions:    map[int64]*Session{},
		detached:    map[int64]*Session{},
		maxSessions: maxSessions,
		cliPath:     cliPath,
		args:        args,
		cwd:         cwd,
		idleTimeout: DefaultIdleTimeout,
	}
}

// SetStateFile points the manager at the pibot state file and derives the pi
// session store directory from it (the sibling "sessions" directory).
func (m *Manager) SetStateFile(path string) {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	m.stateFile = path
	if path != "" {
		m.sessionsDir = filepath.Join(filepath.Dir(path), "sessions")
		// Detail levels live next to the state file so they survive restarts.
		ds, err := LoadDetailStore(filepath.Join(filepath.Dir(path), "pibot-detail-levels.json"))
		if err != nil {
			log.Printf("pibot: failed to load detail levels: %v", err)
		} else {
			m.SetDetailStore(ds)
		}
	}
}

// setDirOverlay binds a project directory to a chat in the persisted overlay.
func (m *Manager) setDirOverlay(chatID int64, dir string) {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if m.overlay == nil {
		m.overlay = map[int64]*ChatState{}
	}
	st := m.overlay[chatID]
	if st == nil {
		st = &ChatState{}
		m.overlay[chatID] = st
	}
	st.Dir = dir
	m.persistLocked()
}

// captureSession reads the current session file path via get_state and stores
// it in the overlay, persisting the change.
func (m *Manager) captureSession(ctx context.Context, chatID int64) {
	m.mu.Lock()
	s := m.sessions[chatID]
	m.mu.Unlock()
	if s == nil || s.Client == nil {
		return
	}
	sessionPath, _, err := s.Client.SessionInfo(ctx)
	if err != nil || sessionPath == "" {
		return
	}
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if m.overlay == nil {
		m.overlay = map[int64]*ChatState{}
	}
	st := m.overlay[chatID]
	if st == nil {
		st = &ChatState{}
		m.overlay[chatID] = st
	}
	st.Session = sessionPath
	m.persistLocked()
}

// loadOverlay reads the persisted overlay from the state file.
func (m *Manager) loadOverlayLocked() {
	if m.stateFile == "" {
		return
	}
	data, err := os.ReadFile(m.stateFile)
	if err != nil {
		return
	}
	var stored struct {
		Chats map[int64]struct {
			Dir     string `json:"dir"`
			Session string `json:"session"`
		} `json:"chats"`
	}
	if err := json.Unmarshal(data, &stored); err != nil {
		return
	}
	if m.overlay == nil {
		m.overlay = map[int64]*ChatState{}
	}
	for chat, p := range stored.Chats {
		m.overlay[chat] = &ChatState{Dir: p.Dir, Session: p.Session}
	}
}

// persist writes the overlay to the state file. Callers must hold stateMu.
func (m *Manager) persistLocked() {
	if m.stateFile == "" {
		return
	}
	stored := make(map[int64]struct {
		Dir     string `json:"dir"`
		Session string `json:"session"`
	}, len(m.overlay))
	for chat, st := range m.overlay {
		stored[chat] = struct {
			Dir     string `json:"dir"`
			Session string `json:"session"`
		}{Dir: st.Dir, Session: st.Session}
	}
	data, err := json.MarshalIndent(struct {
		Chats map[int64]struct {
			Dir     string `json:"dir"`
			Session string `json:"session"`
		} `json:"chats"`
	}{stored}, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(m.stateFile, data, 0600)
}

// Merge reads the pi session store and merges it with the overlay into the
// merged working set of project directories used by the Telegram flows.
func (m *Manager) Merge(ctx context.Context) error {
	dirs, err := m.PiSessionDirs()
	if err != nil {
		dirs = map[string]struct{}{}
	}
	for _, st := range m.overlay {
		if st.Dir != "" {
			dirs[st.Dir] = struct{}{}
		}
	}
	m.stateMu.Lock()
	m.workingDirs = dirs
	m.stateMu.Unlock()
	return nil
}

// ProjectDirs returns the sorted merged working set of project directories.
func (m *Manager) ProjectDirs() []string {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	out := make([]string, 0, len(m.workingDirs))
	for d := range m.workingDirs {
		out = append(out, d)
	}
	sort.Strings(out)
	return out
}

// SessionKey returns a short, stable callback key for the given session file
// path. Telegram callback_data is limited to 64 bytes, so the raw (often long)
// session path is never embedded in a callback; a short key is used instead and
// resolved back to the path (and its project directory) on click. Keys are
// assigned in first-seen order and reused thereafter.
func (m *Manager) SessionKey(path, dir string) string {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if m.sessionKeysByPath == nil {
		m.sessionKeysByPath = map[string]sessionKeyEntry{}
	}
	if m.sessionKeysByKey == nil {
		m.sessionKeysByKey = map[string]sessionKeyEntry{}
	}
	if e, ok := m.sessionKeysByPath[path]; ok {
		return e.Key
	}
	n := len(m.sessionKeysByKey) + 1
	key := fmt.Sprintf("s%d", n)
	e := sessionKeyEntry{Key: key, Path: path, Dir: dir}
	m.sessionKeysByPath[path] = e
	m.sessionKeysByKey[key] = e
	return key
}

// SessionFromKey resolves a short session key back to its file path and project
// directory. The third return value reports whether the key is known.
func (m *Manager) SessionFromKey(key string) (path, dir string, ok bool) {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if e, ok := m.sessionKeysByKey[key]; ok {
		return e.Path, e.Dir, true
	}
	return "", "", false
}

// SessionEntry is one session in a project's session store. FirstMsg holds the
// text of the session's first user message (used for a human-readable label),
// and LastMsgTime is when the session was last active.
type SessionEntry struct {
	Path        string
	ID          string
	Active      bool
	FirstMsg    string
	LastMsgTime time.Time
}

// sessionFile is one .jsonl session file read from the store, with its recorded
// cwd, last-modified time, the first user message text, and the timestamp of the
// last message entry.
type sessionFile struct {
	path         string
	cwd          string
	mtime        time.Time
	firstUserMsg string
	lastMsgTime  time.Time
}

// readSessionFiles walks the pi session store and returns every .jsonl session
// file together with its recorded cwd and last-modified time. It mirrors the
// traversal PiSessionDirs used to do so both stay in sync.
func (m *Manager) readSessionFiles() ([]sessionFile, error) {
	if m.sessionsDir == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(m.sessionsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []sessionFile
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		group := filepath.Join(m.sessionsDir, e.Name())
		files, err := os.ReadDir(group)
		if err != nil {
			continue
		}
		for _, f := range files {
			if !strings.HasSuffix(f.Name(), ".jsonl") {
				continue
			}
			p := filepath.Join(group, f.Name())
			cwd, firstUserMsg, lastMsgTime, err := parseSessionMeta(p)
			if err != nil || cwd == "" {
				continue
			}
			var mtime time.Time
			if info, err := os.Stat(p); err == nil {
				mtime = info.ModTime()
			}
			if lastMsgTime.IsZero() {
				lastMsgTime = mtime
			}
			out = append(out, sessionFile{path: p, cwd: cwd, mtime: mtime, firstUserMsg: firstUserMsg, lastMsgTime: lastMsgTime})
		}
	}
	return out, nil
}

// PiSessionDirs returns the set of project directories that have at least one
// pi session file, read from the pi session store.
func (m *Manager) PiSessionDirs() (map[string]struct{}, error) {
	files, err := m.readSessionFiles()
	if err != nil {
		return nil, err
	}
	dirs := map[string]struct{}{}
	for _, f := range files {
		dirs[f.cwd] = struct{}{}
	}
	return dirs, nil
}

// ListSessions returns the sessions of the given project directory, read from
// the pi session store, ordered most-recent-first by last-modified time.
func (m *Manager) ListSessions(projectDir string) ([]SessionEntry, error) {
	files, err := m.readSessionFiles()
	if err != nil {
		return nil, err
	}
	var relevant []sessionFile
	for _, f := range files {
		if f.cwd != projectDir {
			continue
		}
		relevant = append(relevant, f)
	}
	sort.SliceStable(relevant, func(i, j int) bool {
		return relevant[i].mtime.After(relevant[j].mtime)
	})
	entries := make([]SessionEntry, 0, len(relevant))
	for _, f := range relevant {
		entries = append(entries, SessionEntry{
			Path:        f.path,
			ID:          strings.TrimSuffix(filepath.Base(f.path), ".jsonl"),
			FirstMsg:    f.firstUserMsg,
			LastMsgTime: f.lastMsgTime,
		})
	}
	active := m.activeSessionPaths()
	for i := range entries {
		if _, ok := active[entries[i].Path]; ok {
			entries[i].Active = true
		}
	}
	return entries, nil
}

// activeSessionPaths returns the set of session file paths that are currently
// attached to a chat (referenced by overlay.Session). A session with an active
// pi instance is protected from deletion.
func (m *Manager) activeSessionPaths() map[string]struct{} {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	active := make(map[string]struct{})
	for _, st := range m.overlay {
		if st.Session != "" {
			active[st.Session] = struct{}{}
		}
	}
	return active
}

// DeleteCompletedSessions deletes the .jsonl session files of the given project
// directory that are not in active (i.e. have no active pi instance). It never
// touches sessions of other projects or sessions listed in active.
func (m *Manager) DeleteCompletedSessions(projectDir string, active map[string]struct{}) error {
	files, err := m.readSessionFiles()
	if err != nil {
		return err
	}
	for _, f := range files {
		if f.cwd != projectDir {
			continue
		}
		if _, ok := active[f.path]; ok {
			continue
		}
		if err := os.Remove(f.path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("delete session %s: %w", f.path, err)
		}
	}
	return nil
}

// HasSession verifies a session exists for the given directory in the pi store.
func (m *Manager) HasSession(dir string) (bool, error) {
	dirs, err := m.PiSessionDirs()
	if err != nil {
		return false, err
	}
	_, ok := dirs[dir]
	return ok, nil
}

// sessionCwd reads the cwd field from the first JSON line of a session file.
func sessionCwd(path string) (string, error) {
	cwd, _, _, err := parseSessionMeta(path)
	return cwd, err
}

// parseSessionMeta reads a pi session jsonl once and returns its recorded cwd,
// the text of the first user message (empty when there is none), and the
// timestamp of the last message entry (zero when it could not be determined).
// It backs the human-readable session labels.
func parseSessionMeta(path string) (cwd, firstUserMsg string, lastMsgTime time.Time, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", "", time.Time{}, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(strings.TrimSpace(string(line))) == 0 {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal(line, &entry); err != nil {
			continue
		}
		if cwd == "" {
			if c, ok := entry["cwd"].(string); ok && c != "" {
				cwd = c
			}
		}
		if entry["type"] == "message" {
			if firstUserMsg == "" {
				if text := firstUserMessageText(entry); text != "" {
					firstUserMsg = text
				}
			}
			if ts, ok := entry["timestamp"].(string); ok {
				if t, perr := time.Parse(time.RFC3339Nano, ts); perr == nil {
					lastMsgTime = t
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		return cwd, firstUserMsg, lastMsgTime, err
	}
	return cwd, firstUserMsg, lastMsgTime, nil
}

// firstUserMessageText returns the joined text of the first user message in a
// session entry, or "" when the entry is not a user message or has no text.
func firstUserMessageText(entry map[string]any) string {
	msg, ok := entry["message"].(map[string]any)
	if !ok {
		return ""
	}
	if msg["role"] != "user" {
		return ""
	}
	content, ok := msg["content"].([]any)
	if !ok {
		return ""
	}
	var parts []string
	for _, c := range content {
		block, ok := c.(map[string]any)
		if !ok {
			continue
		}
		if block["type"] == "text" {
			if t, ok := block["text"].(string); ok && t != "" {
				parts = append(parts, t)
			}
		}
	}
	full := strings.Join(parts, " ")
	return strings.TrimSpace(strings.TrimPrefix(full, TelegramPrefix))
}

func (m *Manager) Init(ctx context.Context) error {
	m.stateMu.Lock()
	if m.loaded {
		m.stateMu.Unlock()
		return nil
	}
	m.loadOverlayLocked()
	m.stateMu.Unlock()
	return m.Merge(ctx)
}

// SetStreamStartHandler registers the callback invoked once per agent run when
// the run begins. The bridge creates the Telegram rich-message draft here using
// the supplied draft id and first text.
func (m *Manager) SetStreamStartHandler(fn func(chatID int64, draftID, firstText string)) {
	m.streamStart = fn
}

// SetStreamUpdateHandler registers the callback invoked for each interim block of
// a run: tool actions arrive as "preformatted" blocks and the agent's reasoning
// as "blockquote" blocks, so the bridge can render each with the right style.
func (m *Manager) SetStreamUpdateHandler(fn func(chatID int64, draftID, tag, text string)) {
	m.streamUpdate = fn
}

// SetStreamFinaliseHandler registers the callback invoked once per agent run with
// the final answer and its stop reason. The bridge finalises the draft here.
func (m *Manager) SetStreamFinaliseHandler(fn func(chatID int64, draftID, text, stopReason string)) {
	m.streamFinalise = fn
}

// SetDetailStore binds the global detail-level store. The manager takes
// ownership of the store.
func (m *Manager) SetDetailStore(ds *DetailStore) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.detailStore = ds
}

// DetailLevels returns the global detail levels, or the off/off default when
// no store is bound. chatID is accepted for interface compatibility and
// ignored: detail levels are global.
func (m *Manager) DetailLevels(chatID int64) DetailLevels {
	m.mu.Lock()
	ds := m.detailStore
	m.mu.Unlock()
	if ds == nil {
		return *DefaultDetailLevels()
	}
	return ds.Levels()
}

// SetDetailLevel sets a single stream's global level ("thinking" or
// "toolAction"). chatID is accepted for interface compatibility and ignored.
// Unknown streams are ignored.
func (m *Manager) SetDetailLevel(chatID int64, stream string, level DetailLevel) {
	m.mu.Lock()
	ds := m.detailStore
	m.mu.Unlock()
	if ds == nil {
		return
	}

	ds.SetLevel(stream, level)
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
	if s, ok := m.sessions[chatID]; ok {
		m.mu.Unlock()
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
	s, err := m.startLocked(ctx, chatID, dir)
	m.mu.Unlock()
	if err != nil {
		return nil, err
	}
	m.captureSession(ctx, chatID)
	return s, nil
}

// Create starts a new session for a chat in the given directory, replacing any
// previously known session for that chat.
func (m *Manager) Create(ctx context.Context, chatID int64, dir string) (*Session, error) {
	m.mu.Lock()
	if s, ok := m.sessions[chatID]; ok {
		m.removeLocked(ctx, s)
	}
	m.setDirOverlay(chatID, dir)
	s, err := m.startLocked(ctx, chatID, dir)
	m.mu.Unlock()
	if err != nil {
		return nil, err
	}
	m.captureSession(ctx, chatID)
	return s, nil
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
// SwitchSession switches the chat's live pi session to the given session file
// and refreshes the overlay session reference so it is counted active.
func (m *Manager) SwitchSession(ctx context.Context, chatID int64, sessionPath string) error {
	m.mu.Lock()
	s, ok := m.sessions[chatID]
	m.mu.Unlock()
	if !ok {
		return fmt.Errorf("no session for chat %d", chatID)
	}
	if s.Client == nil {
		return fmt.Errorf("no client for chat %d", chatID)
	}
	if _, err := s.Client.SwitchSession(ctx, sessionPath); err != nil {
		return err
	}
	m.captureSession(ctx, chatID)
	return nil
}

func (m *Manager) Reattach(ctx context.Context, chatID int64, dir string) (*Session, error) {
	m.mu.Lock()
	if s, ok := m.sessions[chatID]; ok {
		if s.Dir == dir {
			m.mu.Unlock()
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
			m.setDirOverlay(chatID, dir)
			m.mu.Unlock()
			m.captureSession(ctx, chatID)
			return s, nil
		}
	}
	s, err := m.startLocked(ctx, chatID, dir)
	m.mu.Unlock()
	if err != nil {
		return nil, err
	}
	m.captureSession(ctx, chatID)
	return s, nil
}

func (m *Manager) startLocked(ctx context.Context, chatID int64, dir string) (*Session, error) {
	s := &Session{ChatID: chatID, Dir: dir, Status: "idle", Manager: m, ctx: ctx}
	cli, err := Start(ctx, m.cliPath, m.args, dir)
	if err != nil {
		return nil, err
	}
	s.Client = cli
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
	m.setDirOverlay(chatID, dir)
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
	// On any send failure, queue the prompt for retry instead of returning an
	// error. A queued message is drained in order after the next run completes
	// (see finish), so a transient failure recovers on the next turn.
	if err != nil || resp == nil || !resp.Success {
		s.queue = append(s.queue, text)
		s.Status = "idle"
		return nil
	}
	return nil
}

// LastDir returns the project directory currently bound to a chat from the
// persisted overlay (registered project or last working directory).
func (m *Manager) LastDir(chatID int64) string {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if st := m.overlay[chatID]; st != nil {
		return st.Dir
	}
	return ""
}

// LastSession returns the last session file path captured for a chat.
func (m *Manager) LastSession(chatID int64) string {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if st := m.overlay[chatID]; st != nil {
		return st.Session
	}
	return ""
}

// SetRegistered binds a project directory to a chat, persisting it as part of
// the overlay that is merged with the pi session store at startup. An empty dir
// clears the binding (disconnect).
func (m *Manager) SetRegistered(chatID int64, dir string) error {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if m.overlay == nil {
		m.overlay = map[int64]*ChatState{}
	}
	if dir == "" {
		delete(m.overlay, chatID)
	} else {
		st := m.overlay[chatID]
		if st == nil {
			st = &ChatState{}
			m.overlay[chatID] = st
		}
		st.Dir = dir
	}
	m.persistLocked()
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
	ChatID     int64
	Dir        string
	Client     *Client
	Manager    *Manager
	ctx        context.Context
	Status     string
	mu         sync.Mutex
	textBuf    strings.Builder
	queue      []string
	unsub      func()
	detached   bool
	draftID    string
	promptText string
}

func (s *Session) handleEvent(ev map[string]any) {
	t, _ := ev["type"].(string)
	switch t {
	case "agent_start":
		s.mu.Lock()
		s.Status = "running"
		s.mu.Unlock()
		s.startStream()
	case "tool_execution_start":
		s.onToolExecutionStart(ev)
	case "agent_end":
		s.finish(ev)
	case "agent_settled":
		s.mu.Lock()
		if s.Status == "running" {
			s.Status = "idle"
		}
		s.mu.Unlock()
		if s.Manager != nil {
			s.Manager.OnSessionSettled(s)
		}
	}
}

// startStream begins a run's rich-message draft. It allocates a per-run draft id
// and notifies the bridge so it can create the Telegram draft.
func (s *Session) startStream() {
	if s.Manager == nil || s.Manager.streamStart == nil {
		return
	}
	s.mu.Lock()
	s.draftID = s.Manager.nextDraftID()
	s.mu.Unlock()
	s.Manager.streamStart(s.ChatID, s.draftID, s.promptText)
}

// onToolExecutionStart fires for every tool the agent runs. It surfaces the
// action as a stream block, gated by the global tool-action level:
//   - off:      never surfaced.
//   - full:     one preformatted block per action.
//   - summary:  buffered and collapsed into a single status at agent_end.
func (s *Session) onToolExecutionStart(ev map[string]any) {
	toolName, _ := ev["toolName"].(string)
	if toolName == "" {
		return
	}
	level := s.detailLevel(streamToolAction)
	if level == DetailOff {
		return
	}
	if level == DetailSummary {
		s.Manager.accumulateToolAction(s.ChatID, ToolAction{Name: toolName})
		return
	}
	action := ToolAction{Name: toolName}
	if summary := toolActionSummary(ev["args"], toolSummaryMaxLen); summary != "" {
		action.Summary = summary
	}
	s.emitBlock(streamBlockPreformatted, formatToolAction(action))
}

// finish finalises a run. It surfaces the agent's reasoning as a blockquote
// block ahead of the final answer, collapses summary-level tool actions, and
// drains the queued prompts in order.
func (s *Session) finish(ev map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Status != "running" {
		return
	}
	s.Status = "idle"

	messages, _ := ev["messages"].([]any)
	text, stopReason, _ := extractAssistantText(messages)

	// Surface reasoning as a blockquote before finalising so it appears in the
	// rich message ahead of the answer. Summary truncates the lead; full is
	// verbatim.
	if thinking := extractThinking(messages); thinking != "" && s.detailLevel(streamThinking) != DetailOff {
		switch s.detailLevel(streamThinking) {
		case DetailSummary:
			s.emitBlock(streamBlockBlockquote, truncateThinking(thinking))
		default: // DetailFull
			s.emitBlock(streamBlockBlockquote, thinking)
		}
	}

	// Collapse buffered tool actions for summary-level chats and surface them
	// before the final answer so they read as context, not noise.
	if s.detailLevel(streamToolAction) == DetailSummary && s.Manager != nil {
		if collapsed := s.Manager.flushToolActions(s.ChatID); collapsed != "" {
			s.emitBlock(streamBlockPreformatted, collapsed)
		}
	}

	if s.Manager != nil && s.Manager.streamFinalise != nil {
		s.Manager.streamFinalise(s.ChatID, s.draftID, text, stopReason)
	}

	// Drain queued prompts in order, each as its own run.
	if len(s.queue) > 0 {
		next := s.queue[0]
		s.queue = s.queue[1:]
		go func() {
			_ = s.Manager.SendPrompt(s.ctx, s.ChatID, s.Dir, next, nil, nil)
		}()
	}
}

// nextDraftID allocates the next per-run draft id (a non-zero integer).
func (m *Manager) nextDraftID() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.draftSeq++
	return strconv.FormatUint(m.draftSeq, 10)
}

// emitBlock emits one interim block for the current run, skipping when no run
// is in flight or the bridge did not register an update handler.
func (s *Session) emitBlock(tag, text string) {
	if s.Manager == nil || s.Manager.streamUpdate == nil {
		return
	}
	s.mu.Lock()
	draftID := s.draftID
	s.mu.Unlock()
	if draftID == "" {
		return
	}
	s.Manager.streamUpdate(s.ChatID, draftID, tag, text)
}

// formatToolAction renders a tool action as the preformatted-block text shown
// during a run.
func formatToolAction(a ToolAction) string {
	if a.Summary != "" {
		return a.Name + ": " + a.Summary
	}
	return a.Name
}

// detailLevel returns the global detail level for a stream, defaulting to off.
func (s *Session) detailLevel(stream string) DetailLevel {
	if s.Manager == nil || s.Manager.detailStore == nil {
		return DetailOff
	}
	levels := s.Manager.detailStore.Levels()
	if stream == streamThinking {
		return levels.Thinking
	}
	return levels.ToolAction
}

// accumulateToolAction appends a tool action to the chat's summary buffer.
func (m *Manager) accumulateToolAction(chatID int64, action ToolAction) {
	m.toolActionMu.Lock()
	defer m.toolActionMu.Unlock()
	if m.toolActions == nil {
		m.toolActions = map[int64][]ToolAction{}
	}
	m.toolActions[chatID] = append(m.toolActions[chatID], action)
}

// flushToolActions collapses the run's buffered tool actions into a single
// summary line ("ran 1 action" / "ran N actions") and clears the buffer. It
// returns an empty string when nothing was buffered.
func (m *Manager) flushToolActions(chatID int64) string {
	m.toolActionMu.Lock()
	actions := m.toolActions[chatID]
	delete(m.toolActions, chatID)
	m.toolActionMu.Unlock()
	if len(actions) == 0 {
		return ""
	}
	switch len(actions) {
	case 1:
		return "ran 1 action"
	default:
		return fmt.Sprintf("ran %d actions", len(actions))
	}
}

// truncateThinking reduces a thinking block to a short lead paragraph for the
// summary level. It keeps everything up to the first blank line, otherwise the
// first paragraph, otherwise the first maxLen runes.
func truncateThinking(thinking string) string {
	thinking = strings.TrimSpace(thinking)
	if thinking == "" {
		return ""
	}
	if idx := strings.Index(thinking, "\n\n"); idx >= 0 {
		return strings.TrimSpace(thinking[:idx])
	}
	if idx := strings.Index(thinking, "\n"); idx >= 0 {
		return strings.TrimSpace(thinking[:idx])
	}
	return truncateRunes(thinking, 400)
}

// truncateRunes truncates s to at most maxLen runes, appending an ellipsis when
// it is shortened.
func truncateRunes(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return string(r[:maxLen])
	}
	return string(r[:maxLen-3]) + "..."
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

// extractThinking concatenates every thinking block of the run's assistant
// messages into a single string, preserving order. It returns "" when the run
// produced no thinking.
func extractThinking(messages []any) string {
	var b strings.Builder
	for _, mRaw := range messages {
		m, ok := mRaw.(map[string]any)
		if !ok {
			continue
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
			if c["type"] != "thinking" {
				continue
			}
			if txt, ok := c["thinking"].(string); ok && txt != "" {
				if b.Len() > 0 {
					b.WriteString("\n\n")
				}
				b.WriteString(txt)
			}
		}
	}
	return strings.TrimSpace(b.String())
}

// toolActionSummary extracts a short human-readable hint from tool arguments by
// checking a prioritized list of common argument keys and returning the first
// non-empty value, truncated to maxLen runes. It returns "" when nothing fits.
func toolActionSummary(args any, maxLen int) string {
	m, ok := args.(map[string]any)
	if !ok {
		return ""
	}
	keys := []string{"path", "file", "filePath", "command", "cmd", "query", "pattern", "name", "url", "id"}
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		if s := conciseArgValue(v, maxLen); s != "" {
			return s
		}
	}
	return ""
}
