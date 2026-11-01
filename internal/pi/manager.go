package pi

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/brom/pibot/internal/contract"
)

const TelegramPrefix = "[telegram]"

// toolSummaryMaxLen bounds the length of a tool-argument summary shown in the
// tool-action surface. It is intentionally small so a single action stays on
// one visual line.
const toolSummaryMaxLen = 60

// DefaultIdleTimeout is the default window a detached session is kept alive
// after the agent settles before it is cleaned up.
const DefaultIdleTimeout = 10 * time.Minute

// Stream block text for the final-answer heading a run surfaces before the
// answer is finalised.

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
	MergedProjectDirs() []string
	LastSession(chatID int64) string
	SessionName(chatID int64) string
	SessionKey(path, dir string) string
	SessionFromKey(key string) (path, dir string, ok bool)
	ListSessions(projectDir string) ([]SessionEntry, error)
	SessionEntryByPath(path string) (*SessionEntry, error)
	DeleteCompletedSessions(projectDir string, active map[string]struct{}) error
	SwitchSession(ctx context.Context, chatID int64, sessionPath string) error
	DetailLevels(chatID int64) DetailLevels
	SetDetailLevel(chatID int64, stream string, level DetailLevel)
	StatusLineEnabled(chatID int64) bool
	SetStatusLineEnabled(chatID int64, enabled bool) error
	StatusLineOption(chatID int64, option string) bool
	SetStatusLineOption(chatID int64, option string, enabled bool) error
	StatusLineVisibility(chatID int64, element string) bool
	SetStatusLineVisibility(chatID int64, element string, visible bool) error
	StatusLinePosition(chatID int64, element string) string
	SetStatusLinePosition(chatID int64, element string, position string) error
	SessionTokenStats(chatID int64) (input int, output int, total int)
	SessionContextUsage(chatID int64) (tokens int, window int, percent float64)
	SessionModel(chatID int64) (provider string, model string)
	LastQAEntries(sessionPath string, limit int) ([]string, error)
	AgentCommands(ctx context.Context, chatID int64) ([]AgentCommand, error)
	SetAgentCommands(ctx context.Context, chatID int64, commands []AgentCommand) error
	// RefreshAgentCommands drops the cached command set of the currently
	// selected agent kind so the next AgentCommands call re-resolves it through
	// the harness instead of reusing a stale entry.
	RefreshAgentCommands(ctx context.Context, chatID int64) error
	// SessionCount returns the number of currently active sessions.
	SessionCount() int
}

var _ Harness = (*Manager)(nil)

// AgentKindPi is the pi agent kind identifier used by the bridge.
const AgentKindPi = "pi"

// AgentCommand is a single command (tool or skill) exposed by an agent kind
// through the harness, with a short description for UI presentation. The name
// follows the harness invocation form (for example a skill command such as
// "skill:<name>" or a plain extension command name).
type AgentCommand struct {
	Name        string
	Description string
	Source      string
}

// ChatState is the persisted per-chat binding: the project directory, the
// last session file path captured from the pi session store, the statusline
// enabled flag, and the statusline element visibility and position toggles.
type ChatState struct {
	Dir                       string `json:"dir"`
	Session                   string `json:"session"`
	StatusLineEnabled         bool   `json:"statusLineEnabled"`
	StatusLineShowState       bool   `json:"statusLineShowState"`
	StatusLineShowProject     bool   `json:"statusLineShowProject"`
	StatusLineShowContext     bool   `json:"statusLineShowContext"`
	StatusLineShowTokens      bool   `json:"statusLineShowTokens"`
	StatusLineShowSession     bool   `json:"statusLineShowSession"`
	StatusLinePositionState   string `json:"statusLinePositionState"`
	StatusLinePositionProject string `json:"statusLinePositionProject"`
	StatusLinePositionContext string `json:"statusLinePositionContext"`
	StatusLinePositionTokens  string `json:"statusLinePositionTokens"`
	StatusLinePositionSession string `json:"statusLinePositionSession"`
}

// sessionKeyEntry maps a short Telegram callback key to a session file path and
// its project directory.
type sessionKeyEntry struct {
	Key  string
	Path string
	Dir  string
}

type Manager struct {
	mu          sync.Mutex
	sessions    map[int64]*Session
	detached    map[int64]*Session
	maxSessions int
	cliPath     string
	args        []string
	cwd         string
	// startClient spawns a pi rpc client for a session directory; it is a field
	// so tests can fake process starts.
	startClient func(ctx context.Context, dir string) (*Client, error)
	// startClientFreshFn overrides the fresh client startup for tests; nil
	// means the real startClientFresh runs.
	startClientFreshFn func(ctx context.Context, dir string) (*Client, error)
	// switchSession fakes the pi session switch RPC for tests; nil means the
	// real client-backed switch runs.
	switchSession func(ctx context.Context, chatID int64, sessionPath string) error
	// restartFunc is the injected runner a service restart request is handed to, and
	// restartMu guards it. The manager performs no restart of its own and knows nothing
	// about how a service is started: without a runner it reports that it cannot restart.
	restartFunc RestartFunc
	restartMu   sync.Mutex
	// agentBus and outputBus are the two pub/sub hubs of the manager. The agent
	// bus carries raw agent lifecycle events published by the agent layer (routed
	// by runID); the manager consumes it in its event loop and republishes universal
	// run output on the output bus for the ui layer (and any future transport). The
	// manager owns both and depends on neither.
	agentBus  AgentHub
	outputBus OutputHub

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

	// agentCommandsMu guards agentCommands; it is separate from mu so that
	// harness-facing agent knowledge reads do not contend with session locks.
	agentCommandsMu sync.Mutex
	// agentCommands caches the commands available to each agent kind, keyed by
	// agent kind. The manager owns the agent command knowledge and is the entry
	// point of the UI-initiated agent command flow.
	agentCommands map[string][]AgentCommand
	// selectedAgentKind is the agent kind currently selected for the bridge.
	selectedAgentKind string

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
		startClient: func(ctx context.Context, dir string) (*Client, error) {
			return Start(ctx, cliPath, args, dir)
		},
		agentBus:      newHub[AgentEvent](),
		outputBus:     newHub[contract.Event](),
		agentCommands: map[string][]AgentCommand{},
	}
}

// AgentBus returns the agent bus: the hub the agent layer publishes raw agent
// lifecycle events to, and the manager consumes in its event loop.
func (m *Manager) AgentBus() AgentHub {
	return m.agentBus
}

// OutputBus returns the output bus: the hub the manager publishes universal
// run output to, and the ui layer subscribes to.
func (m *Manager) OutputBus() OutputHub {
	return m.outputBus
}

// AgentCommands returns the commands available to the currently selected
// agent kind, resolving them through the harness via the get_commands RPC and
// caching the result per agent kind. The cached set is reused until refreshed
// through SetAgentCommands or RefreshAgentCommands.
func (m *Manager) AgentCommands(ctx context.Context, chatID int64) ([]AgentCommand, error) {
	m.agentCommandsMu.Lock()
	defer m.agentCommandsMu.Unlock()
	if m.agentCommands == nil {
		m.agentCommands = map[string][]AgentCommand{}
	}
	kind := m.selectedAgentKind
	if kind == "" {
		kind = AgentKindPi
	}
	if commands, ok := m.agentCommands[kind]; ok {
		return commands, nil
	}
	// Return no commands when there is no session; do NOT spawn a client just to
	// list commands. A missing session must not trigger a spawn, and it must not
	// be recorded as this agent kind's command set either: "there was no agent to
	// ask" is not "this agent has no commands". Caching the empty answer here is
	// what froze the Telegram menu without the agent's commands for the rest of the
	// process's life, because the first menu application after a restart happens
	// before any agent process exists for the chat.
	m.mu.Lock()
	hasSession := false
	if s, ok := m.sessions[chatID]; ok {
		hasSession = s.Client != nil
	}
	m.mu.Unlock()
	if !hasSession {
		return []AgentCommand{}, nil
	}
	dir := m.LastDir(chatID)
	s, err := m.GetSession(ctx, chatID, dir)
	if err != nil {
		log.Printf("[agentcmd] AgentCommands chat=%d GetSession err=%v dir=%q", chatID, err, dir)
		return nil, err
	}
	if s == nil || s.Client == nil {
		log.Printf("[agentcmd] AgentCommands chat=%d s==nil or s.Client==nil dir=%q", chatID, dir)
		return []AgentCommand{}, nil
	}
	resp, err := s.Client.GetCommands(ctx)
	if err != nil {
		log.Printf("[agentcmd] AgentCommands chat=%d GetCommands err=%v", chatID, err)
		return nil, err
	}
	if !resp.Success {
		return nil, fmt.Errorf("pi get_commands failed: %s", resp.Error)
	}
	commands := parseAgentCommands(resp.Data)
	if len(commands) == 0 {
		// The agent answered with nothing parseable. Leave the kind unresolved so a
		// later opportunity asks the agent again instead of keeping an empty set as
		// the answer for this agent kind.
		log.Printf("[agentcmd] AgentCommands chat=%d GetCommands returned no commands; not cached", chatID)
		return []AgentCommand{}, nil
	}
	m.agentCommands[kind] = commands
	return commands, nil
}

// SetAgentCommands stores the commands for the currently selected agent kind.
// The manager owns the agent command knowledge and acts as the entry point of
// the UI-initiated agent command flow: the ui layer asks the manager instead of
// the harness directly.
func (m *Manager) SetAgentCommands(ctx context.Context, chatID int64, commands []AgentCommand) error {
	m.agentCommandsMu.Lock()
	defer m.agentCommandsMu.Unlock()
	if m.agentCommands == nil {
		m.agentCommands = map[string][]AgentCommand{}
	}
	kind := m.selectedAgentKind
	if kind == "" {
		kind = AgentKindPi
	}
	m.agentCommands[kind] = commands
	return nil
}

// RefreshAgentCommands drops the cached command set of the currently selected
// agent kind so the next AgentCommands call re-resolves it through the harness
// instead of reusing a stale entry. It backs the UI-initiated refresh of the
// agent command knowledge.
func (m *Manager) RefreshAgentCommands(ctx context.Context, chatID int64) error {
	m.agentCommandsMu.Lock()
	defer m.agentCommandsMu.Unlock()
	if m.agentCommands == nil {
		m.agentCommands = map[string][]AgentCommand{}
	}
	kind := m.selectedAgentKind
	if kind == "" {
		kind = AgentKindPi
	}
	delete(m.agentCommands, kind)
	return nil
}

// parseAgentCommands converts a pi get_commands response payload into a
// normalized agent command list.
func parseAgentCommands(data map[string]any) []AgentCommand {
	raw, ok := data["commands"].([]any)
	if !ok || len(raw) == 0 {
		return []AgentCommand{}
	}
	commands := []AgentCommand{}
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		if name == "" {
			continue
		}
		description, _ := m["description"].(string)
		source, _ := m["source"].(string)
		if source == "" {
			source = "agent"
		}
		commands = append(commands, AgentCommand{Name: name, Description: description, Source: source})
	}
	return commands
}

// SetStateFile points the manager at the pibot state file and derives the pi
// session store directory from it (the sibling "sessions" directory). An empty
// path falls back to the default pibot state file location so persisted
// state (sessions and detail levels) stays bound even when the caller did not
// configure a state file.
func (m *Manager) SetStateFile(path string) {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if path == "" {
		if home, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(home, ".pi", "agent", "pibot-state.json")
		}
	}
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
			Dir                       string `json:"dir"`
			Session                   string `json:"session"`
			StatusLineEnabled         bool   `json:"statusLineEnabled"`
			StatusLineShowState       bool   `json:"statusLineShowState"`
			StatusLineShowProject     bool   `json:"statusLineShowProject"`
			StatusLineShowContext     bool   `json:"statusLineShowContext"`
			StatusLineShowTokens      bool   `json:"statusLineShowTokens"`
			StatusLineShowSession     bool   `json:"statusLineShowSession"`
			StatusLinePositionState   string `json:"statusLinePositionState"`
			StatusLinePositionProject string `json:"statusLinePositionProject"`
			StatusLinePositionContext string `json:"statusLinePositionContext"`
			StatusLinePositionTokens  string `json:"statusLinePositionTokens"`
			StatusLinePositionSession string `json:"statusLinePositionSession"`
		} `json:"chats"`
	}
	if err := json.Unmarshal(data, &stored); err != nil {
		return
	}
	if m.overlay == nil {
		m.overlay = map[int64]*ChatState{}
	}
	for chat, p := range stored.Chats {
		m.overlay[chat] = &ChatState{
			Dir: p.Dir, Session: p.Session, StatusLineEnabled: p.StatusLineEnabled,
			StatusLineShowState:       p.StatusLineShowState,
			StatusLineShowProject:     p.StatusLineShowProject,
			StatusLineShowContext:     p.StatusLineShowContext,
			StatusLineShowTokens:      p.StatusLineShowTokens,
			StatusLineShowSession:     p.StatusLineShowSession,
			StatusLinePositionState:   p.StatusLinePositionState,
			StatusLinePositionProject: p.StatusLinePositionProject,
			StatusLinePositionContext: p.StatusLinePositionContext,
			StatusLinePositionTokens:  p.StatusLinePositionTokens,
			StatusLinePositionSession: p.StatusLinePositionSession,
		}
	}
}

// persist writes the overlay to the state file. Callers must hold stateMu.
func (m *Manager) persistLocked() {
	if m.stateFile == "" {
		return
	}
	stored := make(map[int64]struct {
		Dir                       string `json:"dir"`
		Session                   string `json:"session"`
		StatusLineEnabled         bool   `json:"statusLineEnabled"`
		StatusLineShowState       bool   `json:"statusLineShowState"`
		StatusLineShowProject     bool   `json:"statusLineShowProject"`
		StatusLineShowContext     bool   `json:"statusLineShowContext"`
		StatusLineShowTokens      bool   `json:"statusLineShowTokens"`
		StatusLineShowSession     bool   `json:"statusLineShowSession"`
		StatusLinePositionState   string `json:"statusLinePositionState"`
		StatusLinePositionProject string `json:"statusLinePositionProject"`
		StatusLinePositionContext string `json:"statusLinePositionContext"`
		StatusLinePositionTokens  string `json:"statusLinePositionTokens"`
		StatusLinePositionSession string `json:"statusLinePositionSession"`
	}, len(m.overlay))
	for chat, st := range m.overlay {
		stored[chat] = struct {
			Dir                       string `json:"dir"`
			Session                   string `json:"session"`
			StatusLineEnabled         bool   `json:"statusLineEnabled"`
			StatusLineShowState       bool   `json:"statusLineShowState"`
			StatusLineShowProject     bool   `json:"statusLineShowProject"`
			StatusLineShowContext     bool   `json:"statusLineShowContext"`
			StatusLineShowTokens      bool   `json:"statusLineShowTokens"`
			StatusLineShowSession     bool   `json:"statusLineShowSession"`
			StatusLinePositionState   string `json:"statusLinePositionState"`
			StatusLinePositionProject string `json:"statusLinePositionProject"`
			StatusLinePositionContext string `json:"statusLinePositionContext"`
			StatusLinePositionTokens  string `json:"statusLinePositionTokens"`
			StatusLinePositionSession string `json:"statusLinePositionSession"`
		}{Dir: st.Dir, Session: st.Session, StatusLineEnabled: st.StatusLineEnabled, StatusLineShowState: st.StatusLineShowState, StatusLineShowProject: st.StatusLineShowProject, StatusLineShowContext: st.StatusLineShowContext, StatusLineShowTokens: st.StatusLineShowTokens, StatusLineShowSession: st.StatusLineShowSession, StatusLinePositionState: st.StatusLinePositionState, StatusLinePositionProject: st.StatusLinePositionProject, StatusLinePositionContext: st.StatusLinePositionContext, StatusLinePositionTokens: st.StatusLinePositionTokens, StatusLinePositionSession: st.StatusLinePositionSession}
	}
	data, err := json.MarshalIndent(struct {
		Chats map[int64]struct {
			Dir                       string `json:"dir"`
			Session                   string `json:"session"`
			StatusLineEnabled         bool   `json:"statusLineEnabled"`
			StatusLineShowState       bool   `json:"statusLineShowState"`
			StatusLineShowProject     bool   `json:"statusLineShowProject"`
			StatusLineShowContext     bool   `json:"statusLineShowContext"`
			StatusLineShowTokens      bool   `json:"statusLineShowTokens"`
			StatusLineShowSession     bool   `json:"statusLineShowSession"`
			StatusLinePositionState   string `json:"statusLinePositionState"`
			StatusLinePositionProject string `json:"statusLinePositionProject"`
			StatusLinePositionContext string `json:"statusLinePositionContext"`
			StatusLinePositionTokens  string `json:"statusLinePositionTokens"`
			StatusLinePositionSession string `json:"statusLinePositionSession"`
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

// MergedProjectDirs returns the deduplicated, lexicographically sorted union of:
//   - projects that have at least one session (sessions-derived), and
//   - projects tracked in the manager's overlay meta list without sessions.
//
// It ensures the merge is up to date before returning.
func (m *Manager) MergedProjectDirs() []string {
	if err := m.Merge(context.Background()); err != nil {
		log.Printf("pibot: manager merge failed: %v", err)
	}
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	out := make([]string, 0, len(m.workingDirs))
	for d := range m.workingDirs {
		out = append(out, d)
	}
	sort.Strings(out)
	return out
}

// ProjectDirs returns the sorted merged working set of project directories.
func (m *Manager) ProjectDirs() []string {
	return m.MergedProjectDirs()
}

// SessionCount returns the number of currently active sessions.
func (m *Manager) SessionCount() int {
	m.mu.Lock()
	count := len(m.sessions)
	m.mu.Unlock()
	return count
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

func (m *Manager) SessionEntryByPath(path string) (*SessionEntry, error) {
	files, err := m.readSessionFiles()
	if err != nil {
		return nil, err
	}
	var entry SessionEntry
	for _, f := range files {
		if f.path != path {
			continue
		}
		entry = SessionEntry{
			Path:        f.path,
			ID:          strings.TrimSuffix(filepath.Base(f.path), ".jsonl"),
			FirstMsg:    f.firstUserMsg,
			LastMsgTime: f.lastMsgTime,
		}
		break
	}
	if entry.Path == "" {
		return nil, nil
	}
	active := m.activeSessionPaths()
	if _, ok := active[path]; ok {
		entry.Active = true
	}
	return &entry, nil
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
// directory when it does not exist yet. When a session was persisted for the
// chat (overlay state) it is attached instead of starting a fresh one, so a
// prompt right after a restart continues the previous conversation. A detached
// process that is still alive for the chat is reused before spawning, so a
// prompt right after a detach resumes the same process.
func (m *Manager) GetSession(ctx context.Context, chatID int64, dir string) (*Session, error) {
	m.mu.Lock()
	if s, ok := m.sessions[chatID]; ok {
		m.mu.Unlock()
		return s, nil
	}
	m.mu.Unlock()

	m.stateMu.Lock()
	st := m.overlay[chatID]
	m.stateMu.Unlock()
	m.mu.Lock()
	if s, ok := m.takeDetachedLocked(ctx, chatID, dir); ok && s != nil {
		m.mu.Unlock()
		m.captureSession(ctx, chatID)
		return s, nil
	}
	m.mu.Unlock()
	if st != nil && st.Session != "" {
		return m.attachPersisted(ctx, chatID, dir, st)
	}

	m.mu.Lock()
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

// attachPersisted returns the session persisted for a chat by starting a pi
// client for the project dir and switching it onto the persisted session file.
// It backs the seamless continuation of a conversation after a daemon restart,
// when the in-memory session map is empty but the overlay still remembers the
// last session of the chat.
func (m *Manager) attachPersisted(ctx context.Context, chatID int64, dir string, st *ChatState) (*Session, error) {
	m.mu.Lock()
	s, err := m.startLocked(ctx, chatID, dir)
	m.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if err := m.SwitchSession(ctx, chatID, st.Session); err != nil {
		m.removeLocked(ctx, s)
		return nil, err
	}
	return s, nil
}

// LastQAEntries reads the pi session file at path and returns the last
// question/answer pairs formatted as "Q: ...\nA: ...", in chronological order,
// up to limit entries. The question is the user message that preceded the
// assistant answer; pairs without a preceding question are skipped.
func (m *Manager) LastQAEntries(path string, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 2
	}
	var pairs []string
	var lastQ string
	f, err := os.Open(path)
	if err != nil {
		return nil, err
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
		if entry["type"] != "message" {
			continue
		}
		msg, ok := entry["message"].(map[string]any)
		if !ok {
			continue
		}
		role, _ := msg["role"].(string)
		content, ok := msg["content"].([]any)
		if !ok {
			continue
		}
		var parts []string
		for _, c := range content {
			block, ok := c.(map[string]any)
			if !ok {
				continue
			}
			if b, ok := block["type"].(string); ok && b == "text" {
				if t, ok := block["text"].(string); ok && t != "" {
					parts = append(parts, t)
				}
			}
		}
		text := strings.TrimSpace(strings.Join(parts, "\n"))
		switch role {
		case "user":
			if text != "" {
				lastQ = text
			}
		case "assistant":
			if text == "" || lastQ == "" {
				continue
			}
			pairs = append(pairs, fmt.Sprintf("Q: %s\nA: %s", lastQ, text))
			lastQ = ""
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(pairs) > limit {
		pairs = pairs[len(pairs)-limit:]
	}
	return pairs, nil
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
// withFreshClient runs an rpc call against the chat's live session client and,
// when the call times out (a wedged pi instance), replaces the client with a
// fresh pi instance started for the session dir and retries once.
func (m *Manager) withFreshClient(ctx context.Context, chatID int64, run func(*Client) error) error {
	m.mu.Lock()
	s, ok := m.sessions[chatID]
	m.mu.Unlock()
	if !ok || s == nil {
		return fmt.Errorf("no session for chat %d", chatID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	err := run(s.Client)
	if err == nil || s.Client == nil || !errors.Is(err, errRPCTimeout) {
		return err
	}
	_ = s.Client.Stop(ctx)
	s.Client = nil
	cli, startErr := m.startClientFresh(ctx, s.Dir)
	if startErr != nil {
		return startErr
	}
	s.Client = cli
	return run(s.Client)
}

// SwitchSession switches the chat's live pi session to the given session file
// and refreshes the overlay session reference so it is counted active. If the
// live instance wedged (rpc timeout), it is killed and the switch is retried
// on a fresh instance.
func (m *Manager) SwitchSession(ctx context.Context, chatID int64, sessionPath string) error {
	if m.switchSession != nil {
		return m.switchSession(ctx, chatID, sessionPath)
	}
	err := m.withFreshClient(ctx, chatID, func(cli *Client) error {
		_, err := cli.SwitchSession(ctx, sessionPath)
		return err
	})
	if err != nil {
		return err
	}
	m.captureSession(ctx, chatID)
	return nil
}

// sessionMatches reports whether the detached session s belongs to the chat
// and project dir we are resuming: the chat must be the same and the process
// must run in the same project directory. Anything else is not a resume
// candidate and is dropped so a fresh process gets spawned instead.
func (s *Session) sessionMatches(chatID int64, dir string) bool {
	return s != nil && s.ChatID == chatID && s.Dir == dir
}

// takeDetachedLocked promotes a detached session for chatID in dir to the
// active map when it is a valid resume candidate, removing it from the
// detached pool. It reports whether a reusable process was found; a detached
// process that does not match the chat+dir is dropped (stopping it) and false is
// returned so the caller falls back to spawning a fresh process. Callers must
// hold m.mu.
func (m *Manager) takeDetachedLocked(ctx context.Context, chatID int64, dir string) (*Session, bool) {
	s, ok := m.detached[chatID]
	if !ok {
		return nil, false
	}
	if !s.sessionMatches(chatID, dir) {
		m.removeLocked(ctx, s)
		return nil, false
	}
	delete(m.detached, chatID)
	s.mu.Lock()
	s.detached = false
	s.mu.Unlock()
	m.sessions[chatID] = s
	m.setDirOverlay(chatID, dir)
	return s, true
}

// onProcessExit retires a session whose pi process died. A detached session is
// dropped from the detached pool so later prompts spawn a fresh process
// instead of reusing the dead one; an in-flight draft is finalised so delivery
// does not hang. The death stays transparent — no error is surfaced to the user.
func (m *Manager) onProcessExit(s *Session) {
	log.Printf("pibot: onProcessExit chat=%d detached=%v status=%q draft=%q", s.ChatID, s.detached, s.Status, s.draftID)
	s.mu.Lock()
	detached := s.detached
	draftID := s.draftID
	status := s.Status
	s.mu.Unlock()
	if detached {
		m.mu.Lock()
		if m.detached[s.ChatID] == s {
			delete(m.detached, s.ChatID)
		}
		m.mu.Unlock()
		if draftID == "" {
			return
		}
		// A dead process surfaces as a run error: the ui answers the user with a
		// plain message instead of a half-finished stream.
		m.EmitRunError(s.ChatID, draftID, "Agent process exited unexpectedly", contract.TraceIDFrom(s.ctx))
		return
	}
	if status != "running" || draftID == "" {
		// No run in flight for this session: nothing to finalise.
		return
	}
	// The pi process exited while the session was still marked running, so the run
	// never went through agent_end finalisation. Treat the exit as the run's end:
	// clear the stuck running state and publish the terminal run event so the
	// ui delivers the final answer and the session returns to idle.
	s.mu.Lock()
	s.Status = "idle"
	s.mu.Unlock()
	m.EmitRunEnd(s.ChatID, draftID, "", "", contract.TraceIDFrom(s.ctx))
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
	s, ok := m.takeDetachedLocked(ctx, chatID, dir)
	if ok && s != nil {
		m.mu.Unlock()
		m.captureSession(ctx, chatID)
		return s, nil
	}
	s, err := m.startLocked(ctx, chatID, dir)
	m.mu.Unlock()
	if err != nil {
		return nil, err
	}
	m.captureSession(ctx, chatID)
	return s, nil
}

// startClientFresh spawns a pi rpc client and waits for it to answer a state
// request. If the freshly spawned instance does not answer (for example a wedged
// process that leaves the rpc call hanging until the client timeout), the stuck
// client is stopped and a fresh instance is started once before giving up, so
// a hung pi process does not wedge session open forever.
func (m *Manager) startClientFresh(ctx context.Context, dir string) (*Client, error) {
	if m.startClientFreshFn != nil {
		return m.startClientFreshFn(ctx, dir)
	}
	cli, err := m.startClient(ctx, dir)
	if err != nil {
		return nil, err
	}
	if _, err := cli.GetState(ctx); err != nil {
		_ = cli.Stop(ctx)
		cli, err = m.startClient(ctx, dir)
		if err != nil {
			return nil, err
		}
		if _, err := cli.GetState(ctx); err != nil {
			_ = cli.Stop(ctx)
			return nil, err
		}
	}
	return cli, nil
}

func (m *Manager) startLocked(ctx context.Context, chatID int64, dir string) (*Session, error) {
	log.Printf("pibot: startLocked chat=%d dir=%q", chatID, dir)
	s := &Session{ChatID: chatID, Dir: dir, Status: "idle", Manager: m, ctx: ctx}
	cli, err := m.startClientFresh(ctx, dir)
	if err != nil {
		return nil, err
	}
	s.Client = cli
	if s.Client != nil {
		s.agentCh = make(chan AgentEvent, 32)
		// The session channel must be a subscriber of the agent bus, otherwise the
		// bus fans the agent events out to nobody and the dispatcher below never
		// receives them: the run would never reach agent_end -> finish -> emit
		// run_end, and the answer the engine produced would never be delivered.
		m.agentBus.Subscribe(s.agentCh)
		s.unsub = func() { m.agentBus.Unsubscribe(s.agentCh) }
		go func() {
			for ev := range s.agentCh {
				t, _ := ev.Raw["type"].(string)
				log.Printf("pibot: agent bus event chat=%d kind=%v type=%q", s.ChatID, ev.Kind, t)
				s.handleEvent(ev.Raw)
			}
		}()
		s.clientUnsub = s.Client.Subscribe(func(ev map[string]any) {
			m.agentBus.Publish(AgentEvent{Kind: agentBusEventKind(ev), Session: s, Raw: ev})
		})
		s.Client.SetOnExit(func() { m.onProcessExit(s) })
	}
	m.sessions[chatID] = s
	return s, nil
}

func (m *Manager) removeLocked(ctx context.Context, s *Session) {
	if s.unsub != nil {
		s.unsub()
	}
	if s.clientUnsub != nil {
		s.clientUnsub()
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

// sendPrompt sends a prompt command through the session's live client and,
// when the call times out (a wedged pi instance), replaces the client with a
// fresh pi instance started for the session dir and retries once. The caller
// must hold the session lock.
func (m *Manager) sendPrompt(ctx context.Context, s *Session, command map[string]any) (*RpcResponse, error) {
	if s.Client == nil {
		return nil, errors.New("pi client is not running")
	}
	resp, err := s.Client.Send(ctx, command)
	if err == nil {
		return resp, nil
	}
	if !errors.Is(err, errRPCTimeout) {
		return resp, err
	}
	_ = s.Client.Stop(ctx)
	s.Client = nil
	cli, startErr := m.startClientFresh(ctx, s.Dir)
	if startErr != nil {
		return nil, startErr
	}
	s.Client = cli
	return cli.Send(ctx, command)
}

func (m *Manager) SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []ImageContent, attachments []string) error {
	s, err := m.GetSession(ctx, chatID, dir)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Status == "running" {
		// Park the prompt for retry after the run completes, keeping the delivery
		// correlation id it was parked with so the eventual handoff stays
		// traceable to the Telegram update that produced it.
		s.queue = append(s.queue, queuedPrompt{Text: text, TraceID: contract.TraceIDFrom(ctx)})
		Trace(ctx, chatID, "park", text)
		return nil
	}
	s.Status = "running"
	s.textBuf.Reset()
	// The pi agent's prompt-template and slash-command detection requires the
	// message to start with "/". The [telegram] prefix breaks that detection,
	// so keep it off the agent-facing message for commands and only use it for
	// non-command text.
	message := ""
	if strings.HasPrefix(text, "/") {
		message = text
	} else {
		message = TelegramPrefix + " " + text
	}
	if len(attachments) > 0 {
		message += "\n\nTelegram attachments were saved locally:\n- " + strings.Join(attachments, "\n- ")
	}
	resp, err := m.sendPrompt(ctx, s, map[string]any{
		"type":    "prompt",
		"message": message,
		"images":  toImagesJSON(images),
	})
	// On any send failure, queue the prompt for retry instead of returning an
	// error. A queued message is drained in order after the next run completes
	// (see finish), so a transient failure recovers on the next turn.
	if err != nil || resp == nil || !resp.Success {
		s.queue = append(s.queue, queuedPrompt{Text: text, TraceID: contract.TraceIDFrom(ctx)})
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

// SessionName returns the session name for a chat: the text of the session's
// first user message, shortened to 40 symbols and marked with an ellipsis when
// it had to be shortened. It returns an empty string when there is no session or
// no first message.
func (m *Manager) SessionName(chatID int64) string {
	m.stateMu.Lock()
	st := m.overlay[chatID]
	sessionPath := ""
	if st != nil {
		sessionPath = st.Session
	}
	m.stateMu.Unlock()
	if sessionPath == "" {
		return ""
	}
	entry, err := m.SessionEntryByPath(sessionPath)
	if err != nil || entry == nil {
		return ""
	}
	return truncate40(entry.FirstMsg)
}

// truncate40 returns the first 40 symbols of s, preserving UTF-8 boundaries.
// When s is longer than 40 symbols the result is marked with an ellipsis so a
// shortened label reads as shortened, and whitespace at the cut point is dropped
// so the marker does not sit behind a dangling space.
func truncate40(s string) string {
	// Symbols are counted as runes so multi-byte characters stay intact.
	r := []rune(s)
	if len(r) <= 40 {
		return s
	}
	return strings.TrimRight(string(r[:40]), " \t") + "…"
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

// StatusLineEnabled returns whether the statusline is enabled for a chat.
// The default is true when no state is persisted yet.
func (m *Manager) StatusLineEnabled(chatID int64) bool {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if st := m.overlay[chatID]; st != nil {
		return st.StatusLineEnabled
	}
	return true
}

// StatusLineVisibility returns whether a statusline element should be visible
// for a chat. The default is true when no state is persisted yet.
func (m *Manager) StatusLineVisibility(chatID int64, element string) bool {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	st := m.overlay[chatID]
	if st == nil {
		return true
	}
	switch element {
	case "state":
		return st.StatusLineShowState
	case "project":
		return st.StatusLineShowProject
	case "context":
		return st.StatusLineShowContext
	case "tokens":
		return st.StatusLineShowTokens
	case "session":
		return st.StatusLineShowSession
	}
	return true
}

// StatusLinePosition returns the position ("header" or "footer") of a statusline
// element for a chat. The default is footer when no state is persisted yet.
func (m *Manager) StatusLinePosition(chatID int64, element string) string {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	st := m.overlay[chatID]
	if st == nil {
		return "footer"
	}
	switch element {
	case "state":
		if st.StatusLinePositionState == "" {
			return "footer"
		}
		return st.StatusLinePositionState
	case "project":
		if st.StatusLinePositionProject == "" {
			return "footer"
		}
		return st.StatusLinePositionProject
	case "context":
		if st.StatusLinePositionContext == "" {
			return "footer"
		}
		return st.StatusLinePositionContext
	case "tokens":
		if st.StatusLinePositionTokens == "" {
			return "footer"
		}
		return st.StatusLinePositionTokens
	case "session":
		if st.StatusLinePositionSession == "" {
			return "footer"
		}
		return st.StatusLinePositionSession
	}
	return "footer"
}

// SetStatusLineVisibility sets the visibility of a statusline element for a chat,
// persisting the change as part of the overlay.
func (m *Manager) SetStatusLineVisibility(chatID int64, element string, visible bool) error {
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
	switch element {
	case "state":
		st.StatusLineShowState = visible
	case "project":
		st.StatusLineShowProject = visible
	case "context":
		st.StatusLineShowContext = visible
	case "tokens":
		st.StatusLineShowTokens = visible
	case "session":
		st.StatusLineShowSession = visible
	default:
		return fmt.Errorf("unknown statusline element: %s", element)
	}
	m.persistLocked()
	return nil
}

// SetStatusLinePosition sets the position of a statusline element for a chat,
// persisting the change as part of the overlay.
func (m *Manager) SetStatusLinePosition(chatID int64, element string, position string) error {
	if position != "header" && position != "footer" {
		return fmt.Errorf("invalid statusline position: %s", position)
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
	switch element {
	case "state":
		st.StatusLinePositionState = position
	case "project":
		st.StatusLinePositionProject = position
	case "context":
		st.StatusLinePositionContext = position
	case "tokens":
		st.StatusLinePositionTokens = position
	case "session":
		st.StatusLinePositionSession = position
	default:
		return fmt.Errorf("unknown statusline element: %s", element)
	}
	m.persistLocked()
	return nil
}

// SetStatusLineEnabled toggles the footer statusline for a chat, persisting the
// change as part of the overlay.
func (m *Manager) SetStatusLineEnabled(chatID int64, enabled bool) error {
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
	st.StatusLineEnabled = enabled
	m.persistLocked()
	return nil
}

func (m *Manager) StatusLineOption(chatID int64, option string) bool {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	st := m.overlay[chatID]
	if st == nil {
		return true
	}
	switch option {
	case "state":
		return st.StatusLineShowState
	case "project":
		return st.StatusLineShowProject
	case "context":
		return st.StatusLineShowContext
	case "tokens":
		return st.StatusLineShowTokens
	case "session":
		return st.StatusLineShowSession
	}
	return true
}

func (m *Manager) SetStatusLineOption(chatID int64, option string, enabled bool) error {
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
	switch option {
	case "state":
		st.StatusLineShowState = enabled
	case "project":
		st.StatusLineShowProject = enabled
	case "context":
		st.StatusLineShowContext = enabled
	case "tokens":
		st.StatusLineShowTokens = enabled
	case "session":
		st.StatusLineShowSession = enabled
	}
	m.persistLocked()
	return nil
}

// jsonInt extracts an int from a JSON value that may be int, int64, or float64.
func jsonInt(v any) (int, bool) {
	if i, ok := v.(int); ok {
		return i, true
	}
	if i, ok := v.(int64); ok {
		return int(i), true
	}
	if f, ok := v.(float64); ok {
		return int(f), true
	}
	if f, ok := v.(float32); ok {
		return int(f), true
	}
	return 0, false
}

func (m *Manager) SessionTokenStats(chatID int64) (int, int, int) {
	s, err := m.Get(chatID)
	if err != nil || s == nil {
		return 0, 0, 0
	}
	s.mu.Lock()
	client := s.Client
	ctx := s.ctx
	s.mu.Unlock()
	if client == nil || ctx == nil {
		return 0, 0, 0
	}
	resp, err := client.GetSessionStats(ctx)
	if err != nil || resp == nil || !resp.Success {
		return 0, 0, 0
	}
	data := resp.Data
	if data == nil {
		return 0, 0, 0
	}
	inTok, outTok, total := 0, 0, 0
	if t, ok := data["tokens"].(map[string]any); ok {
		if v, ok := jsonInt(t["input"]); ok {
			inTok = v
		}
		if v, ok := jsonInt(t["output"]); ok {
			outTok = v
		}
		if v, ok := jsonInt(t["total"]); ok {
			total = v
		} else if inTok > 0 && outTok > 0 && total == 0 {
			total = inTok + outTok
		}
	} else {
		// fallback: flat keys
		if v, ok := jsonInt(data["tokens"]); ok {
			total = v
		}
		if v, ok := jsonInt(data["total_tokens"]); ok {
			total = v
		}
		if v, ok := jsonInt(data["input_tokens"]); ok {
			inTok = v
		}
		if v, ok := jsonInt(data["output_tokens"]); ok {
			outTok = v
		}
		if inTok > 0 && outTok > 0 && total == 0 {
			total = inTok + outTok
		}
	}
	return inTok, outTok, total
}

func (m *Manager) SessionContextUsage(chatID int64) (int, int, float64) {
	s, err := m.Get(chatID)
	if err != nil || s == nil {
		return 0, 0, 0
	}
	s.mu.Lock()
	client := s.Client
	ctx := s.ctx
	s.mu.Unlock()
	if client == nil || ctx == nil {
		return 0, 0, 0
	}
	resp, err := client.GetSessionStats(ctx)
	if err != nil || resp == nil || !resp.Success {
		return 0, 0, 0
	}
	data := resp.Data
	if data == nil {
		return 0, 0, 0
	}
	cu, ok := data["contextUsage"].(map[string]any)
	if !ok {
		return 0, 0, 0
	}
	tokens, _ := jsonInt(cu["tokens"])
	window, _ := jsonInt(cu["contextWindow"])
	pct, ok := cu["percent"].(float64)
	if !ok {
		pct = 0
	}
	return tokens, window, pct
}

func (m *Manager) SessionModel(chatID int64) (string, string) {
	s, err := m.Get(chatID)
	if err != nil || s == nil {
		return "", ""
	}
	s.mu.Lock()
	client := s.Client
	ctx := s.ctx
	s.mu.Unlock()
	if client == nil || ctx == nil {
		return "", ""
	}
	resp, err := client.GetState(ctx)
	if err != nil || resp == nil || !resp.Success {
		return "", ""
	}
	data := resp.Data
	if data == nil {
		return "", ""
	}
	model, ok := data["model"].(map[string]any)
	if !ok {
		return "", ""
	}
	provider, _ := model["provider"].(string)
	modelId, _ := model["id"].(string)
	return provider, modelId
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
	// The user asked to stop, so the run is being terminated: clear the running
	// marker even when the abort call itself failed, otherwise the session
	// stays marked as running and every later prompt is parked in the queue
	// instead of reaching the engine.
	s.Status = "idle"
	return abortErr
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

// queuedPrompt is one prompt parked while the agent is running. It keeps the
// delivery correlation id it was parked with, so the run it eventually becomes can
// be traced back to the Telegram update that delivered it.
type queuedPrompt struct {
	Text    string
	TraceID contract.TraceID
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
	queue      []queuedPrompt
	unsub      func()
	detached   bool
	draftID    string
	promptText string
	// agentCh is the session's subscription channel on the manager agent bus;
	// the dispatcher goroutine below drains it into the session handlers.
	agentCh chan AgentEvent
	// clientUnsub stops the raw client listener that publishes into the agent
	// bus; unsub stops the bus subscription itself.
	clientUnsub func()

	// streamBlobs reconstructs the assistant's own output from pi's incremental
	// message_update deltas, keyed by contentIndex. Each blob accumulates its
	// block's text until the end marker flushes it through emitBlock, so blocks
	// interleave with tool actions in arrival order.
	streamBlobs map[int]*assistantBlob
	// streamAnswer records that the answer was emitted live (text_end), so
	// finalise does not append it a second time.
	streamAnswer bool
	// lastAnswerText holds the final answer text streamed during the current
	// run (written on each answer flush). It lets finalise carry a final answer
	// on the run-end outcome even when the bridge's draft answer is not
	// available, so a produced answer is never dropped at finalisation time.
	lastAnswerText string
	// streamThinking records that reasoning was emitted live (thinking_end);
	// finish() emits it as a fallback only when the live deltas never arrived.
	streamThinking bool
}

// assistantBlob reconstructs one assistant content block from pi's incremental
// message_update deltas. kind is "thinking" or "answer"; text accumulates
// until the block's end marker flushes it through emitBlock.
type assistantBlob struct {
	kind string
	text string
}

func (s *Session) handleEvent(ev map[string]any) {
	t, _ := ev["type"].(string)
	log.Printf("pibot: agent event chat=%d type=%q", s.ChatID, t)
	switch t {
	case "agent_start":
		s.mu.Lock()
		s.Status = "running"
		s.mu.Unlock()
		s.startStream()
	case "tool_execution_start":
		s.onToolExecutionStart(ev)
	case "message_update":
		s.messageUpdate(ev)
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
	case "compaction_start":
		s.handleReportEvent(ev)
	case "auto_retry_start":
		s.handleReportEvent(ev)
	case "auto_retry_end":
		s.handleReportEvent(ev)
	case "summarization_retry_scheduled":
		s.handleReportEvent(ev)
	case "summarization_retry_attempt_start":
		s.handleReportEvent(ev)
	case "summarization_retry_finished":
		s.handleReportEvent(ev)
	}
}

// handleReportEvent converts a pi CLI mid-run status event into a manager-domain
// contract.BlockReport and emits it through the output bus.
func (s *Session) handleReportEvent(ev map[string]any) {
	t, _ := ev["type"].(string)
	text := reportText(t, ev)
	if text == "" {
		return
	}
	s.emitBlock(&contract.Block{Kind: contract.BlockReport, Text: text})
}

// reportText renders a human-readable report string from a pi CLI status event.
func reportText(t string, ev map[string]any) string {
	switch t {
	case "compaction_start":
		reason, _ := ev["reason"].(string)
		if reason == "" {
			reason = "threshold"
		}
		return fmt.Sprintf("Context compacted (reason: %s)", reason)
	case "auto_retry_start":
		attempt := 1
		if n, isN := ev["attempt"].(float64); isN {
			attempt = int(n)
		}
		errMsg, _ := ev["errorMessage"].(string)
		if errMsg == "" {
			return fmt.Sprintf("Retrying (attempt %d)", attempt)
		}
		return fmt.Sprintf("Retrying (attempt %d): %s", attempt, errMsg)
	case "auto_retry_end":
		return "Retry completed"
	case "summarization_retry_scheduled":
		return "Summarization retry scheduled"
	case "summarization_retry_attempt_start":
		return "Summarization retry attempt started"
	case "summarization_retry_finished":
		return "Summarization retry finished"
	}
	return ""
}

// startStream begins a run's rich-message draft. It allocates a per-run draft id
// and notifies the bridge so it can create the Telegram draft.
func (s *Session) startStream() {
	if s.Manager == nil {
		return
	}
	s.mu.Lock()
	s.draftID = s.Manager.nextDraftID()
	s.lastAnswerText = ""
	s.mu.Unlock()
	s.Manager.EmitRunStart(s.ChatID, s.draftID, s.promptText, contract.TraceIDFrom(s.ctx))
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
	action := ToolAction{Name: toolName, Raw: rawToolCallJSON(ev["args"])}
	if summary := toolActionSummary(ev["args"], toolSummaryMaxLen); summary != "" {
		action.Summary = summary
	}
	s.emitBlock(&contract.Block{Kind: contract.BlockToolCall, Text: formatToolAction(action), ToolName: toolName, Summary: action.Summary})
}

// finish finalises a run. Reasoning and the answer are streamed live via
// message_update (see messageUpdate/flushBlob) and interleave with tool
// actions; finish() only handles the fallbacks (reasoning whose deltas never
// arrived) and summary-level tool actions, then finalises the draft.
func (s *Session) finish(ev map[string]any) {
	// agent_end is the terminal event of a run, so finalise the run even when the
	// running marker was already cleared by Abort (the user asked to stop): the
	// run is ending either way and its answer must still reach the user, with
	// queued prompts still draining afterwards.
	s.mu.Lock()
	s.Status = "idle"
	messages, _ := ev["messages"].([]any)
	text, stopReason, errMsg := extractAssistantText(messages)
	streamThinkingLive := s.streamThinking
	streamAnswerLive := s.streamAnswer
	lastAnswerText := s.lastAnswerText
	draftID := s.draftID
	s.mu.Unlock()

	// Reasoning is streamed live via thinking_end. Emit it here only as a
	// fallback for runs whose deltas never arrived, so no reasoning is
	// silently lost.
	if !streamThinkingLive && s.detailLevel(streamThinking) != DetailOff {
		if thinking := extractThinking(messages); thinking != "" {
			switch s.detailLevel(streamThinking) {
			case DetailSummary:
				s.emitBlock(&contract.Block{Kind: contract.BlockThinking, Text: truncateThinking(thinking)})
			default: // DetailFull
				s.emitBlock(&contract.Block{Kind: contract.BlockThinking, Text: thinking})
			}
		}
	}

	// Collapse buffered tool actions for summary-level chats and surface them
	// before the final answer so they read as context, not noise.
	if s.detailLevel(streamToolAction) == DetailSummary && s.Manager != nil {
		if collapsed := s.Manager.flushToolActions(s.ChatID); collapsed != "" {
			s.emitBlock(&contract.Block{Kind: contract.BlockToolCall, Text: collapsed})
		}
	}

	// The answer is streamed live via text_end. Finalise without re-appending
	// it (empty text) so it is not duplicated; append the extracted answer only
	// when live streaming produced no answer block.
	finaliseText := text
	if streamAnswerLive {
		// The answer was streamed live during this run, so the bridge finalises it
		// from the draft answer. Carry the streamed answer text onto the run-end
		// outcome as well, so final delivery does not depend solely on the bridge's
		// draft state and an answer the engine produced is never dropped.
		finaliseText = lastAnswerText
	}

	if s.Manager != nil {
		traceID := contract.TraceIDFrom(s.ctx)
		if errMsg != "" {
			// A failed run surfaces as a first-class error event, distinct from
			// the run's streamed output: the error text travels on the error event
			// so the ui can answer the user with a plain message.
			s.Manager.EmitRunError(s.ChatID, draftID, errMsg, traceID)
		} else {
			s.Manager.EmitRunEnd(s.ChatID, draftID, finaliseText, stopReason, traceID)
		}
	}

	// Drain queued prompts in order, each as its own run.
	s.mu.Lock()
	if n := len(s.queue); n > 0 {
		next := s.queue[0]
		s.queue = s.queue[1:]
		s.mu.Unlock()
		go func() {
			deliverCtx := contract.WithTraceID(s.ctx, next.TraceID)
			_ = s.Manager.SendPrompt(deliverCtx, s.ChatID, s.Dir, next.Text, nil, nil)
			Trace(deliverCtx, s.ChatID, "handoff", next.Text)
		}()
	} else {
		s.mu.Unlock()
	}
}

// agentBusEventKind maps a raw pi agent event type onto the agent-bus event
// kind. Unknown types map to the empty kind and are ignored by the dispatcher.
func agentBusEventKind(ev map[string]any) agentEventKind {
	t, _ := ev["type"].(string)
	switch t {
	case "agent_start":
		return agentStartEvent
	case "tool_execution_start":
		return agentToolEvent
	case "agent_end":
		return agentEndEvent
	case "agent_settled":
		return agentDoneEvent
	case "agent_exit":
		return agentExitEvent
	}
	return ""
}

// EmitRunStart publishes a run_start on the output bus for the chat: the run's
// first streamed text together with the draft id the ui binds the live draft to.
func (m *Manager) EmitRunStart(chatID int64, draftID string, firstText string, traceID contract.TraceID) {
	m.outputBus.Publish(contract.Event{Kind: contract.RunStart, Conversation: contract.ConversationIDFromInt64(chatID), Run: contract.RunRef(draftID), Text: firstText, Trace: contract.TraceID(traceID)})
	log.Printf("pibot: emit run_start chat=%d draft=%q text=%q trace=%q", chatID, draftID, firstText, traceID)
}

// EmitRunBlock publishes one interim universal block of a run on the output
// bus, carrying the draft the streamed message belongs to.
func (m *Manager) EmitRunBlock(chatID int64, draftID string, block *contract.Block, traceID contract.TraceID) {
	m.outputBus.Publish(contract.Event{Kind: contract.RunBlock, Conversation: contract.ConversationIDFromInt64(chatID), Run: contract.RunRef(draftID), Block: block, Trace: contract.TraceID(traceID)})
	log.Printf("pibot: emit run_block chat=%d draft=%q block=%+v trace=%q", chatID, draftID, block, traceID)
}

// EmitRunEnd publishes the run's final outcome on the output bus: the final
// answer text (empty when the answer was streamed live) and the stop reason.
func (m *Manager) EmitRunEnd(chatID int64, draftID string, text, stopReason string, traceID contract.TraceID) {
	m.outputBus.Publish(contract.Event{Kind: contract.RunEnd, Conversation: contract.ConversationIDFromInt64(chatID), Run: contract.RunRef(draftID), Text: text, Cause: contract.StopCause(stopReason), Trace: contract.TraceID(traceID)})
	log.Printf("pibot: emit run_end chat=%d draft=%q text=%q stop=%q trace=%q", chatID, draftID, text, stopReason, traceID)
}

// EmitRunError publishes a run error on the output bus: a first-class error
// outcome distinct from the run's streamed output, carrying the error text the
// ui layer surfaces to the user as a plain message.
func (m *Manager) EmitRunError(chatID int64, draftID string, text string, traceID contract.TraceID) {
	m.outputBus.Publish(contract.Event{Kind: contract.RunError, Conversation: contract.ConversationIDFromInt64(chatID), Run: contract.RunRef(draftID), Text: text, Trace: contract.TraceID(traceID)})
	log.Printf("pibot: emit run_error chat=%d draft=%q text=%q trace=%q", chatID, draftID, text, traceID)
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
func (s *Session) emitBlock(block *contract.Block) {
	if s.Manager == nil || block == nil {
		return
	}
	s.mu.Lock()
	draftID := s.draftID
	s.mu.Unlock()
	if draftID == "" {
		return
	}
	s.Manager.EmitRunBlock(s.ChatID, draftID, block, contract.TraceIDFrom(s.ctx))
}

// messageUpdate handles pi's message_update event: incremental deltas of the
// assistant's own output. Pi streams thinking and answer text as
// thinking_delta/text_delta pairs, each closed by an end marker (…_end), keyed
// by contentIndex. The agent layer owns this reconstruction and emits each
// block once, at its end marker, so it interleaves with tool actions in
// arrival order. Tool-call deltas are intentionally ignored here — tool
// actions arrive via tool_execution_start.
func (s *Session) messageUpdate(ev map[string]any) {
	ame, _ := ev["assistantMessageEvent"].(map[string]any)
	if ame == nil {
		return
	}
	idx := contentIndex(ame["contentIndex"])
	if idx < 0 {
		return
	}
	delta, _ := ame["delta"].(string)

	switch {
	case typeIs(ame["type"], "thinking_delta"):
		s.ingestBlob(idx, "thinking", delta)
	case typeIs(ame["type"], "text_delta"):
		s.ingestBlob(idx, "answer", delta)
	case typeIs(ame["type"], "thinking_end"):
		s.flushBlob(idx, "thinking")
	case typeIs(ame["type"], "text_end"):
		s.flushBlob(idx, "answer")
	}
}

// contentIndex converts a JSON number (float64) content index to an int,
// returning -1 when the value is absent or not a number.
func contentIndex(v any) int {
	n, ok := v.(float64)
	if !ok {
		return -1
	}
	return int(n)
}

// typeIs reports whether v is the string s. JSON numbers decode to float64 in
// map[string]any; the delta type is always a string, so a plain assertion
// suffices but typeIs keeps the call sites in messageUpdate readable.
func typeIs(v any, s string) bool {
	got, _ := v.(string)
	return got == s
}

// ingestBlob accumulates a delta into the blob for its contentIndex, creating
// the blob on first arrival.
func (s *Session) ingestBlob(idx int, kind, delta string) {
	s.mu.Lock()
	if s.streamBlobs == nil {
		s.streamBlobs = map[int]*assistantBlob{}
	}
	blob := s.streamBlobs[idx]
	if blob == nil {
		blob = &assistantBlob{kind: kind}
		s.streamBlobs[idx] = blob
	}
	blob.text += delta
	s.mu.Unlock()
}

// flushBlob emits the accumulated blob for its contentIndex and drops it.
func (s *Session) flushBlob(idx int, kind string) {
	s.mu.Lock()
	blob := s.streamBlobs[idx]
	delete(s.streamBlobs, idx)
	switch kind {
	case "answer":
		s.streamAnswer = true
		s.lastAnswerText = strings.TrimSpace(blob.text)
	case "thinking":
		s.streamThinking = true
	}
	s.mu.Unlock()

	if blob == nil || strings.TrimSpace(blob.text) == "" {
		return
	}

	text := blob.text
	var block *contract.Block
	switch kind {
	case "answer":
		text = strings.TrimSpace(blob.text)
		block = &contract.Block{Kind: contract.BlockAnswer, Text: text}
	case "thinking":
		switch s.detailLevel(streamThinking) {
		case DetailOff:
			return
		case DetailSummary:
			text = truncateThinking(text)
		}
		block = &contract.Block{Kind: contract.BlockThinking, Text: text}
	}

	s.emitBlock(block)
}

// formatToolAction renders a tool action as the block text shown during a run.
// A tool action that carries a raw payload (full raw tool-call JSON) uses it
// verbatim; otherwise it falls back to the human-readable "Name: Summary" line.
func formatToolAction(a ToolAction) string {
	if a.Raw != "" {
		return a.Raw
	}
	if a.Summary != "" {
		return a.Name + ": " + a.Summary
	}
	return a.Name
}

// rawToolCallJSON renders tool arguments as a compact JSON string carrying
// the full raw tool-call payload for the stream. It returns "" when no arguments
// are available so callers fall back to the human-readable summary.
func rawToolCallJSON(args any) string {
	if args == nil {
		return ""
	}
	data, err := json.Marshal(args)
	if err != nil {
		return ""
	}
	raw := string(data)
	if raw == "null" || raw == "" {
		return ""
	}
	return raw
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
