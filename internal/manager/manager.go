package manager

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// The idle window is the centre's rule, not this package's: DefaultIdleTimeout
// below is a binding to manager.IdlePolicy's default, and NewIdlePolicy is what
// applies a configured one. The window itself is decided in internal/manager.

// Stream block text for the final-answer heading a run surfaces before the
// answer is finalised.

// AgentKindPi is the pi agent kind identifier used by the bridge.
const AgentKindPi = "pi"

// The command vocabulary is the core's: internal/agent/command.go declares CommandSpec, and
// this centre carries those values - the name, the description, the classification and the
// provenance the adapter read out of the agent's answer - without re-cutting them. The second
// shape this package used to keep for the bridge is gone (row 16.8 of layered-module-architecture):
// an interface that shows a command and sends it back shows and sends the agent's own words.

// statusLineSetting resolves an element name a menu or a command sent, and answers with
// the wording the bridge is served today when the name holds nothing.
func statusLineSetting(element string) (StatusElement, error) {
	el, ok := ParseStatusElement(element)
	if !ok {
		return "", fmt.Errorf("unknown statusline element: %s", element)
	}
	return el, nil
}

type Manager struct {
	mu          sync.Mutex
	sessions    map[contract.ConversationID]*Session
	detached    map[contract.ConversationID]*Session
	maxSessions int
	// handoffWindow bounds a chain of orders: how long an act of ending one host and raising another stands
	// against the next order read for this conversation. A field for the standing reason - a bound a test cannot
	// state is a bound a test has to sit through. See defaultHandoffWindow.
	handoffWindow time.Duration
	cliPath       string
	args          []string
	cwd           string
	// workSource is the reader of a project's planning state - which changes are open, how far their rows
	// have come, what their goals say. internal/openspec does the reading; the composition root hands it
	// here, and the centre answers a chat's work state through it (chatwork.go).
	workSource WorkSource
	// publishedStatus holds, for each conversation, what an extension published for that chat's status
	// line, keyed by the record's own statusKey. The centre is where it stands because a run reader dies with its
	// run, and a status published at the third message would be gone by the fifth; the bridge asks for it once
	// per composed message, the way it asks the work figures (published_status.go).
	publishedMu     sync.Mutex
	publishedStatus map[contract.ConversationID]map[string]string
	// agentWait is how long a send may wait for work the agent said it is still doing: a prompt
	// whose response waits for preflight to end, which can itself be an automatic context
	// compaction, or a manual compaction waiting for its summary. It is a backstop for a model
	// request that never answers at all, never a bound on honest work — a measured compaction on
	// this machine took 2min 18s and 2min 39s. A field, because a bound a test cannot state is a
	// bound a test has to sit through: tests write milliseconds and finish in milliseconds.
	agentWait AwaitingBound
	// compactionFollowUp is how often a session that said it is compacting says it again, with the
	// time the wait has already cost. It is a field for the same reason agentWait is one: a bound a
	// test cannot state is a bound a test has to sit through, and the follow-up is worth testing at
	// the interval it fires at rather than at three minutes.
	compactionFollowUp time.Duration
	// cutWait is how long this bridge waits for the agent to say a run has ended after the cut went
	// out. See defaultCutWait: the healthy answer is measured in milliseconds, so reaching this bound
	// is a named fact about the run, not a slowness. A field for the standing reason — a bound a test
	// cannot state is a bound a test has to sit through.
	cutWait AwaitingBound
	// steerWait is how long a `steer` send waits for the agent to say whether it took the reader's text
	// into the run that is going. See defaultSteerWait: the answer is measured in a millisecond, and the
	// wait happens under the session lock, so this is deliberately not agentWait. A field for the
	// standing reason - a bound a test cannot state is a bound a test has to sit through.
	steerWait AwaitingBound
	// sendSteerFn overrides how a steer frame reaches the session's agent for tests; nil means
	// steerOverClient. It is the twin of sendPromptFn for the same reason: the answer the agent gives
	// about a steer is the fact the centre acts on, and a test states that answer instead of building a
	// process to elicit it.
	sendSteerFn func(ctx context.Context, s *Session, prompt agent.Prompt) (*sendAnswer, error)
	// The live agent is the concrete agent side's, and this centre reaches it through the ports
	// internal/agent declares - row 16.2 of layered-module-architecture under Decision 16, the Master's
	// «Менеджер отвечает за управление, а адаптер за запуск одного конкретного харнеса». One launcher
	// value answers all seven; the centre holds the ports and addresses a conversation through them, and
	// holds no harness of its own.
	harness      agent.HarnessLauncher
	runner       agent.RunDriver
	agentSession agent.LiveSession
	figures      agent.LiveFigures
	commander    agent.CommandSource
	parked       agent.ParkedQuestions
	answering    agent.AnsweringModel
	// levels is the reasoning-level capability, bound from the live-agent bundle only when the value
	// behind it carries the capability: a harness that holds none leaves this unbound, and the asks
	// refuse with the missing capability named rather than with a method nobody implemented.
	levels agent.ThinkingLevels
	// switchSession fakes the pi session switch RPC for tests; nil means the
	// real client-backed switch runs.
	switchSession func(ctx context.Context, chatID int64, sessionPath string) error
	// sendPromptFn overrides how a prompt reaches the session's agent for tests; nil means
	// the real sendPrompt runs. A test that has to say what a woken agent was told stands in
	// here. The process start is no longer this package's to stand in for: since row 16.2 the
	// centre asks the agent side to raise a live agent, so a test that wants a standing-in
	// agent is given one as a port, not as a hook on this value.
	sendPromptFn func(ctx context.Context, s *Session, prompt agent.Prompt) (*sendAnswer, error)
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

	// uncarriedNoticed names the chats that have already been told, in the run they are in, that a
	// question cannot be answered from them. One notice per run is enough for a reader to know the shape
	// of what happened; a notice per question is how one agent turned into a flood.
	uncarriedNoticed map[contract.ConversationID]bool
	// dialogs holds the questions this daemon has been asked and has not yet answered, publishing
	// them on the output bus the runs already travel on.
	dialogs *DialogLedger
	// reporter is the centre's door this adapter reports through: it does not publish onto
	// the bus an interface listens on, it hands what it observed to the centre and lets the
	// centre put it there. Built on first use because the hub it stands on is created
	// together with the manager.
	reporter     agent.Reporter
	reporterOnce sync.Once

	// runRefs issues the per-run identity. It is the centre's issuer (task 5.1): the
	// id is what the streamed message, the log line and the run's own events all use
	// to mean the same run, so the allocation is not this package's private counter
	// any more. The ids stay monotonically increasing non-zero integers, which is
	// what makes Telegram animate the stream instead of replacing the message.
	runRefs *RunRefs

	// idle is the centre's rule for an unused session: how long the wait is and
	// when it has ended. This package still starts the timer and still stops the
	// client, because 5.1 has moved the rule and not yet the loop that applies it.
	idle IdlePolicy

	// records is the agent side's reading of its own session records, handed to this centre at
	// wiring (row 14.5). This package never builds it, never names the directory it walks, and
	// never reads a record type it cannot read: every question about a record is asked through
	// agent.SessionRecords. A centre that was handed nothing answers with noRecords, which
	// refuses rather than reporting an agent that has no sessions.
	records agent.SessionRecords
	// stateMu guards the persisted state and the merged working set. It is
	// separate from mu so that RPC calls made while persisting do not hold the
	// session lock.
	stateMu   sync.Mutex
	stateFile string
	// stateStore is the centre's reader and writer of the state document. The harness
	// decides when it is called; what the document looks like is not decided here.
	stateStore *StateStore

	// detailStore holds the global detail levels for the thinking and tool-action
	// streams. It is nil until SetDetailStore is called.
	detailStore *DetailStore

	// agentCommandsMu guards agentCommands; it is separate from mu so that
	// harness-facing agent knowledge reads do not contend with session locks.
	agentCommandsMu sync.Mutex
	// agentCommands caches the commands an agent answered, keyed by the agent kind
	// together with the project directory the answer was resolved for: the agent's own
	// answer carries which project each command came from, so a list resolved in one
	// project is not this centre's knowledge about a chat bound to another. The manager
	// owns the agent command knowledge and is the entry point of the UI-initiated agent
	// command flow.
	agentCommands map[agentCommandsKey][]agent.CommandSpec
	// selectedAgentKind is the agent kind currently selected for the bridge.
	selectedAgentKind string

	// bindings is the centre's registry of what each chat is bound to. The harness kept
	// this map itself until now; the records inside it are the centre's too.
	//
	// It is held as a value, not a pointer, because its zero value means "nothing bound" and
	// needs no setup: a Manager assembled by a test, or by a call path that forgot an init,
	// gets a working registry instead of a nil dereference. That is the same choice the detail
	// and project registries made for the same reason.
	bindings Bindings
	// projects is the centre's merged list of projects a reader can work in (task
	// 5.1). It used to be a map this package filled and read by hand, which is where
	// the unlocked read in Merge came from.
	projects *ProjectRegistry
	loaded   bool
	// stateWriteFailed remembers that the reader has already been told the state file
	// cannot be written, so the log says it once instead of once per prompt.
	stateWriteFailed bool

	// restartNotices is what row 12.7 owes per conversation: the restart that cut this conversation's run,
	// said once to the agent of that session rather than narrated to the chat. Guarded by stateMu.
	restartNotices map[contract.ConversationID]string

	// selfWake is what a host that ended by its own accepted self-restart ask owes to the next process of
	// that conversation: the ask to wake it with, and the moment that ask was accepted. It is keyed by the
	// conversation, because the act ends one conversation's host and leaves the bridge and every other chat
	// standing. Guarded by stateMu.
	selfWake map[contract.ConversationID]owedSelfWake
	// selfWakeClaimed holds the wake-ups this process has handed to an agent and not yet seen reach the
	// conversation. It is what makes settleSelfWake answer the right run: a claimed wake-up is spent by an ending
	// that carried something to the conversation and put back owed by one that carried nothing, and only the claim
	// says which conversation owns that answer.
	selfWakeClaimed map[contract.ConversationID]owedSelfWake
}

func NewManager(cliPath string, args []string, cwd string, maxSessions int) *Manager {
	if maxSessions <= 0 {
		maxSessions = 8
	}
	// The live agents of this process are raised by the wiring, not here: what reaches a centre is the
	// bundle of ports SetLiveAgent hands. Until that bundle arrives, the ports answer the one fact that
	// is true of such a centre - no live agent stands behind this conversation - and they answer it in the
	// name the centre already acts on, instead of leaving the caller to crash on a nil.
	m := &Manager{
		sessions:        map[contract.ConversationID]*Session{},
		detached:        map[contract.ConversationID]*Session{},
		maxSessions:     maxSessions,
		agentWait:       defaultAgentWait,
		steerWait:       defaultSteerWait,
		cutWait:         defaultCutWait,
		cliPath:         cliPath,
		args:            args,
		cwd:             cwd,
		idle:            NewIdlePolicy(0),
		restartNotices:  map[contract.ConversationID]string{},
		runRefs:         NewRunRefs(),
		projects:        NewProjectRegistry(),
		publishedStatus: map[contract.ConversationID]map[string]string{},
		agentBus:        NewHub[AgentEvent](),
		outputBus:       NewHub[contract.Event](),
		agentCommands:   map[agentCommandsKey][]agent.CommandSpec{},
	}
	m.SetLiveAgent(centreHoldsNoAgent{})
	return m
}

// defaultAgentWait is the backstop behind a wait for work the agent is still doing. Measured
// compactions on this machine took 2min 18s and 2min 39s, and the reader is told at three
// minutes and every three minutes after that that the wait is still honest, with /stop in the
// sentence — so this number is not a limit on the agent's work. It exists for the one failure
// that has no other end: a model request that never answers, which would otherwise hold a chat
// open forever.
const defaultAgentWait = AwaitingBound(30 * time.Minute)

// agentWaitBound answers how long a send waiting on the agent's own work may sit: the manager's
// number when it has one. A manager assembled by hand, as a test assembles one, gets the written
// default rather than a zero that would give the wait up at once. The nil receiver is answered
// here on purpose, so a session built without a manager still gets a real bound.
func (m *Manager) agentWaitBound() AwaitingBound {
	if m == nil || m.agentWait == 0 {
		return defaultAgentWait
	}
	return m.agentWait
}

// setAgentWait states the backstop for this manager. A test calls it with Milliseconds(60) and
// finishes in 60ms; production runs on the number NewManager wrote.
func (m *Manager) setAgentWait(b AwaitingBound) { m.agentWait = b }

// AgentBus returns the agent bus: the hub the agent layer publishes raw agent
// lifecycle events to, and the manager consumes in its event loop.
func (m *Manager) AgentBus() AgentHub {
	return m.agentBus
}

// OutputBus returns the output bus: the hub universal run output lands on, which
// is where the centre's door puts what adapters report and where the ui layer subscribes.
// Returning it is the interface side's half of the seam, not the adapter's.
func (m *Manager) OutputBus() OutputHub {
	return m.outputBus
}

// Reporter is the centre's door for what this adapter observes mid-run: the adapter
// reports to it and never reaches the output bus itself. Subscribing stays the
// interface side's own business, which is the point of the door — the adapter has no way
// to name a listener, a handler or a transport.
func (m *Manager) Reporter() agent.Reporter {
	m.reporterOnce.Do(func() { m.reporter = NewReporter(m.outputBus) })
	return m.reporter
}

// AgentCommands returns the commands available to the currently selected agent
// kind. Which commands exist is answered by the agent adapter in agent.CommandSpec
// values; this cache holds this centre's binding over that answer, per agent kind, and it is
// reused until refreshed through SetAgentCommands or RefreshAgentCommands.
func (m *Manager) AgentCommands(ctx context.Context, chatID int64) ([]agent.CommandSpec, error) {
	dir := m.LastDir(chatID)
	m.agentCommandsMu.Lock()
	defer m.agentCommandsMu.Unlock()
	if m.agentCommands == nil {
		m.agentCommands = map[agentCommandsKey][]agent.CommandSpec{}
	}
	kind := m.selectedAgentKind
	if kind == "" {
		kind = AgentKindPi
	}
	// The answer is looked up for this project, not for this agent kind alone: what the
	// agent has to offer is scoped to the project its client was raised in, so a list
	// resolved while the reader worked in another directory is not an answer about this
	// one.
	if commands, ok := m.agentCommands[agentCommandsKey{kind: kind, dir: dir}]; ok {
		return commands, nil
	}
	// Return no commands when there is no session; do NOT spawn a client just to
	// list commands. A missing session must not trigger a spawn, and it must not
	// be recorded as this agent kind's command set either: "there was no agent to
	// ask" is not "this agent has no commands". Caching the empty answer here is
	// what froze the Telegram menu without the agent's commands for the rest of the
	// process's life, because the first menu application after a restart happens
	// before any agent process exists for the chat. Warming the session a reader was
	// last in (WarmAgentCommands) is what makes an answer exist before that first
	// application instead of caching its absence.
	m.mu.Lock()
	hasSession := false
	if s, ok := m.sessions[contract.ConversationIDFromInt64(chatID)]; ok {
		hasSession = s.live
	}
	m.mu.Unlock()
	if !hasSession {
		return []agent.CommandSpec{}, nil
	}
	s, err := m.GetSession(ctx, chatID, dir)
	if err != nil {
		log.Printf("[agentcmd] AgentCommands chat=%d GetSession err=%v dir=%q", chatID, err, dir)
		return nil, err
	}
	if s == nil || !s.live {
		log.Printf("[agentcmd] AgentCommands chat=%d no live agent answers this conversation dir=%q", chatID, dir)
		return []agent.CommandSpec{}, nil
	}
	specs, err := m.commander.Commands(ctx, contract.ConversationIDFromInt64(chatID))
	if err != nil {
		log.Printf("[agentcmd] AgentCommands chat=%d the agent side refused the command ask: %v", chatID, err)
		return nil, err
	}
	commands := (specs)
	if len(commands) == 0 {
		// The agent answered with nothing parseable. Leave this project unresolved so a
		// later opportunity asks the agent again instead of keeping an empty set as the
		// answer for it.
		log.Printf("[agentcmd] AgentCommands chat=%d GetCommands returned no commands; not cached", chatID)
		return []agent.CommandSpec{}, nil
	}
	m.agentCommands[agentCommandsKey{kind: kind, dir: dir}] = commands
	return commands, nil
}

// SetAgentCommands stores the commands for the currently selected agent kind.
// The manager owns the agent command knowledge and acts as the entry point of
// the UI-initiated agent command flow: the ui layer asks the manager instead of
// the harness directly.
func (m *Manager) SetAgentCommands(ctx context.Context, chatID int64, commands []agent.CommandSpec) error {
	dir := m.LastDir(chatID)
	m.agentCommandsMu.Lock()
	defer m.agentCommandsMu.Unlock()
	if m.agentCommands == nil {
		m.agentCommands = map[agentCommandsKey][]agent.CommandSpec{}
	}
	kind := m.selectedAgentKind
	if kind == "" {
		kind = AgentKindPi
	}
	m.agentCommands[agentCommandsKey{kind: kind, dir: dir}] = commands
	return nil
}

// RefreshAgentCommands drops the cached command set of the currently selected
// agent kind so the next AgentCommands call re-resolves it through the harness
// instead of reusing a stale entry. It backs the UI-initiated refresh of the
// agent command knowledge.
func (m *Manager) RefreshAgentCommands(ctx context.Context, chatID int64) error {
	dir := m.LastDir(chatID)
	m.agentCommandsMu.Lock()
	defer m.agentCommandsMu.Unlock()
	if m.agentCommands == nil {
		m.agentCommands = map[agentCommandsKey][]agent.CommandSpec{}
	}
	kind := m.selectedAgentKind
	if kind == "" {
		kind = AgentKindPi
	}
	// A refresh forgets the answer held for the project this chat works in. When the
	// call arrives with no project named it forgets every answer held for this agent
	// kind, which is the wider case the UI uses when it wants the agent asked again.
	if dir == "" {
		for key := range m.agentCommands {
			if key.kind == kind {
				delete(m.agentCommands, key)
			}
		}
		return nil
	}
	delete(m.agentCommands, agentCommandsKey{kind: kind, dir: dir})
	return nil
}

// SetStateFile points the manager at the pibot state file. An empty path falls back to
// the default pibot state file location so persisted state and detail levels stay bound
// even when the caller did not configure a state file.
//
// It derives nothing about the agent any more (row 14.5 of layered-module-architecture).
// The location of an agent's records belongs to the agent side, and the only way this
// centre reaches them is the value SetSessionRecords hands it.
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
		m.stateStore = NewStateStore(path)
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
	m.bindings.Ensure(chatID).BindDir(dir)
	m.persistLocked()
}

// captureSession reads the current session file path from what the agent adapter reports
// about the live session and stores
// it in the overlay, persisting the change.
func (m *Manager) captureSession(ctx context.Context, chatID int64) {
	conv := contract.ConversationIDFromInt64(chatID)
	m.mu.Lock()
	s := m.sessions[conv]
	m.mu.Unlock()
	if s == nil {
		// A host that was replaced - revived for an ordered hand-off, or raised again after a self-restart -
		// leaves no session in this map: the exit notice took it away before the new process stood. The
		// adapter still knows which record that process works in, and asking it is the only way the overlay
		// learns the successor identity instead of keeping the one the old host left behind (row 2.4).
		meta, err := m.agentSession.CurrentSession(ctx, conv)
		if err != nil || meta.Ref == "" {
			return
		}
		m.stateMu.Lock()
		defer m.stateMu.Unlock()
		m.bindings.Ensure(chatID).BindSession(string(meta.Ref))
		m.persistLocked()
		return
	}
	meta, err := m.agentSession.CurrentSession(ctx, s.ConvID)
	if err != nil || meta.Ref == "" {
		return
	}
	sessionPath := string(meta.Ref)
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	m.bindings.Ensure(chatID).BindSession(sessionPath)
	m.persistLocked()
}

// loadOverlay reads the persisted overlay through the centre's store. A file that is not
// there yet is a daemon that has not remembered anything; a file the centre cannot
// understand is said out loud, because the alternative is a daemon that drops every chat
// binding between restarts in silence.
func (m *Manager) loadOverlayLocked() {
	if m.stateStore == nil {
		return
	}
	stored, err := m.stateStore.Load()
	if err != nil {
		log.Printf("pibot: the state document could not be read and no chat binding was restored: %v", err)
		return
	}
	kept := make(map[int64]*ChatState, len(stored))
	for chat, state := range stored {
		if state == nil {
			continue
		}
		kept[chat] = state
	}
	m.bindings.Replace(kept)
}

// persist writes the overlay through the centre's store. Callers must hold stateMu.
//
// A failed write is reported once per process rather than on every call: the harness used
// to drop the error entirely, which made a daemon that cannot write its state file look
// exactly like a daemon that has nothing to remember. Saying it once is enough for the
// reader to know, and saying it on every prompt would bury the rest of the log.
func (m *Manager) persistLocked() {
	if m.stateStore == nil {
		return
	}
	if err := m.stateStore.Save(m.bindings.All()); err != nil {
		if !m.stateWriteFailed {
			m.stateWriteFailed = true
			log.Printf("pibot: chat state could not be written to %s: %v", m.stateStore.Path(), err)
		}
		return
	}
	m.stateWriteFailed = false
}

// recordedProjectDirs asks the agent side which of its projects hold session records. The reading
// is the adapter's (internal/agent/pi SessionStore.ProjectsWithRecords, proven there by
// TestProjectsWithRecordsOrdersTheDirectories); this side only asks. It is deliberately not a door
// the bridge asks through - the bridge reads projects through agent.ProjectSource (row 3.4).
func (m *Manager) recordedProjectDirs(ctx context.Context) (map[string]struct{}, error) {
	projects, err := m.recordReading().ProjectsWithRecords(ctx)
	if err != nil {
		return nil, err
	}
	dirs := make(map[string]struct{}, len(projects))
	for _, project := range projects {
		dirs[project.Dir] = struct{}{}
	}
	return dirs, nil
}

// Merge reads the agent session store and merges it with the overlay into the
// centre's project registry.
//
// The overlay is read under stateMu, the lock every writer of it holds. It used to be
// walked unlocked here, and that pairing — a run binding a chat's project directory
// (setDirOverlay, captureSession, SetRegistered, all under stateMu) against a chat
// opening the project menu (MergedProjectDirs, which calls Merge) — is a concurrent
// map read and map write. Go treats that as a fatal error, so the daemon would die
// rather than answer wrongly, and it would do it at the moment a reader was choosing a
// project. TestMergedProjectDirsDoesNotReadTheOverlayWhileAnotherGoroutineBindsAChat is
// the regression test for that crash.
//
// The snapshot is taken under the lock and the merge is done outside it, so the
// registry's own lock is never held while the session state lock is, and never inside
// it.
func (m *Manager) Merge(ctx context.Context) error {
	dirs, err := m.recordedProjectDirs(ctx)
	if err != nil {
		dirs = map[string]struct{}{}
	}
	for dir := range m.bindings.BoundDirs() {
		dirs[dir] = struct{}{}
	}
	m.projects.Replace(dirs)
	return nil
}

// MergedProjectDirs returns the deduplicated, lexicographically sorted union of:
//   - projects that have at least one session (sessions-derived), and
//   - projects tracked in the manager's overlay meta list without sessions.
//
// It ensures the merge is up to date before returning, then reads the sorted list from
// the centre's registry rather than walking the merged map here: the ordering is the
// registry's rule, and this package is one of its readers.
func (m *Manager) MergedProjectDirs() []string {
	if err := m.Merge(context.Background()); err != nil {
		log.Printf("pibot: manager merge failed: %v", err)
	}
	return m.projects.Sorted()
}

// ProjectDirs returns the sorted merged working set of project directories.
func (m *Manager) ProjectDirs() []string {
	return m.MergedProjectDirs()
}

// Projects answers the port the abstraction declares (agent.ProjectSource) from the
// agent's own session store. The store reading is internal/agent/pi's; this side only
// reaches it and restates the result in the port's words: a directory, no reader-facing
// label and no session count, because those are the interface layer's and a session
// listing's answers.
func (m *Manager) Projects(ctx context.Context) ([]agent.ProjectMeta, error) {
	dirs, err := m.recordedProjectDirs(ctx)
	if err != nil {
		return nil, err
	}
	return projectMetas(dirs), nil
}

// MergedProjects answers the same port for the centre's merged working set: the
// directories the agent's store holds plus the directories a conversation is bound to.
// The merge stays where it has always been - Merge, under the locks that keep the
// overlay safe to read - and this only states its result in the port's words.
func (m *Manager) MergedProjects(ctx context.Context) ([]agent.ProjectMeta, error) {
	return projectMetaList(m.MergedProjectDirs()), nil
}

// projectMetas turns a set of directories into the port's list, ordered by directory so
// two calls answer the same sequence to the same state.
func projectMetas(dirs map[string]struct{}) []agent.ProjectMeta {
	names := make([]string, 0, len(dirs))
	for dir := range dirs {
		names = append(names, dir)
	}
	sort.Strings(names)
	return projectMetaList(names)
}

// projectMetaList wraps an ordered list of directories as the port's values.
func projectMetaList(dirs []string) []agent.ProjectMeta {
	metas := make([]agent.ProjectMeta, 0, len(dirs))
	for _, dir := range dirs {
		metas = append(metas, agent.ProjectMeta{Dir: dir})
	}
	return metas
}

// SessionCount returns the number of currently active sessions.
func (m *Manager) SessionCount() int {
	m.mu.Lock()
	count := len(m.sessions)
	m.mu.Unlock()
	return count
}

// activeSessionPaths returns the set of session file paths that are currently
// attached to a chat (referenced by overlay.Session). A session with an active
// pi instance is protected from deletion.
func (m *Manager) activeSessionPaths() map[string]struct{} {
	return m.bindings.BoundSessions()
}

// DeleteCompletedSessions removes the records of one project directory that no conversation this
// centre holds is on, and reports how many went. Which records are held is this side's knowledge:
// a record a live conversation is on is named in the set handed over, and nothing else about a
// record is decided here. What it means for a record to belong to a project, and how one is
// removed, is the agent side's own reading (internal/agent/pi SessionStore.ClearUnheld, proven
// there by TestClearUnheldRemovesOnlyWhatTheCentreDoesNotHoldAndCountsIt).
func (m *Manager) DeleteCompletedSessions(projectDir string) (int, error) {
	held := m.activeSessionPaths()
	refs := make([]agent.SessionRef, 0, len(held))
	for path := range held {
		refs = append(refs, agent.SessionRef(path))
	}
	return m.recordReading().ClearUnheld(context.Background(), projectDir, refs)
}

// DeleteProject removes a project whole and reports how many session records went: every record of
// the project directory is removed - including the records a live conversation is on - the live
// sessions of the chats working in it are ended in both pools, and those chats are unbound while
// their records, and so their settings, are kept. A chat unbound this way keeps its chat; the whole
// record going is Bindings.Unbind, which this ask does not use. The project's source directory on
// disk is never touched: this centre owns records and bindings, not the reader's code.
func (m *Manager) DeleteProject(projectDir string) (int, error) {
	// The sessions first, because a process still writing a record is a record that comes back.
	// Both pools are walked: the detached pool holds chats between runs, and a session of this
	// project waits there exactly as it stands routed.
	m.mu.Lock()
	for conv, s := range m.sessions {
		if s.Dir == projectDir {
			m.removeLocked(context.Background(), s)
			delete(m.sessions, conv)
		}
	}
	for conv, s := range m.detached {
		if s.Dir == projectDir {
			m.endSessionLocked(context.Background(), s)
			delete(m.detached, conv)
		}
	}
	m.mu.Unlock()

	// Then the bindings: the chats working in the project lose the project and the record it
	// pointed at, and keep everything else. The record is read through All's copy, never the live
	// map, and each unbind takes the centre's own state lock the way SetRegistered does.
	for chatID, st := range m.bindings.All() {
		if st == nil || st.BoundDir() != projectDir {
			continue
		}
		m.stateMu.Lock()
		kept := m.bindings.Ensure(chatID)
		kept.BindDir("")
		kept.BindSession("")
		m.persistLocked()
		m.stateMu.Unlock()
	}

	return m.recordReading().ClearUnheld(context.Background(), projectDir, nil)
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

// manager.DetailLevels returns the global detail levels, or the off/off default when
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

// SetIdleTimeout keeps the seam the bridge already uses and hands the decision to
// the centre: the number arrives here, and NewIdlePolicy is what decides that an
// unset or negative number means the default window.
func (m *Manager) SetIdleTimeout(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.idle = NewIdlePolicy(d)
}

// IdleWindow is how long this harness will wait before it lets go of an unused
// session, read from the centre's policy rather than from a local constant.
func (m *Manager) IdleWindow() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.idle.Window()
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
	if s, ok := m.sessions[contract.ConversationIDFromInt64(chatID)]; ok {
		m.mu.Unlock()
		return s, nil
	}
	m.mu.Unlock()

	m.stateMu.Lock()
	st := m.bindings.Get(chatID)
	m.stateMu.Unlock()
	m.mu.Lock()
	if s, ok := m.takeDetachedLocked(ctx, chatID, dir); ok && s != nil {
		m.mu.Unlock()
		m.captureSession(ctx, chatID)
		return s, nil
	}
	m.mu.Unlock()
	if st != nil && st.BoundSession() != "" {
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
	if err := m.SwitchSession(ctx, chatID, st.BoundSession()); err != nil {
		m.removeLocked(ctx, s)
		return nil, err
	}
	return s, nil
}

// SetSessionRecords hands this centre the agent side's reading of its own session records. It is
// called once, at wiring, before the centre serves anything: the value is the concrete agent side's,
// and this package keeps no store value, no store location, and no record type of its own (row
// 14.5). A wiring that hands nothing is not read as an agent with no sessions: recordReading
// answers that case with a refusal.
func (m *Manager) SetSessionRecords(records agent.SessionRecords) {
	m.records = records
}

// recordReading is the one place this package reaches for the port, so a centre that was never
// wired fails at the ask instead of reporting an agent whose sessions are empty.
func (m *Manager) recordReading() agent.SessionRecords {
	if m.records == nil {
		return noRecords{}
	}
	return m.records
}

// noRecords is what this centre answers with when nobody handed it a reading of the agent's
// records. Every ask refuses, because "I cannot reach the agent's records" and "the agent has no
// sessions" are different facts and only the first one is true here.
type noRecords struct{}

var _ agent.SessionRecords = noRecords{}

// errNoSessionRecords names the missing wiring, so a refusal says which seam was left open.
var errNoSessionRecords = errors.New("no agent session records were handed to this centre (SetSessionRecords)")

func (noRecords) ProjectsWithRecords(context.Context) ([]agent.ProjectMeta, error) {
	return nil, errNoSessionRecords
}

func (noRecords) EndingStatement(context.Context, agent.SessionRef) (agent.RunEndingStatement, bool, error) {
	return agent.RunEndingStatement{}, false, errNoSessionRecords
}

// An order for a later session is a fact about a record, so a centre holding no reading of the agent's records
// says that rather than answering "no order was placed" - the two are different facts and only the first is
// true here.
func (noRecords) HandoffOrder(context.Context, agent.SessionRef) (agent.SessionHandoffOrder, bool, error) {
	return agent.SessionHandoffOrder{}, false, errNoSessionRecords
}

func (noRecords) RecordsIn(context.Context, string) ([]agent.SessionMeta, error) {
	return nil, errNoSessionRecords
}

func (noRecords) RecordByRef(context.Context, agent.SessionRef) (agent.SessionMeta, bool, error) {
	return agent.SessionMeta{}, false, errNoSessionRecords
}

func (noRecords) RecordExchanges(context.Context, agent.SessionRef, int) ([]agent.QAExchange, error) {
	return nil, errNoSessionRecords
}

func (noRecords) ClearUnheld(context.Context, string, []agent.SessionRef) (int, error) {
	return 0, errNoSessionRecords
}

func (noRecords) TurnEnding(context.Context, agent.SessionRef) (agent.TurnEnding, bool, error) {
	return agent.TurnEnding{}, false, errNoSessionRecords
}

// Create starts a new session for a chat in the given directory, replacing any
// previously known session for that chat.
func (m *Manager) Create(ctx context.Context, chatID int64, dir string) (*Session, error) {
	m.mu.Lock()
	if s, ok := m.sessions[contract.ConversationIDFromInt64(chatID)]; ok {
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
	s, ok := m.sessions[contract.ConversationIDFromInt64(chatID)]
	if !ok {
		return nil
	}
	delete(m.sessions, contract.ConversationIDFromInt64(chatID))
	s.mu.Lock()
	s.detached = true
	s.mu.Unlock()
	m.detached[contract.ConversationIDFromInt64(chatID)] = s
	return nil
}

// Reattach returns the session for a chat in the given directory, reusing a
// detached idle session within the idle window, or creating a new one.
// SwitchSession switches the chat's live pi session to the given session file
// and refreshes the overlay session reference so it is counted active.
// withFreshClient asks the live agent of this chat for something it reads, and when that read gives up
// at its own short bound - the harness is there and answered nothing - it asks for a fresh one behind the
// same door and tries the read once more. The fact that licenses the retry is the core's own name for an
// unanswered read; which sentinel the concrete side wraps inside it stays that side's affair.
func (m *Manager) withFreshClient(ctx context.Context, chatID int64, ask func() error) error {
	conv := contract.ConversationIDFromInt64(chatID)
	err := ask()
	if err == nil || !errors.Is(err, agent.ErrReadUnanswered) {
		return err
	}
	// The measurement that licenses a replacement is this centre's, and the replacement itself is the
	// adapter's Revive: a fresh process in the same project directory, reporting to the same door.
	if reviveErr := m.harness.Revive(ctx, conv); reviveErr != nil {
		return reviveErr
	}
	return ask()
}

// SwitchSession switches the chat's live pi session to the given session file
// and refreshes the overlay session reference so it is counted active. If the
// live instance wedged (rpc timeout), it is killed and the switch is retried
// on a fresh instance.
func (m *Manager) SwitchSession(ctx context.Context, chatID int64, sessionPath string) error {
	if m.switchSession != nil {
		return m.switchSession(ctx, chatID, sessionPath)
	}
	err := m.withFreshClient(ctx, chatID, func() error {
		return m.agentSession.SetSession(ctx, contract.ConversationIDFromInt64(chatID), agent.SessionRef(sessionPath))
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
func (s *Session) sessionMatches(conv contract.ConversationID, dir string) bool {
	return s != nil && s.ConvID == conv && s.Dir == dir
}

// takeDetachedLocked promotes a detached session for chatID in dir to the
// active map when it is a valid resume candidate, removing it from the
// detached pool. It reports whether a reusable process was found; a detached
// process that does not match the chat+dir is dropped (stopping it) and false is
// returned so the caller falls back to spawning a fresh process. Callers must
// hold m.mu.
func (m *Manager) takeDetachedLocked(ctx context.Context, chatID int64, dir string) (*Session, bool) {
	conv := contract.ConversationIDFromInt64(chatID)
	s, ok := m.detached[conv]
	if !ok {
		return nil, false
	}
	if !s.sessionMatches(conv, dir) {
		m.removeLocked(ctx, s)
		return nil, false
	}
	delete(m.detached, conv)
	s.mu.Lock()
	s.detached = false
	s.mu.Unlock()
	m.sessions[conv] = s
	m.setDirOverlay(chatID, dir)
	return s, true
}

// onProcessExit retires a session whose pi process died. A detached session is
// dropped from the detached pool so later prompts spawn a fresh process
// instead of reusing the dead one; an in-flight draft is finalised so delivery
// does not hang. The death stays transparent — no error is surfaced to the user.
// onProcessExit retires a session whose pi process died, then - and only then - asks whether that process ended
// by a self-restart the reader asked for. The order matters: the wake-up it may drive opens a new session for
// this conversation, and that must not race the retirement of the dead one.
func (m *Manager) onProcessExit(s *Session) {
	m.retireExitedSession(s)
	s.mu.Lock()
	detached := s.detached
	s.mu.Unlock()
	if detached {
		// A detached process is a different shape of death: it surfaces as a run error, and nobody asked for
		// it. There is no self-restart wake-up owed for it.
		return
	}
	m.noteSelfRestartExit(s)
}

// retireExitedSession is the retirement itself: the questions of a dead process closed as refusals, the
// compaction clock stopped, and the state left in the shape the next reader message can use. See the comment
// on onProcessExit for why the self-restart reading belongs to the caller.
func (m *Manager) retireExitedSession(s *Session) {
	// The process that asked is gone, so every question it left open in this chat closes as a refusal:
	// a tap arriving later answers nothing, and no run stays paused on a dead process.
	m.CloseChatDialogs(s.ConvID)
	log.Printf("pibot: onProcessExit chat=%s detached=%v status=%q draft=%q", s.ConvID, s.detached, s.Status, s.draftID)
	// The process that said it was compacting is gone, so nothing is compacting: the clock that would
	// keep promising a compaction this process can no longer finish is stopped here, and the send the
	// death released finds no clock standing between it and the recovery path.
	s.clearCompactionClock()
	s.mu.Lock()
	detached := s.detached
	draftID := s.draftID
	status := s.Status
	s.mu.Unlock()
	if detached {
		m.mu.Lock()
		if m.detached[s.ConvID] == s {
			delete(m.detached, s.ConvID)
		}
		m.mu.Unlock()
		if draftID == "" {
			return
		}
		// A dead process surfaces as a run error: the ui answers the user with a
		// plain message instead of a half-finished stream.
		m.EmitRunError(s.ConvID, draftID, "Agent process exited unexpectedly", contract.TraceIDFrom(s.ctx))
		return
	}
	if draftID == "" {
		// Nothing to finalise, but a gone process cannot be left marked running: the mark is what every later
		// reader message collides with, because SendPrompt parks whatever it gets behind a run that no longer
		// exists. Measured in the live journal on 2026-11-03: onProcessExit chat=123456789 detached=false
		// status="running" draft="" at 16:58:36, and the readers own message parked at 16:58:56 - which is the
		// bridge the Master could no longer read.
		s.mu.Lock()
		if s.Status == "running" {
			s.Status = "idle"
			log.Printf("pibot: chat=%s was marked running with no draft when its process exited: the mark is cleared and the dead session is let go, so the next message reaches a live session", s.ConvID)
		}
		s.mu.Unlock()
		m.mu.Lock()
		if m.sessions[s.ConvID] == s {
			m.removeLocked(context.Background(), s)
		}
		m.mu.Unlock()
		return
	}
	if status != "running" {
		// No run in flight for this session is not the same thing as no draft. On 2026-11-14 19:27:54 the
		// session was idle and still carried draft="3" when its process exited, and this branch used to return
		// without touching either: the chat replayed that draft every 30 s for 4 min 3 s before a delivery
		// closed it, and the manager read the dead session twice more after the exit - two `pi rpc timeout`
		// lines, at 19:29:54 and 19:31:55, of about two minutes each, which is what held those two things
		// apart. A run that settled leaves a draft behind it (the notice ending put a successor draft in the
		// chat in the same second), and a process that is gone is the last chance anything has to end it.
		if draftID != "" {
			s.mu.Lock()
			s.draftID = ""
			alreadyEnded := s.endingPublishedFor == draftID
			s.mu.Unlock()
			// The statement is asked before the branch that decides whether an ending is published at all, because
			// decision 4 answers its second question for both halves: the agent side word travels in the line about a
			// draft whose ending had already reached the chat as surely as in the line about one the exit ends.
			stated := m.statedEndingForExit(s)
			if alreadyEnded {
				// The run of this draft published its ending with its words a moment before the process went.
				// A second, empty ending would be the last word the chat hears about that draft - which is what
				// cost the reader the answers of 13:26 and 13:29. The mark still comes off and the dead session
				// still goes; only the overwriting ending is withheld.
				log.Printf("pibot: chat=%s exited its process while idle with draft %q still on it: that draft's ending was already published when its run settled, so the mark comes off and the dead session is let go without a second ending - the words the run wrote are what the chat gets%s", s.ConvID, draftID, exitAnswerClause(stated, false))
			} else {
				log.Printf("pibot: chat=%s exited its process while idle with draft %q still on it: the draft mark comes off, its ending is published%s, and the dead session is let go so nothing reads it again", s.ConvID, draftID, exitAnswerClause(stated, true))
				m.EmitRunEnd(s.ConvID, draftID, "", "", exitPublishedEnding(stated), contract.TraceIDFrom(s.ctx))
			}
		}
		m.mu.Lock()
		if m.sessions[s.ConvID] == s {
			m.removeLocked(context.Background(), s)
		}
		m.mu.Unlock()
		return
	}
	// The pi process exited while the session was still marked running, so the run
	// never went through agent_end finalisation. Treat the exit as the run's end:
	// clear the stuck running state and publish the terminal run event so the
	// ui delivers the final answer and the session returns to idle.
	//
	// The dead session then leaves the chat's map, as the other two shapes of exit already send it.
	// Measured in the live journal on 2026-11-16 at 16:29:31 this branch published its ending
	// (`emit run_end chat=123456789 draft="3" text=""`) and left the session bound: the reader's own message
	// at 16:30:59, 1 min 28 s later, was carried to a process that had been gone for 88 s and the run record
	// the bridge had opened for it was closed by no ending, which is the record the drain counted as
	// "1 run(s) in flight" at 16:32:36. A session whose process the bridge has just recorded as exited is
	// not a host the next message can be sent to.
	s.mu.Lock()
	s.Status = "idle"
	s.draftID = ""
	runningAlreadyEnded := s.endingPublishedFor == draftID
	s.mu.Unlock()
	stated := m.statedEndingForExit(s)
	if runningAlreadyEnded {
		log.Printf("pibot: chat=%s exited its process while running with draft %q still on it: that draft had already received its ending, so no empty ending is published over it; the session is let go all the same%s", s.ConvID, draftID, exitAnswerClause(stated, false))
	} else {
		log.Printf("pibot: chat=%s exited its process while running with draft %q still on it: its ending is published%s and the dead session is let go, so the next message reaches a session that exists", s.ConvID, draftID, exitAnswerClause(stated, true))
		m.EmitRunEnd(s.ConvID, draftID, "", "", exitPublishedEnding(stated), contract.TraceIDFrom(s.ctx))
	}
	// The ending this branch publishes carries no words, so any wake-up this conversation had claimed is put
	// back owed rather than spent on it (row 3.1 of restart-ends-the-host-and-stop-ends-the-bridge).
	m.settleSelfWake(s.ConvID, false)
	m.mu.Lock()
	if m.sessions[s.ConvID] == s {
		m.removeLocked(context.Background(), s)
	}
	m.mu.Unlock()
}

// statedEndingForExit asks the agent side what its own run reached before this centre answers that question
// out of the fact that a process is gone (decision 4 of design.md, and row 3.1 of
// run-ending-policy-belongs-to-the-extension). The reading is the port that already reads a record bounded
// tail - the same pair closingAskTheRecordOwes uses at manager.go:2977 - so no second copy of that reading
// appears on this side of the seam.
//
// The statement carries no draft id, because the bridge allocates those (decision 2), so what pairs it with
// the run the exit is closing is the moment: a statement is about that run only when it was stamped at or
// after the moment this centre raised the process that died, and a statement whose own stamp this side
// cannot read has no age and so is not about it either. The context is this centre own, not the dead
// sessions: the retirement is exactly the moment that context stops.
//
// An empty Kind does not mean nobody stated anything. A run that wrote its answer states no ending, and a
// name this binary has never heard travels as a skew in StatedKind (row 2.1 of the same change, and the
// answer row 2.3 wrote for the record read). Either way no name is invented here, and the last-resort closing
// keeps its shape until row 3.3 gives it an honest one.
func (m *Manager) statedEndingForExit(s *Session) agent.RunEndingStatement {
	var none agent.RunEndingStatement
	chatID, ok := s.ConvID.Int64()
	if !ok {
		return none
	}
	path := m.LastSession(chatID)
	if path == "" {
		return none
	}
	st, held, err := m.recordReading().EndingStatement(context.Background(), agent.SessionRef(path))
	if err != nil || !held || !st.Stated {
		return none
	}
	if st.AtMs == 0 {
		return none
	}
	s.mu.Lock()
	raised := s.hostStartedAt
	s.mu.Unlock()
	if !raised.IsZero() && st.AtMs < raised.UnixMilli() {
		return none
	}
	return st
}

// exitAnswerClause names, in the journal line of an exit, which of the three answers decision 4 of design.md
// worked through: this bridge had already published the ending of that draft, a statement of the agent side
// covers the run, or nobody stated anything and the bridge is answering without the agent word. The wording
// also differs for the two things an answer can do - leave an ending alone, or publish one - so a line read
// after the fact says both what the exit did and what it based it on (row 3.3 of
// run-ending-policy-belongs-to-the-extension). Three answers, one sentence each, is what lets a live reading
// tell them apart without re-measuring a run whose process is gone.
func exitAnswerClause(st agent.RunEndingStatement, published bool) string {
	if st.Kind != "" {
		if published {
			return fmt.Sprintf(", carrying the kind the agent side stated, %q", st.Kind)
		}
		return fmt.Sprintf("; the agent side stated how that run ended, %q", st.Kind)
	}
	if st.Stated {
		if st.StatedKind != "" {
			if published {
				return fmt.Sprintf(", and the agent side wrote about its run in words this machine does not own, %q", st.StatedKind)
			}
			return fmt.Sprintf("; the agent side wrote about that run in words this machine does not own, %q", st.StatedKind)
		}
		if published {
			return ", and the agent side wrote about its run and named no ending, which is its own word for an answer written"
		}
		return "; the agent side wrote about that run and named no ending"
	}
	if published {
		return ", and the agent side left no statement about how its run ended"
	}
	return "; the agent side left no statement about how that run ended"
}

// exitPublishedEnding names the ending an exit publishes for a draft its process left open: the kind the
// agent side stated for its own run, and when nobody stated anything, the name decision 5 of design.md
// introduces - the closing of a run this bridge can no longer ask. It travels as the cause the event sends,
// which is what lets the interface read one decision made in one place instead of measuring the same ending
// again from an empty field: that empty shape, stop="" kind="", is what the journal carried at 2026-11-14
// 19:27:54 and again at 2026-11-17 13:26:06.
//
// A statement that names no ending this machine owns is left nameless here on purpose. The agent did make a
// statement, so this is not the absence decision 5 names, and inventing a kind the agent refused to name is
// the mistake the whole change exists to stop - row 2.3 wrote the same answer for the record read.
func exitPublishedEnding(st agent.RunEndingStatement) string {
	if st.Kind != "" {
		return st.Kind
	}
	if !st.Stated {
		return contract.RunEndingUndeclaredDeath
	}
	return ""
}

// Reattach puts a conversation onto a session of the directory it names, which is what a restart, a new
// project directory and the reader opening a session from a project's session list all ask for. The
// directory the chat works in follows that session: every answer reading the chat's project - the file
// listing, the status, the status line - reads this record, so a chat whose session was raised in another
// project has to carry that project here as well. Measured 2026-12-07 in the daemon journal, when a session
// of another project was opened and the file command went on listing the project the reader had left.
func (m *Manager) Reattach(ctx context.Context, chatID int64, dir string) (*Session, error) {
	m.mu.Lock()
	if s, ok := m.sessions[contract.ConversationIDFromInt64(chatID)]; ok {
		if s.Dir == dir {
			m.setDirOverlay(chatID, dir)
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
	if err == nil {
		m.setDirOverlay(chatID, dir)
	}
	m.mu.Unlock()
	if err != nil {
		return nil, err
	}
	m.captureSession(ctx, chatID)
	return s, nil
}

func (m *Manager) startLocked(ctx context.Context, chatID int64, dir string) (*Session, error) {
	log.Printf("pibot: startLocked chat=%d dir=%q", chatID, dir)
	// The agent the raise starts is bound to the context it is handed - the adapter puts it into
	// exec.CommandContext (internal/agent/pi/client.go:281) - so the context handed here is the life of that
	// process. It cannot be the opener's: measured live on 2026-11-16 at 20:19:09, a self-restart wake-up
	// opened its session on a helper context the drive cancelled as soon as the session was open, and the
	// process raised through it died three seconds later with nothing delivered
	// ("emit run_end chat=123456789 draft=3 text=""), the same shape the journal had carried at 16:29:31 and
	// 16:58:36. The session therefore lives on its own context, detached from that cancellation and carrying
	// what the opener carried; ending it is endSessionLocked's act, and no other.
	life, endLife := context.WithCancel(detachContext(ctx))
	s := &Session{ConvID: contract.ConversationIDFromInt64(chatID), Dir: dir, Status: "idle", Manager: m, ctx: life, ctxCancel: endLife}
	// The session's own subscription is opened before the agent is raised: a live agent starts
	// reporting from the moment it is raised, and a notice that arrives before anyone is listening is
	// a notice nobody can recover. The address filter in drainAgentBus stays until this step's door
	// replaces the broadcast it filters.
	s.agentCh = make(chan AgentEvent, 32)
	m.agentBus.Subscribe(s.agentCh)
	s.unsub = func() { m.agentBus.Unsubscribe(s.agentCh) }
	go func() {
		s.drainAgentBus(s.agentCh)
	}()
	// The raising, the probe that says the raised process answers, the reading of its events and the
	// reporting of its death are all the concrete agent side's now: this centre hands it the door the
	// notices come back through and the host its questions are answered by. Row 16.2 of
	// layered-module-architecture, under Decision 16.
	// The moment of the raising is recorded a hand's breadth before the raising: an ask the agent of this process
	// arms can only belong to the process that is alive now, and the exit reading needs a moment to compare the
	// ask against (selfRestartAskAtExit). A stamp a little earlier than the real spawn can only ever accept an ask
	// armed in the instants before the child began, and no ask is armed into a process that has not been started.
	s.mu.Lock()
	s.hostStartedAt = time.Now()
	s.mu.Unlock()
	if err := m.harness.Raise(life, s.ConvID, dir, noticeDoor{m: m, s: s}, chatDialogHost{m: m, convID: s.ConvID}); err != nil {
		// Nothing was raised, so nothing is left to keep this context alive for.
		endLife()
		s.unsub()
		s.unsub = nil
		return nil, err
	}
	s.live = true
	m.sessions[contract.ConversationIDFromInt64(chatID)] = s
	return s, nil
}

func (m *Manager) removeLocked(ctx context.Context, s *Session) {
	m.endSessionLocked(ctx, s)
	delete(m.sessions, s.ConvID)
}

// endSessionLocked drops one session's subscriptions and ends the pi process it holds, whichever
// pool the session was in. Ending the process means the group the adapter gave it: what a child
// agent started is the adapter's to close (internal/agent/pi/client.go:101-110), and a process left
// running here is a process systemd will find in the unit's control group.
func (m *Manager) endSessionLocked(ctx context.Context, s *Session) {
	if s.unsub != nil {
		s.unsub()
		s.unsub = nil
	}
	// Ending the process is the adapter's Release of this conversation's live agent: what a child agent
	// started is the adapter's to close (internal/agent/pi/client.go:101-110), and a process left
	// running here is a process systemd will find in the unit's control group.
	_ = m.harness.Release(ctx, s.ConvID)
	// The process is the adapter's to close and it was closed above; ending the session's own context here
	// is the backstop for anything this centre still holds on it, and it is where a session's life ends.
	if s.ctxCancel != nil {
		s.ctxCancel()
		s.ctxCancel = nil
	}
	s.live = false
}

// Get returns the session for a chat without creating it.
func (m *Manager) Get(chatID int64) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[contract.ConversationIDFromInt64(chatID)]
	if !ok {
		return nil, nil
	}
	return s, nil
}

func (m *Manager) Close(ctx context.Context, chatID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[contract.ConversationIDFromInt64(chatID)]
	if !ok {
		return nil
	}
	m.removeLocked(ctx, s)
	return nil
}

// CloseAll ends every pi process this manager holds, in either pool: the chats it routes now and
// the chats it detached between runs. A chat left in the detached pool with its process alive is
// exactly what the live journal reported as a left-over process in the unit's control group - row
// 13.5 of layered-module-architecture, measured on 2026-11-04 at 13:11:37, 13:17:28, 17:17:57 and
// 17:28:54, each stop carrying "Killing process ... (ripwire)" and the same for duckdu, sh and node.
func (m *Manager) CloseAll(ctx context.Context) {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Whatever a queue holds is lost with this process, so it is written out before the sessions go.
	m.nameQueuedPrompts()
	for _, s := range m.sessions {
		m.removeLocked(ctx, s)
	}
	m.sessions = map[contract.ConversationID]*Session{}
	for _, s := range m.detached {
		s.mu.Lock()
		s.detached = false
		s.mu.Unlock()
		m.endSessionLocked(ctx, s)
	}
	m.detached = map[contract.ConversationID]*Session{}
}

func (m *Manager) SetDir(ctx context.Context, chatID int64, dir string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[contract.ConversationIDFromInt64(chatID)]
	if !ok {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Dir = dir
	m.setDirOverlay(chatID, dir)
	return nil
}

// sendPrompt puts a prompt in front of this conversation's live agent through the run driver, and when
// the send is released by an agent that can answer nothing more, has the launcher bring a fresh process
// in the same project directory and sends once more. A wait that ends for any other reason — the
// caller's own deadline, or a compaction the agent is still working through — leaves the agent alone. The
// caller must hold the session lock.
func (m *Manager) sendPrompt(ctx context.Context, s *Session, prompt agent.Prompt) (*sendAnswer, error) {
	if !s.live {
		return nil, errors.New("no live agent answers this conversation")
	}
	res, err := m.runner.PromptRun(ctx, s.ConvID, prompt)
	if err == nil && res.Refusal == agent.RefusalNone {
		return answerOf(res), nil
	}
	// An agent is replaced only for a cause that says it will answer nothing more, and the port names all
	// three: the harness is gone, the harness was stopped, the long wait gave up at the backstop this side
	// wrote down. Any other ending is not
	// the agent failing — and this is the reading that cost a chat its evening: the prompt response is
	// written when preflight ends, the preflight was an automatic context compaction, the flat 120s
	// ceiling fired, the bridge called the client wedged and replaced it, and a compaction that was cut
	// appends nothing, so the fresh process began the same summarization again. Measured in chat
	// 123456789: five ReportContextCompacted reports, no answer behind any of them, four full summarizations
	// thrown away.
	switch res.Refusal {
	case agent.RefusalHarnessGone, agent.RefusalHarnessStopped, agent.RefusalGaveUpWaiting:
		// One of the three facts about the harness, named by the side that measured the wait.
	default:
		return answerOf(res), err
	}
	// A compaction the agent announced outranks all three causes above. The process is alive and said so
	// out loud, so the story above applies to it rather than being re-told: even a send released by a
	// death or by the backstop is not evidence about an agent that is inside a summarization, and
	// replacing it would cost the same summarization all over again. The death itself is not lost here —
	// releasePending wakes this sender before the exit notice is read, so the manager's own death
	// handling is already under way while this line declines to add a second recovery on top of it.
	if s.compactingLocked() {
		log.Printf("pibot: the prompt send in %s was released (%v) while the agent reports a compaction in flight; the agent is left alone", s.Dir, err)
		return answerOf(res), err
	}
	log.Printf("pibot: the prompt send in %s was released by an agent that answers no more (%v); raising a fresh one", s.Dir, err)
	if reviveErr := m.harness.Revive(ctx, s.ConvID); reviveErr != nil {
		return nil, reviveErr
	}
	res, err = m.runner.PromptRun(ctx, s.ConvID, prompt)
	return answerOf(res), err
}

func (m *Manager) SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []agent.Image, attachments []string) error {
	// Row 2.1 of work-resumes-on-the-readers-word: the reader's own words are met with the row that is next in his
	// project, so a run his message opens starts from the work rather than from a re-reading of it. The carry is
	// read now, at the moment the prompt leaves, and it stands in front of his sentence rather than replacing it.
	return m.sendPromptPath(ctx, chatID, dir, m.readerPrompt(m.carryWork(chatID, text), images, attachments, false))
}

// sendPromptPath is one prompt's road through this centre, whichever side of the conversation it came
// from: the reader's own words, the ask for an answer the run did not write, the notice about a cut turn.
// The prompt arrives with its purpose, and nothing here reads or writes a sentence: what a prompt is
// parked with, what joins a run in flight, and what is sent are all one shape, so a notice that waits in
// the queue keeps the reason it was sent for instead of a wording chosen at the moment it was written
// down. (Row 16.5: the sentence the agent hears is composed by the side that speaks the agent's language,
// at the moment the prompt leaves.)
func (m *Manager) sendPromptPath(ctx context.Context, chatID int64, dir string, p agent.Prompt) error {
	s, err := m.GetSession(ctx, chatID, dir)
	if err != nil {
		return err
	}
	// The bound and the correlation id are the centre's, not the sender's: a prompt that stated neither
	// still waits as long as this centre waits, and still travels with the id of the update that produced it.
	if p.Patience == 0 {
		p.Patience = time.Duration(m.agentWaitBound())
	}
	if p.Trace == "" {
		p.Trace = contract.TraceIDFrom(ctx)
	}
	// Row 12.13: a message the reader sent is a new run, and a held ending does not get to hold the
	// reader message behind it. The held run closes with the fallback its ask failed to replace, and the
	// reader message then travels as the run it is.
	if held := s.takeHeldEnd(); held != nil {
		log.Printf("pibot: reader prompt closes the run held for its closing ask chat=%d", chatID)
		s.finalizeRun(held)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Status == "running" {
		// A run of this chat is going, so the reader's words go to that run (rows 2.2-2.3 of
		// reader-text-steers-the-run): the agent queues them and reads them at the boundary of its own turn,
		// which is the whole promise of the change - a measured 22-minute run no longer holds a reader's
		// sentence behind itself. The park below stays what it always was: the fallback for a text the agent
		// did not take into the run, and for a command, which pi does not allow under steering at all
		// (docs/rpc-commands.md:48, and steerableText keeps that rule in the centre).
		if s.steerPromptLocked(ctx, chatID, p) {
			return nil
		}
		// The reader spoke, and it is his speaking - not the door his text took - that restarts the chain of
		// closing asks (openspec/changes/the-call-as-text-ending-is-named-and-asked, D2).
		// Park the prompt for retry after the run completes, keeping the delivery
		// correlation id it was parked with so the eventual handoff stays
		// traceable to the Telegram update that produced it.
		s.readerSpokeLocked()
		s.queue.Park(p)
		s.promptArrival = ArrivalWaiting
		Trace(ctx, chatID, "park", p.Text)
		return nil
	}
	s.Status = "running"
	// The reader's message starts this run, so it neither joined a run in flight nor waits for one: there
	// is nothing for an interface to say about it beyond the run itself (row 3.2 shows nothing in this case).
	s.promptArrival = ArrivalNone
	s.textBuf.Reset()
	// A prompt the reader sent is a new run, and a new run gets its own one closing ask (row 12.6).
	s.readerSpokeLocked()
	s.heldEnd = nil
	// Row 12.7: the agent of a session whose run a restart cut is told its process was restarted, because
	// pi does not keep the cut turn in the record a reopened session reads. The notice is carried once,
	// and a message the agent has to read as a command cannot carry it - that notice stays owed. Whether
	// this agent could carry it is the concrete side's answer (live.go frame), and it comes back on the
	// send rather than being decided here by rewriting the text.
	// Row 12.7: the notice of a run a restart cut rides in front of the reader's next words. It is taken
	// for a reader prompt only: a prompt that IS a notice does not carry another notice, and the owed one
	// stays owed until a reader's words take it.
	carryNotice := ""
	if p.Purpose == agent.PurposeReader {
		carryNotice = m.takeRestartNotice(chatID)
	}
	if carryNotice != "" {
		p.CarryCutRunNotice = true
	}
	send := m.sendPrompt
	if m.sendPromptFn != nil {
		send = m.sendPromptFn
	}
	resp, err := send(ctx, s, p)
	if carryNotice != "" {
		if resp != nil && resp.Carried {
			log.Printf("pibot: restart notice carried to chat=%d: %s", chatID, carryNotice)
		} else {
			m.noteCutRunLocked(chatID, carryNotice)
		}
	}
	// A prompt the agent announced it is compacting around is already inside that pi process: the command
	// was written to a live one which took it and went on to summarize before its preflight. Parking such
	// a prompt to be drained after the next run would deliver the same reader message twice - once from
	// that run, once from the queue - and the requirement this bridge runs under («Do not re-queue prompts
	// in flight at death») forbids exactly that duplicate. The run mark stays raised, because a run really
	// is open, and its answer arrives over the event stream the way it would have if the preflight response
	// had reached this sender in time.
	if err != nil && s.compactingLocked() {
		log.Printf("pibot: chat %d: the wait for the prompt ended inside a compaction the agent reported; the prompt stays with pi and is not re-queued", chatID)
		return nil
	}
	// On any send failure, queue the prompt for retry instead of returning an
	// error. A queued message is drained in order after the next run completes
	// (see finish), so a transient failure recovers on the next turn.
	if err != nil || resp == nil || !resp.Success {
		s.queue.Park(p)
		s.promptArrival = ArrivalWaiting
		s.Status = "idle"
		return nil
	}
	// The agent's own word for what it did with the prompt. When it says it handled the prompt itself — a command
	// the reader installed, or a prompt an extension consumed — no run opened, so no terminal event is coming to
	// clear the mark this function raised a few lines above. Left standing, that mark is a chat that answers
	// nobody: every later message parks behind a run that never existed, and /status keeps saying "running" while
	// pi has been idle. the Handled answer in internal/agent/pi/live.go and docs/rpc.md:67 carry the rule and the measurement.
	//
	// The mark this bridge raised is the only one it takes back. If the status moved on while the send was in
	// flight — a question waiting on the reader, an ending held for its closing ask — that state is not this
	// prompt's to end, and a queue held by it stays held.
	if resp.Handled() {
		if s.Status == "running" {
			s.Status = "idle"
			log.Printf("pibot: chat %d: the agent handled %q itself (disposition=handled), so no run opened and the running mark the bridge raised comes down",
				chatID, firstLineOf(p.Text, 80))
			// The chat is free again, so its queue gets the next prompt - the same handoff the end of a run does.
			s.drainQueueLocked()
		}
		return nil
	}
	return nil
}

// SetLiveAgent takes the bundle of capabilities the wiring built for the live agents of this process,
// and stands behind it with the seven ports this centre answers. The centre never names the side that
// implements them: the value arrives as agent.LiveAgentPorts, which is what row 16.5's gate is about and
// what row 16.10 hands by construction rather than by a call.
func (m *Manager) SetLiveAgent(live agent.LiveAgentPorts) {
	if live == nil {
		return
	}
	m.harness = live
	m.runner = live
	m.agentSession = live
	m.figures = live
	m.commander = live
	m.parked = live
	m.answering = live
	// The reasoning-level choice is a capability a harness may not hold, so it is bound by assertion
	// and left unbound when the value behind the bundle does not carry it.
	m.levels = nil
	if l, ok := live.(agent.ThinkingLevels); ok {
		m.levels = l
	}
}

// LastDir returns the project directory currently bound to a chat from the
// persisted overlay (registered project or last working directory).
func (m *Manager) LastDir(chatID int64) string {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if st := m.bindings.Get(chatID); st != nil {
		return st.BoundDir()
	}
	return ""
}

// LastSession returns the last session file path captured for a chat.
func (m *Manager) LastSession(chatID int64) string {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if st := m.bindings.Get(chatID); st != nil {
		return st.BoundSession()
	}
	return ""
}

// SessionName returns the session name for a chat: the text of the session's
// first user message, shortened to 40 symbols and marked with an ellipsis when
// it had to be shortened. It returns an empty string when there is no session or
// no first message.
func (m *Manager) SessionName(chatID int64) string {
	m.stateMu.Lock()
	st := m.bindings.Get(chatID)
	sessionPath := ""
	if st != nil {
		sessionPath = st.BoundSession()
	}
	m.stateMu.Unlock()
	if sessionPath == "" {
		return ""
	}
	record, held, err := m.recordReading().RecordByRef(context.Background(), agent.SessionRef(sessionPath))
	if err != nil || !held {
		return ""
	}
	// Row 13.4: a session the agent named is named by that name, and the first message is what an unnamed one
	// is labelled by. This reader was returning the first message whatever the record said, so a name the agent
	// gave was invisible in every surface this feeds - while the keyboard label (sessionLabel in the bridge)
	// already preferred the name. The two readers now follow the same rule. Red measured first: the test held
	// "restart screen work" against the value this returned, which was "restart the screen work".
	if record.Name != "" {
		return TruncateContent(record.Name, 40, "…")
	}
	return TruncateContent(record.FirstPrompt, 40, "…")
}

// SetRegistered binds a project directory to a chat, persisting it as part of
// the overlay that is merged with the pi session store at startup. An empty dir
// clears the binding (disconnect).
func (m *Manager) SetRegistered(chatID int64, dir string) error {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if dir == "" {
		m.bindings.Unbind(chatID)
	} else {
		m.bindings.Ensure(chatID).BindDir(dir)
	}
	m.persistLocked()
	return nil
}

// StatusLineEnabled returns whether the statusline is enabled for a chat.
// The default is true when no state is persisted yet.
func (m *Manager) StatusLineEnabled(chatID int64) bool {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if st := m.bindings.Get(chatID); st != nil {
		return st.IsEnabled()
	}
	return StatusLineDefaultEnabled
}

// StatusLineVisibility returns whether a statusline element should be visible
// for a chat. The default is true when no state is persisted yet.
func (m *Manager) StatusLineVisibility(chatID int64, element string) bool {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	st := m.bindings.Get(chatID)
	if st == nil {
		return StatusLineDefaultVisible
	}
	return st.Visible(StatusElement(element))
}

// StatusLinePosition returns the position ("header" or "footer") of a statusline
// element for a chat. The default is footer when no state is persisted yet.
func (m *Manager) StatusLinePosition(chatID int64, element string) string {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	st := m.bindings.Get(chatID)
	if st == nil {
		return string(StatusLineDefaultPosition)
	}
	return string(st.Position(StatusElement(element)))
}

// SetStatusLineVisibility sets the visibility of a statusline element for a chat,
// persisting the change as part of the overlay.
func (m *Manager) SetStatusLineVisibility(chatID int64, element string, visible bool) error {
	el, err := statusLineSetting(element)
	if err != nil {
		return err
	}
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	m.bindings.Ensure(chatID).SetVisible(el, visible)
	m.persistLocked()
	return nil
}

// SetStatusLinePosition sets the position of a statusline element for a chat,
// persisting the change as part of the overlay.
func (m *Manager) SetStatusLinePosition(chatID int64, element string, position string) error {
	pos, ok := ParseStatusPosition(position)
	if !ok {
		return fmt.Errorf("invalid statusline position: %s", position)
	}
	el, err := statusLineSetting(element)
	if err != nil {
		return err
	}
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	m.bindings.Ensure(chatID).SetPosition(el, pos)
	m.persistLocked()
	return nil
}

// SetStatusLineEnabled toggles the footer statusline for a chat, persisting the
// change as part of the overlay.
func (m *Manager) SetStatusLineEnabled(chatID int64, enabled bool) error {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	m.bindings.Ensure(chatID).SetEnabled(enabled)
	m.persistLocked()
	return nil
}

// CadenceMode returns how the stream of a run reaches a chat: every block as a message of its own, or
// the blocks gathered into 30-second windows. A chat that persisted nothing gets the default the centre
// states, not a guess made at this call site.
func (m *Manager) CadenceMode(chatID int64) Cadence {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if st := m.bindings.Get(chatID); st != nil {
		return st.DeliveryCadence()
	}
	return CadenceDefault
}

// SetCadenceMode stores the chat's delivery cadence, naming the value it was given rather than absorbing
// an unknown one into the default.
func (m *Manager) SetCadenceMode(chatID int64, mode string) error {
	cadence, ok := ParseCadence(mode)
	if !ok {
		return fmt.Errorf("unknown delivery cadence: %s", mode)
	}
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	m.bindings.Ensure(chatID).SetCadence(cadence)
	m.persistLocked()
	return nil
}

// SessionTokenStats answers how much this conversation's agent says it has spent. What the
// agent reported is read by the agent adapter as an agent.TokenStats value; this is the
// binding that hands the totals to the bridge in the shape it is served today.
func (m *Manager) SessionTokenStats(chatID int64) (int, int, int) {
	stats, ok := m.sessionStats(chatID)
	if !ok {
		return 0, 0, 0
	}
	return tokenTotalsOf(stats)
}

// sessionStats asks the chat's live agent what it reports about itself. The answer is the
// agent's value; a session with no live agent, or an agent that refused to answer, is reported
// to the caller as "nothing to say" rather than as a figure.
func (m *Manager) sessionStats(chatID int64) (agent.TokenStats, bool) {
	s, err := m.Get(chatID)
	if err != nil || s == nil || !s.live {
		return agent.TokenStats{}, false
	}
	stats, err := m.figures.Stats(s.ctx, s.ConvID)
	if err != nil {
		log.Printf("[stats] Stats chat=%d: %v", chatID, err)
		return agent.TokenStats{}, false
	}
	return stats, true
}

// tokenTotalsOf binds the agent's reported totals to what the bridge is served today, carrying
// nothing it did not report.
func tokenTotalsOf(stats agent.TokenStats) (int, int, int) {
	return int(stats.Input), int(stats.Output), int(stats.Total)
}

// contextUsageOf binds the agent's reported context estimate the same way. A zero stays a zero
// meaning "the agent did not report one"; that is agent.TokenStats' own reading of a zero
// context figure, and how to say it to a reader is the interface side's call.
func contextUsageOf(stats agent.TokenStats) (int, int, float64) {
	return stats.ContextUsed, stats.ContextWindow, stats.ContextPercent
}

func (m *Manager) SessionContextUsage(chatID int64) (int, int, float64) {
	stats, ok := m.sessionStats(chatID)
	if !ok {
		return 0, 0, 0
	}
	return contextUsageOf(stats)
}

// SessionModel answers which model this conversation's agent is answering with. The
// identifiers are read by the agent adapter as an agent.ModelRef value carrying pi's own
// provider and id; this is the binding that hands them to the bridge in the pair it is served
// today, and it composes nothing itself.
func (m *Manager) SessionModel(chatID int64) (string, string) {
	s, err := m.Get(chatID)
	if err != nil || s == nil {
		return "", ""
	}
	s.mu.Lock()
	ctx, live := s.ctx, s.live
	s.mu.Unlock()
	if !live || ctx == nil {
		return "", ""
	}
	ref, err := m.answering.AnsweringModel(ctx, s.ConvID)
	if err != nil {
		log.Printf("[state] SessionModel chat=%d: %v", chatID, err)
		return "", ""
	}
	return modelIdentifiersOf(ref)
}

// modelIdentifiersOf binds the agent's own model identifiers to the pair the bridge is served
// today. An agent that named no model stays nameless here rather than being given one.
func modelIdentifiersOf(ref agent.ModelRef) (string, string) {
	return ref.Provider, ref.ID
}

// Abort ends the turn this conversation is in. It is the emergency cut of CutRun wearing the face
// the centre's drain asks for: the same frames in the same order, and the same honesty about what
// came back. The name is the old port's, and the meaning is the new one — row 5 of
// `emergency-stop-for-runs` forbids asking the session's status first, because the session whose run
// stood still for 4 min 18.7 s on 2026-11-06 was labelled "idle" throughout.
//
// The session's running label is deliberately left alone. It is the run's own ending that clears it,
// through the settle the agent emits when the cut lands; forcing the label here would let a prompt
// queue into a session whose run never actually stopped — and a stopped-looking session that is still
// streaming is the last thing this bridge has been caught doing.
func (m *Manager) Abort(ctx context.Context, chatID int64) error {
	res := m.CutRun(ctx, chatID, "the daemon is ending this conversation's turn")
	switch res.Outcome {
	case CutAcknowledged, CutNothingInFlight:
		return nil
	default:
		// The drain is handed the adapter's own reason for a cut that did not land, and names it in
		// its own words. The interface hears the same outcome from CutRun when the reader asked for
		// the stop himself, so the two paths report one fact and not two dialects of it.
		return res.Err
	}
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
	if err := m.runner.Compact(ctx, s.ConvID, instruction); err != nil {
		s.Status = "idle"
		return err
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
	window := m.idle.Window()
	_, stillDetached := m.detached[s.ConvID]
	m.mu.Unlock()
	if !stillDetached {
		return
	}
	timer := time.NewTimer(window)
	defer timer.Stop()
	<-timer.C
	m.mu.Lock()
	delete(m.detached, s.ConvID)
	m.mu.Unlock()
	s.mu.Lock()
	s.detached = false
	s.mu.Unlock()
	if s.unsub != nil {
		s.unsub()
	}
	// The process this session stands on is the launcher's: this centre asked for it when the session
	// began, and asks for it back when the session leaves.
	_ = m.harness.Release(context.Background(), s.ConvID)
}

// The parked prompt is the centre's type now: manager.Prompt, carrying the delivery
// correlation id so the run it eventually becomes stays traceable to the Telegram
// update that delivered it. What used to be spelled queuedPrompt here is that one
// declaration, and this package holds no second copy of it.

type Session struct {
	ConvID  contract.ConversationID
	Dir     string
	Manager *Manager
	// live says this conversation has a live agent standing behind it, which the centre now
	// learns from its own raise rather than from a harness value it holds.
	live bool
	ctx  context.Context
	// ctxCancel ends the context above. The context a session lives on is its own, detached from the
	// cancellation of whoever opened it, and this is the centre's way to end it when the session itself ends.
	ctxCancel context.CancelFunc
	Status    string
	mu        sync.Mutex
	textBuf   strings.Builder
	// queue is the centre's record of prompts waiting for their turn. The session
	// still decides when a prompt is parked; the order it comes back in is the
	// centre's, and it is not a detail of how this slice happens to be appended.
	queue PromptQueue
	// promptArrival is what became of the last reader text this centre was handed while a run of this
	// chat was going: it joined that run, or it waits in the queue above. It is a fact, not a sentence -
	// the interface words it (rows 3.1-3.2) - and it is cleared when the run in flight closes.
	promptArrival PromptArrival
	// promptArrivalAt is the moment that text was put in front of the run. It is kept only to be compared
	// with the turn that read it, which is the wait the reader cannot see from the chat (row 1.2 of
	// reader-text-joins-the-run-at-the-nearest-boundary); the record of the wait clears it, so one text is
	// counted once however many turns the run opens after it.
	promptArrivalAt time.Time
	unsub           func()
	detached        bool
	draftID         string
	// endingPublishedFor names the draft whose terminal event this bridge has already published for this
	// conversation - the ending of a settled run, or the error of a failed one. A process exit that finds the
	// draft mark still on the session asks this before publishing an ending of its own. Measured live on
	// 2026-11-17: at 13:26:05 the settled run published its ending carrying 2410 runes of answer, and at 13:26:06
	// the exit published a second ending for the same draft with no words at all
	// (`emit run_end chat=123456789 draft="3" text=""`), after which the centre closed that draft
	// "refused" ("bot: draft closed chat 123456789: "32" -> "33" outcome=refused blocks=5", 13:35:23) - an answer
	// the reader never saw. The draft mark comes off when an ending is *delivered*, not when it is published, so
	// the exit used to race the delivery of its own ending. A draft that received no ending at all is the other
	// case and still gets one from the exit: that is the shape measured on 2026-11-14, when such a draft replayed
	// every 30 s for 4 min 3 s.
	endingPublishedFor string
	promptText         string
	// agentCh is the session's subscription channel on the manager agent bus;
	// the dispatcher goroutine below drains it into the session handlers.
	agentCh chan AgentEvent

	// chromeRefused counts the terminal-chrome refusals per method, so the refusal row 4.11 requires the
	// daemon to state stays a decision it named instead of becoming one line per request.
	chromeRefused map[string]int
	// The four facts below are this session's account of the run in flight, counted from the notices it
	// received — and they are decisions, not readings: whether the reasoning of this run reached a reader,
	// and with which words to finalise the answer, are asked about at the run's end by the side that owes
	// the reader an outcome. A new run starts a new account (see startStream).
	runThoughtLive bool
	runAnswerLive  bool
	runLiveAnswer  string
	runToolCount   int

	// growthAt is the moment the last growth of an open thought crossed to the output bus, and
	// growthText the text that crossed with it. Together they are the pace the centre keeps on the
	// growth: a crossing faster than the transport's pace, or one whose text did not change, is held
	// rather than fed to the hub per delta (the reader's request of 2026-12-08 asked for the growth to
	// arrive fast, not for every fragment of it to become a draft edit). Guarded by mu, and cleared
	// with the run in flight by startStream.
	growthAt   time.Time
	growthText string

	// heldEnd is the ending of a run that left the reader no answer text, held open while the agent is
	// asked for the answer it did not write (row 12.6). pi own reference says a run's follow-up work can
	// still follow agent_end, so the ending is not final until the continuation had an ending of its own
	// or pi said it will continue no further.
	heldEnd *heldRunEnd
	// closingAskUsed counts the closing asks this prompt-driven run has already made: one per run, so an
	// ask that brought nothing cannot start another round of asking.
	closingAskUsed int
	// closingAskGrace is how long a held ending outlives an agent_settled while it waits for the
	// continuation the closing ask produced (row 12.13). Zero means closingAskGraceDefault.
	closingAskGrace time.Duration
	// askGraceTimer is the armed closing-ask deadline while an ending is held (guarded by mu).
	askGraceTimer *time.Timer
	// askCloser is the door this session asks the agent through, and a test may stand in for it because
	// the ask is the point of the run, not a detail of which pipe it travels down. What it is handed is the
	// ending that owed the answer, not a sentence: which words that ending is asked in belongs to the side
	// that speaks the agent's language (row 16.5).
	askCloser func(ctx context.Context, ending agent.Ending) error

	// compactionStarted is when the agent said it began narrowing its context and has not yet said how
	// it ended; zero means no compaction is known to be in flight. compactionTimer is the armed repeat
	// that tells the reader the wait is still a wait. Both are guarded by mu, and handleReportEvent is
	// the only place either is written from an event: the clock is the agent's, kept here because only
	// the bridge is still around to be asked what it is waiting for.
	compactionStarted time.Time
	compactionTimer   *time.Timer
	// compactionRound is the identity of the currently armed look; see compactionRound.
	compactionRound  *compactionRound
	compactionRounds int
	// selfRestartActedAt is the moment of the accepted self-restart ask this session has already answered by
	// ending the process it owns (endHostForSelfRestartAsk). One ask ends one host: pi's own signal handlers say
	// a repeated signal forces the exit, so a later ending carrying the same ask must do nothing. Guarded by mu.
	selfRestartActedAt time.Time
	// hostStartedAt is the moment this centre raised the process that serves this conversation, and it is the
	// fact that says which host an accepted self-restart ask belongs to (selfRestartAskAtExit). Zero means the
	// centre never raised it - a session rebuilt around a process this bridge did not start - and there the
	// marker's own window stays the whole of the bound. Guarded by mu.
	hostStartedAt time.Time
	// selfRestartWokenAt is the stamp of the self-restart ask this conversation's exit has already been answered
	// for (noteSelfRestartExit). One accepted ask ends one host and wakes one run, and a death noticed twice -
	// through the retirement path and through a request released with ErrProcessGone - must speak and drive once.
	// The stamp comes from the marker, so a later ask armed afresh carries a different one and is answered on its
	// own. Guarded by mu.
	selfRestartWokenAt time.Time
}

// drainAgentBus reads the notices one live agent produced until the harness stops handing them out, and writes
// no journal record of its own: the record for a signal belongs to handleNotice below, the one place that knows
// what the signal did. Writing one here as well is how every signal came to fill two lines, one of them with an
// empty kind= that read as a field the adapter never fills.
//
// The `ev.Session != s` line is an address check, and it is here because the agent bus is a broadcast: every
// session subscribes to the one hub, so every session is handed every session's events. Read them all and each
// chat opens a run on another chat's agent words — a run_start on a draft its own agent never earned. Measured
// by TestOneChatsAgentWorkIsNotReadAsAnotherChatsRun, and invisible until now only because the daemon the Master
// runs holds one conversation: with a second chat, or with one session sitting in the detached pool while another
// chat works, the fan-out speaks.
//
// It is stated as a filter rather than routed properly because routing is the thing row 16.2 of
// layered-module-architecture moves: once the door a live agent speaks through is agent.RunNotices, the
// conversation is a parameter of the call and there is no notice on this bus for a session to misread. Until that
// row lands, the address that already rides on the notice is used rather than ignored.
func (s *Session) drainAgentBus(events <-chan AgentEvent) {
	for ev := range events {
		if ev.Session != nil && ev.Session != s {
			continue
		}
		s.handleNotice(ev.Notice)
	}
}

// handleNotice is the one place this package learns what a live agent said about its work, and the one
// place that writes the journal record of it: the record for a signal belongs to the side that knows what
// the signal did for the run.
func (s *Session) handleNotice(n agent.Notice) {
	if worthJournalingNotice(n) {
		log.Printf("pibot: agent notice chat=%s kind=%s%s", s.ConvID, n.Kind, noticeJournalDetail(n))
	}
	switch n.Kind {
	case agent.NoticeTurnBegins:
		s.recordReaderWait()
	case agent.NoticeBegins:
		s.mu.Lock()
		s.Status = "running"
		held := s.heldEnd != nil
		draftID := s.draftID
		s.mu.Unlock()
		if held {
			// Row 12.13: the agent resumed because of the closing ask, not because the reader asked for
			// another run. The run the reader is watching stays the run it is watching: the same draft, no
			// second run_start, and the answer this continuation writes closes the draft its blocks already
			// travelled on. Opening a fresh draft here would leave the held run open in the ledger with a
			// run_start nothing ever closes.
			log.Printf("pibot: agent resumed the held run chat=%s draft=%q", s.ConvID, draftID)
			break
		}
		s.startStream()
	case agent.NoticeToolBegins:
		s.onToolBegins(n.Block)
	case agent.NoticeToolEnds:
		s.onToolEnds(n.Block)
	case agent.NoticeThoughtGrows:
		s.applyThoughtGrowth(n.Block)
	case agent.NoticeWords:
		s.applyWords(n.Block)
	case agent.NoticeEnds:
		s.finish(n.Ending)
		// The order a run placed for its own next session is acted on after the run ending is finished, and on a
		// goroutine of its own: the act ends this conversation host, so it must not run inside the handler of a
		// notice the process being ended is still sending (row 4.2 of bridge-doors-and-session-handoff).
		if s.Manager != nil {
			if chatID, ok := s.ConvID.Int64(); ok {
				go s.Manager.driveSessionHandoff(chatID)
			}
		}
	case agent.NoticeSettled:
		// An ending held for a closing ask is not final just because pi settled. Measured on this daemon on
		// 2026-11-03 at 22:31:55: agent_end and agent_settled arrived in the same second, and the
		// continuation that the same closing ask produced opened thirteen seconds later — closing on the
		// settle gave the reader the outcome line before the ask it was promised had reached the session
		// (row 12.13). The hold gets its bounded deadline instead, and when that passes with nothing the
		// agent produced, the run closes the way it always did - with the interface outcome line.
		if !s.deferHeldEndToAskDeadline() {
			s.closeHeldEnd()
		}
		s.mu.Lock()
		if s.Status == "running" {
			s.Status = "idle"
		}
		s.mu.Unlock()
		if s.Manager != nil {
			s.Manager.OnSessionSettled(s)
		}
	case agent.NoticeShown:
		s.applyShown(n.Block)
	case agent.NoticeUncarryable:
		// The refusal of a thing this interface cannot carry is stated by noteChromeRefusal below, which
		// counts them: the agent side asked, this side says what it could not do, and the number rides the
		// line so the journal shows a decision rather than a flood.
		s.noteChromeRefusal(n.AskedFor)
	case agent.NoticeReport:
		s.applyReport(n.Block)
	case agent.NoticeFileSend:
		// The ask the agent's session wrote for one file to be delivered travels to the chat that raised
		// that session and to no other (row 3.1 of agent-sends-a-file-to-the-chat): the centre reports it
		// on the output bus, and the interface delivers the file under the guards it holds for its own
		// sends. The centre carries the ask and claims nothing about the file - whether it stands, fits
		// the transport and may leave the project is measured at the delivery.
		if s.Manager != nil && n.FileAsk != nil {
			s.Manager.EmitFileSend(s.ConvID, *n.FileAsk)
		}
	case agent.NoticeExited:
		// A process that stopped reaches this centre through the harness's own exit callback today, and row
		// 16.2 of layered-module-architecture moves that door to this one — which is why the fact is written
		// down here rather than left for a reader to wonder whether the exit was forgotten.
		if s.Manager != nil {
			s.Manager.onProcessExit(s)
		}
	}
}

// applyShown carries a one-way show request from the agent side into the content a reader is told about,
// which is what row 4.11 asked for: a plugin that says something is not a plugin whose reader is told
// nothing. A chat with a run in flight carries the record on that run's draft; a chat with none gets a
// report of its own. A restated status line is not carried twice, and that remembering sits with the side
// that reads the agent that restated it.
func (s *Session) applyShown(block *contract.Block) {
	if block == nil {
		return
	}
	if !s.emitBlock(block) {
		s.carryAsItsOwnReport(block)
	}
}

// chromeRefusalReportEvery bounds how often a refused terminal chrome is named after its first refusal.
// Measured on this daemon 2026-11-04: a loaded pi package asks for a widget roughly three times a second
// whether or not a run is in flight, which came to 27 784 refusal lines by 07:42 on 2026-11-04 and 68 149
// on 2026-11-03, against a user journal holding 3.8G. Row 4.11 requires the refusal to be stated and not
// swallowed; stating it once per request turned the decision into the noise that hides the journal the
// Master reads.
const chromeRefusalReportEvery = 100

// noteChromeRefusal states the refusal in the daemon own log and keeps it readable: the first refusal of a
// method is named on its own, and every chromeRefusalReportEvery requests after it the refusal is named
// again carrying how many requests it has refused so far. A reader of the journal sees both that the daemon
// decided and how much it decided against.
func (s *Session) noteChromeRefusal(method string) {
	s.mu.Lock()
	if s.chromeRefused == nil {
		s.chromeRefused = map[string]int{}
	}
	s.chromeRefused[method]++
	count := s.chromeRefused[method]
	s.mu.Unlock()
	if count == 1 || count%chromeRefusalReportEvery == 0 {
		log.Printf("pibot: chat %s: the agent asked for terminal chrome this transport cannot carry: method=%s refusals=%d", s.ConvID, method, count)
	}
}

// handleReportEvent converts a pi CLI mid-run status event into a manager-domain
// contract.BlockReport and emits it through the output bus.
//
// The two ends of a compaction pass through here, and this is the one place the session's compaction
// clock is written from an event: the start report arms the clock, the end report stops it and carries
// the interval the clock measured. The clock is armed before the start report is delivered so that a
// send released a moment later cannot mistake an agent at work for a client that answers no more.
//
// The clock keeps the one copy of what the reader has been told about this compaction, and it is the
// reason one announcement reaches the reader when the agent made two of them: a report the clock has
// already answered with is dropped here, before it can become a second identical line in the reader's
// message.
// applyReport carries one report the agent gave about its own work — a context it is narrowing, a retry it
// scheduled, an attempt that failed — into a contract.BlockReport on the output bus.
func (s *Session) applyReport(block *contract.Block) {
	if block == nil {
		return
	}
	if !s.keepCompactionClock(&block.Report) {
		return
	}
	s.reportBlock(block)
}

// reportBlock carries one report to the reader: on the run's draft while a run is in flight, and as a
// report of its own when there is no draft to carry it on.
func (s *Session) reportBlock(block *contract.Block) {
	if !s.emitBlock(block) {
		s.carryAsItsOwnReport(block)
	}
}

// keepCompactionClock is the clock's one writing site: an announced compaction arms it, an ending
// clears it and answers the interval the clock measured onto the report. The interval is carried rather
// than spoken — the bridge is the party that measured the wait, and the interface that shows the reader
// a report owns the words for a duration.
// keepCompactionClock is the clock's one writing site: an announced compaction arms it, an ending
// clears it and answers the interval the clock measured onto the report. The interval is carried rather
// than spoken — the bridge is the party that measured the wait, and the interface that shows the reader
// a report owns the words for a duration.
//
// It answers whether the reader is to be told about this report at all, and it says no exactly once: pi
// announces one compaction twice — measured in the run that opened at 08:33:14 on 2026-11-07, where the
// two announcements arrived 1.4 s apart — and a reader who has been told the compaction is being prepared once
// is not helped by being told it again a second and a third time. The repeat that follows this one comes
// from the clock and carries a measured interval, which is a different sentence and a different reason to
// open one's mouth.
func (s *Session) keepCompactionClock(info *contract.ReportInfo) bool {
	switch info.Kind {
	case contract.ReportContextCompacting:
		return s.armCompactionClock()
	case contract.ReportContextCompacted, contract.ReportContextCompactionCancelled, contract.ReportContextCompactionFailed:
		info.Elapsed = s.clearCompactionClock()
		return true
	}
	return true
}

// armCompactionClock starts the one clock this session keeps about a compaction, and a clock already
// running is left running: pi can announce the same operation twice on a retry, and a reader told
// a reader told the wait has already run four minutes must not be reset to a fresh three minutes by the retry that follows it.
// armCompactionClock starts the one clock this session keeps about a compaction and answers whether it
// armed it — yes only for the clock's first start. A clock already running is left running: pi can
// announce the same operation twice on a retry (measured 1.4 s apart on 2026-11-07), and a reader told
// a reader told the wait has already run four minutes must not be reset to a fresh three minutes by the retry that follows it, nor told the same
// announcement a second time.
func (s *Session) armCompactionClock() bool {
	s.mu.Lock()
	if s.compactionTimer != nil {
		s.mu.Unlock()
		return false
	}
	s.compactionStarted = time.Now()
	s.armCompactionRoundLocked()
	s.mu.Unlock()
	return true
}

// compactionRound is the identity of one scheduled look at a compaction the reader was told about. The
// timer carries it and checks it under s.mu when it fires: a timer whose round is no longer the session's
// current one belongs to a compaction that has ended or to an earlier clock, and it leaves the clock
// alone. The identity is a value the closure captures, never a field it reads back — the shape this
// replaced stored the timer in a field the closure then read without synchronization, which the race
// detector caught on the second look.
//
// The number is not decoration. A struct with no fields of its own gets the same address for every
// allocation — the runtime hands out one shared zero-size address — so comparing two rounds of an empty
// type would answer "the same round" for two different ones, and the guard would be a guard about
// nothing. Measured here the first time it was written without the number: both rounds came back as
// 0x7e87c0.
type compactionRound struct{ n int }

// armCompactionRoundLocked schedules the next look and stamps the round it belongs to before the timer
// exists, so no timer can carry an identity newer than the clock that scheduled it.
func (s *Session) armCompactionRoundLocked() {
	s.compactionRounds++
	round := &compactionRound{n: s.compactionRounds}
	s.compactionRound = round
	s.compactionTimer = time.AfterFunc(s.compactionInterval(), func() { s.compactionWaitReport(round) })
}

// clearCompactionClock stops the clock and answers how long it ran, zero when no clock was running. It
// is idempotent by construction: the timer and the instant are cleared under the same lock, so an end
// report, a run ending and a process dying can all call it in any order and the first one owns the
// interval.
func (s *Session) clearCompactionClock() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.compactionTimer != nil {
		s.compactionTimer.Stop()
		s.compactionTimer = nil
	}
	s.compactionRound = nil
	if s.compactionStarted.IsZero() {
		return 0
	}
	started := s.compactionStarted
	s.compactionStarted = time.Time{}
	return time.Since(started)
}

// compacting answers whether the agent said it is narrowing its context and has not said how it ended,
// for a caller that holds no lock.
func (s *Session) compacting() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.compactingLocked()
}

// compactingLocked is the same answer for a caller already holding s.mu, which is the state the prompt
// send runs in: the compaction mark is the centre's own fact, read under that same lock. Asking the locked
// question from a locked caller would be a
// deadlock, and it is one this daemon would not have survived: the send worker parks behind a mutex its
// own stack already holds.
func (s *Session) compactingLocked() bool {
	return !s.compactionStarted.IsZero()
}

// compactionWaitReport repeats the announcement with the time it has already cost, and re-arms itself
// while the clock runs, so a long wait says that it is a wait until it stops being one. It goes out
// through the same two doors as any other report — nothing new is plumbed for it — and it writes nothing
// to the session file, which is why a reader attaching later cannot be told twice.
//
// round is the identity of the look that fired this call. A round whose clock was cleared — the end
// report arrived, or the process died — between the moment it was scheduled and the moment it reached
// s.mu is stale, and so is a round of a compaction that has since been replaced by a newer one; both
// leave without touching the clock, because the timers of a newer compaction are that compaction's
// business and are not this one's to stop.
func (s *Session) compactionWaitReport(round *compactionRound) {
	s.mu.Lock()
	if s.compactionStarted.IsZero() || s.compactionRound != round {
		s.mu.Unlock()
		return
	}
	elapsed := time.Since(s.compactionStarted)
	s.armCompactionRoundLocked()
	s.mu.Unlock()

	s.reportBlock(&contract.Block{Kind: contract.BlockReport, Report: contract.ReportInfo{
		Kind:    contract.ReportContextCompacting,
		Elapsed: elapsed,
	}})
}

// compactionInterval answers how often this session repeats the announcement. A manager assembled by
// hand gets the written default rather than a zero that would make the follow-up fire instantly.
func (s *Session) compactionInterval() time.Duration {
	if s.Manager == nil {
		return defaultCompactionFollowUp
	}
	return s.Manager.compactionFollowUpInterval()
}

// defaultCompactionFollowUp is the interval between the announcement of a compaction and the first
// repeat of it, and between repeats after that. Three minutes was chosen against the two compactions
// this machine measured — 2min 18s and 2min 39s — so a normal wait says nothing extra and a wait that
// has outlasted the normal ones is the one that starts talking.
const defaultCompactionFollowUp = 3 * time.Minute

// compactionFollowUpInterval answers the manager's number for the repeat interval.
func (m *Manager) compactionFollowUpInterval() time.Duration {
	if m == nil || m.compactionFollowUp == 0 {
		return defaultCompactionFollowUp
	}
	return m.compactionFollowUp
}

// setCompactionFollowUp states the repeat interval for this manager, so a test that wants to see a
// follow-up waits the interval rather than three minutes.
func (m *Manager) setCompactionFollowUp(d time.Duration) { m.compactionFollowUp = d }

// startStream begins a run's rich-message draft. It allocates a per-run draft id
// and notifies the bridge so it can create the Telegram draft.
func (s *Session) startStream() {
	if s.Manager == nil {
		return
	}
	s.mu.Lock()
	s.draftID = s.Manager.nextDraftID()
	// A new run starts a new account of what it streamed. The reasoning that reached this run's reader is
	// this run's; an answer counted here is the answer this run finalises with; the actions counted here are
	// the actions this run's reader may be shown the count of.
	s.runThoughtLive, s.runAnswerLive, s.runLiveAnswer, s.runToolCount = false, false, "", 0
	// The growth pace belongs to the run in flight: a growth of the run before it must not hold the first
	// growth of this one behind a pace this run never paid.
	s.growthAt, s.growthText = time.Time{}, ""
	// A status an extension published belongs to that same account: a published text carried from a finished
	// run would claim work this run is not doing, so the published parts go with the rest of the account
	// (decision 4 of the-status-an-extension-publishes-reaches-the-one-live-line, carried here by
	// a-published-status-does-not-outlive-its-run).
	s.Manager.ClearPublishedStatus(s.ConvID)
	s.mu.Unlock()
	s.Manager.EmitRunStart(s.ConvID, s.draftID, s.promptText, contract.TraceIDFrom(s.ctx))
}

// onToolExecutionStart fires for every tool the agent runs. It surfaces the
// action as a stream block, gated by the global tool-action level:
//   - off:      never surfaced.
//   - full:     one preformatted block per action.
//   - summary:  buffered and collapsed into a single status at agent_end.
//
// onToolBegins surfaces one tool call the agent started as a stream block, gated by the global
// tool-action level:
//   - off:      never surfaced, and not counted either: a reader shown nothing of the actions is not shown
//     a count of them.
//   - full:     one preformatted block per action.
//   - summary:  counted, so the run's end can phrase the whole ledger as one status line.
func (s *Session) onToolBegins(block *contract.Block) {
	if block == nil {
		return
	}
	level := s.detailLevel(StreamToolAction)
	if level == DetailOff {
		return
	}
	s.mu.Lock()
	s.runToolCount++
	s.mu.Unlock()
	if level == DetailSummary {
		// Summary level keeps the count and not its detail: the run's actions are
		// counted and phrased as one line at the run's end.
		return
	}
	s.emitBlock(block)
}

// onToolEnds carries the finished call the run reported. The event has always arrived - the
// journal counts the calls this daemon's agents finish by the hundred - and for a long time nothing opened
// it, so the result of every call was dropped. What the reader is shown now is the call with its result
// attached, in the place the open line of that same call already had. The pairing that decides which result
// belongs to which call is done by the side that reads this agent, because a call's identity belongs to
// whichever agent spoke it, and Decision 4 of openspec change show-tool-calls-whole-while-they-run is what
// carries that result on to the reader: the call the reader is shown is the call, and what came back is
// part of it.
func (s *Session) onToolEnds(block *contract.Block) {
	if block == nil {
		return
	}
	if s.detailLevel(StreamToolAction) != DetailFull {
		// Summary level keeps its one collapsed line at the run's end; the finished call is
		// already in the count the collapse reads.
		return
	}
	s.emitBlock(block)
}

// finish finalises a run. Reasoning and the answer are streamed live as the agent closes them (see
// applyWords) and interleave with tool actions; finish() only handles the fallbacks (reasoning whose pieces
// never arrived) and summary-level tool actions, then finalises the draft.
//
// heldRunEnd is an ending the session is holding while it waits to see whether the closing ask it
// sent produced an answer.
type heldRunEnd struct {
	ending *agent.Ending
}

// closingAskGraceDefault is how long a held ending outlives an agent_settled while it waits for the
// continuation the closing ask produced (row 12.13). The number is this daemon own measurement of
// 2026-11-03: at 22:31:55 pi emitted agent_end and agent_settled in the same second, and the continuation
// that the same ask produced opened the run the reader watched at 22:32:08 — thirteen seconds later. A
// settle says nothing further is coming on its own, and the ask the bridge sent is not "on its own";
// closing on the settle is what handed the reader «🏁 The run ended without writing an answer» at 22:32:01,
// six seconds before the agent had any chance to write the answer the reader was waiting for. The wait is
// bounded on purpose: a run is not held open forever for an ask that brings nothing, and the interface
// outcome line stays the fallback.
const closingAskGraceDefault = 30 * time.Second

// closingAskChainLimit is how many runs in a row may be asked for the answer they did not write. That the
// ask belongs to one run is the rule the delta states; the live case the Master reported (2026-11-03,
// «Менеджер должен был не дать закончить ран этим сообщением, а отправить сообщение в сессию. Этого
// почему-то не произошло») was a run that got no ask at all: at 22:43:09 a run the earlier closing ask had
// itself opened ended with no answer words, and the budget spent by that earlier ask — reset only by a
// prompt the reader sent — refused it. The limit is the anti-loop guard the ask needs, counted over runs
// instead of over the reader last prompt.
const closingAskChainLimit = 2

// readerSpokeLocked refills the chain of closing asks. The bound counts endings that arrive one after
// another with nothing from the reader between them; a reader who writes restarts that count whichever door
// his text took - starting a run, joining one in flight, or waiting in the park for one. The caller holds
// the session lock.
func (s *Session) readerSpokeLocked() {
	s.closingAskUsed = 0
}

// closingAskToolClause carries the tool name a run reached for into the journal line that records the
// ending. No name in the text, no clause: the log says what was measured and nothing beside it.
func closingAskToolClause(name string) string {
	if name == "" {
		return ""
	}
	return " tool=" + name
}

// finish decides whether this ending is final. An ending that left the reader no answer text is given
// back to the agent once, through the follow-up queue, and the run stays open until the continuation has
// its own ending or pi says it will continue no further; every other ending finalises as it always did.
func (s *Session) finish(ending *agent.Ending) {
	if ending == nil {
		// An end notice that says nothing about what the turn reached cannot be finalised and cannot be
		// held: there is no ending to hold. A reader owed an outcome for this run is owed the one the settle
		// or the exit writes, and neither of those doors is closed by an ending that never arrived.
		log.Printf("pibot: run ended with an ending this side cannot read chat=%s: nothing is held and nothing is finalised", s.ConvID)
		return
	}
	if s.holdForClosingAsk(ending) {
		return
	}
	s.finalizeRun(ending)
}

// holdForClosingAsk is row 12.6: the run the agent finished with no answer text is asked, once, for the
// answer the reader did not get. It refuses the shapes that are not that case - an ending already held,
// an ask already used, an errored or aborted ending - and it reports that this agent_end is the
// continuation closing the run when an ask is already outstanding.
//
// The gate reads the ending and nothing else. Whether a report came is an upstream fact, carried by the
// ending the agent reported, and what the draft streamed downstream is not evidence about it: prose
// that travelled downstream earlier, followed by a run that stopped on a tool action, is a run that
// ended without a report. Streaming is downstream, upstream is upstream, and the two stay independent
// (the Master, 2026-11-03, after the live journal showed a run closing with text="<what the draft had
// streamed>" and its agent never asked). The reader still gets what the stream carried: that is a
// different decision, made in finaliseRun, and this change does not touch it.
func (s *Session) holdForClosingAsk(ending *agent.Ending) bool {
	s.mu.Lock()
	if s.heldEnd != nil {
		// The ending was held for an ask, and this is the ending of the work the ask produced: it closes
		// the run, whether or not it brought words.
		s.heldEnd = nil
		s.stopAskGraceLocked()
		s.mu.Unlock()
		return false
	}
	if s.closingAskUsed >= closingAskChainLimit || (!s.live && s.askCloser == nil) {
		s.mu.Unlock()
		return false
	}
	stopReason := ending.Stop
	// The ending is measured on the words the run ended with, never on the words it wrote along the way: a
	// long run's earlier prose is what hid the 18:56:56 and 19:24:05 endings from both this ask and the
	// cause the interface reads (openspec/changes/the-call-as-text-ending-is-named-and-asked, D1). The
	// measurement itself belongs to the side that read the turn, and what is carried here is its answer.
	kind := ending.Reached
	// The name the run wrote inside its request text is the fact both the ask and the journal line are about:
	// a request the harness could not take named a tool this session does not declare (measured 2026-11-08,
	// openspec/changes/the-run-reached-for-a-tool-it-was-not-given).
	callTool := contract.CallAsTextToolName(ending.StoppedOn)
	centre := s.Manager
	conv := s.ConvID
	s.mu.Unlock()
	if kind == "" {
		return false
	}
	// A run that closed while its own question still waits for the reader is not a run that forgot to
	// write an answer. Asking it for words competes with the answer the centre already waits for, and the
	// measurement of 2026-11-05 showed what that competition produced: the ask at 08:14:39, the give-up at
	// 08:15:09, the 🏁 line at 08:15:11 (message 18822), and the question still open in the ledger. The
	// question keeps its controls and the next run re-asks it, which is the rule telegram-bridge already
	// carries. The ledger is read outside the session lock on purpose: a question can stay open for as long
	// as a reader takes, and no session rule may be frozen behind that wait.
	if centre != nil && centre.dialogLedger().OpenCount(conv) > 0 {
		log.Printf("pibot: run closed with its question still open chat=%s stop=%q kind=%s: no closing ask is sent, the question waits for the reader", conv, stopReason, kind)
		return false
	}
	s.mu.Lock()
	s.closingAskUsed++
	s.heldEnd = &heldRunEnd{ending: ending}
	askCloser := s.askCloser
	live := s.live
	ctx := s.ctx
	s.mu.Unlock()
	log.Printf("pibot: run closed with no answer chat=%s stop=%q kind=%s%s: asking the agent for the answer it did not write", conv, stopReason, kind, closingAskToolClause(callTool))
	go func() {
		err := centre.askCloserCall(ctx, conv, askCloser, live, ending)
		if err != nil {
			log.Printf("pibot: closing ask refused chat=%s: %v", conv, err)
			// The ask never reached the agent: there is no continuation to wait for, so the held ending
			// closes now and the interface outcome line is what the reader gets.
			s.closeHeldEnd()
		}
	}()
	return true
}

// askCloserCall sends the ask that closes a run which ended without writing an answer. The ask is a
// purpose the centre states (agent.PurposeAskToEnding) and the words the agent is asked with are built
// by the side that knows its protocol - which is why the ending travels, not a pre-composed sentence.
//
// The closing ask travels as a prompt, not as a follow_up: docs/rpc-commands.md delivers a follow_up
// only after the agent finishes, and this ask is sent to a session whose turn just finished. See
// the ClosingAskCommand of the agent adapter for the measured lateness this replaces.
func (m *Manager) askCloserCall(ctx context.Context, conv contract.ConversationID, ask func(context.Context, agent.Ending) error, live bool, ending *agent.Ending) error {
	if ask != nil {
		var handed agent.Ending
		if ending != nil {
			handed = *ending
		}
		return ask(ctx, handed)
	}
	if !live {
		return errors.New("no live agent answers this conversation")
	}
	res, err := m.runner.PromptRun(ctx, conv, agent.Prompt{
		Purpose:  agent.PurposeAskToEnding,
		Ending:   ending,
		Patience: time.Duration(m.agentWaitBound()),
	})
	if err != nil {
		return err
	}
	if res.Refusal != agent.RefusalNone {
		return errors.New("the agent did not take the closing ask")
	}
	return nil
}

// closeHeldEnd finalises an ending that is still held - the case pi own reference names: agent_settled
// says it will continue no further, so whatever the closing ask could have produced is not coming.
func (s *Session) closeHeldEnd() {
	s.mu.Lock()
	held := s.heldEnd
	s.heldEnd = nil
	s.stopAskGraceLocked()
	s.mu.Unlock()
	if held != nil {
		s.finalizeRun(held.ending)
	}
}

// deferHeldEndToAskDeadline is row 12.13: an agent_settled that arrives while an ending is held for its
// closing ask does not close it. The session arms the bounded deadline and reports true, leaving the run
// open; with nothing held there is nothing to defer, and it reports false, which is the ordinary close.
//
// When the deadline expires the give-up is not only a closed run: the turn the abandoned ask opened is
// ended too (openspec/changes/the-given-up-ask-still-owns-the-session), because a bridge that releases only
// its own bookkeeping leaves the reader's next message queued behind a request it walked away from.
func (s *Session) deferHeldEndToAskDeadline() bool {
	s.mu.Lock()
	if s.heldEnd == nil {
		s.mu.Unlock()
		return false
	}
	grace := s.closingAskGrace
	if grace <= 0 {
		grace = closingAskGraceDefault
	}
	if s.askGraceTimer != nil {
		s.askGraceTimer.Stop()
	}
	s.askGraceTimer = time.AfterFunc(grace, func() {
		s.mu.Lock()
		s.askGraceTimer = nil
		conv := s.ConvID
		s.mu.Unlock()
		log.Printf("pibot: closing ask brought no continuation chat=%s within %s: the held run closes with its outcome line", conv, grace)
		// The valve is looked at here, before the close: finalising the run clears the compaction clock, so
		// asking the session afterwards would report a clock this give-up erased itself.
		s.mu.Lock()
		compacting := s.compactingLocked()
		s.mu.Unlock()
		s.closeHeldEnd()
		s.endAbandonedAskTurn(grace, compacting)
	})
	conv := s.ConvID
	s.mu.Unlock()
	log.Printf("pibot: agent settled with the closing ask still owed chat=%s: the run is held %s longer for the answer the ask may produce", conv, grace)
	return true
}

// endAbandonedAskTurn is the second half of giving up on a closing ask: the turn that ask opened is still
// standing inside pi, and every message the reader sends next queues behind it. Measured 2026-11-08 in chat
// 123456789: the grace expired at 20:16:29, the reader wrote at 20:17:07, and his words reached the agent
// only when his own /stop cut that abandoned turn at 20:20:52.
//
// The cut reuses the machinery /stop drives, and `compacting` is the valve read at the moment the grace
// expired - before the run's close, because finalising a run clears the compaction clock and a cut that
// asked the session afterwards would find the valve open: a clock this give-up had just erased. While that
// clock runs the turn is
// left standing and nothing is sent: /stop carries a reader's request behind its abort, this give-up carries
// the bridge's own, and nothing in the promise to wait a compaction out includes destroying eleven measured
// minutes of local summarising for a request nobody asked with. The reader's outcome line is already
// delivered by the close before this call, and nothing here adds a line to his chat: the verdict belongs to
// the journal.
func (s *Session) endAbandonedAskTurn(grace time.Duration, compacting bool) {
	s.mu.Lock()
	ctx := s.ctx
	conv := s.ConvID
	centre := s.Manager
	s.mu.Unlock()
	if centre == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if compacting {
		log.Printf("pibot: the closing ask the bridge gave up on chat=%s within %s: the turn it opened is left standing (valve=false, a compaction is running)", conv, grace)
		return
	}
	res := s.cutRun(ctx, "the bridge gave up on the answer its closing ask may have produced", centre.cutWaitBound())
	log.Printf("pibot: the closing ask the bridge gave up on chat=%s within %s: the turn it opened is ended (verdict=%s valve=true)", conv, grace, res.Outcome)
}

// takeHeldEnd hands a held ending to the caller and clears it so the caller can finalise the run outside
// the session lock. It returns nil when nothing is held.
func (s *Session) takeHeldEnd() *agent.Ending {
	s.mu.Lock()
	held := s.heldEnd
	if held != nil {
		s.heldEnd = nil
		s.stopAskGraceLocked()
	}
	s.mu.Unlock()
	if held == nil {
		return nil
	}
	return held.ending
}

// stopAskGraceLocked cancels an armed closing-ask deadline. The session lock is held.
func (s *Session) stopAskGraceLocked() {
	if s.askGraceTimer != nil {
		s.askGraceTimer.Stop()
		s.askGraceTimer = nil
	}
}

// finalizeRun closes a run and delivers what it produced.
func (s *Session) finalizeRun(ending *agent.Ending) {
	if ending == nil {
		// The two callers that could reach here with no ending - an end notice that carried none, and the
		// give-up on a held ending that was never written - are both stated where they happen, so this one
		// line is the last word rather than a mystery.
		return
	}
	// A run that ended is not still inside its agent's compaction, whatever the clock was told: the end
	// report of an operation whose process moved on may never come, and a clock left running would both
	// repeat an announcement that stopped being true and hold the recycle the next wedged client needs.
	s.clearCompactionClock()
	// agent_end is the terminal event of a run, so finalise the run even when the
	// running marker was already cleared by Abort (the user asked to stop): the
	// run is ending either way and its answer must still reach the user, with
	// queued prompts still draining afterwards.
	s.mu.Lock()
	s.Status = "idle"
	// The run in flight closed, so nothing the reader sent is joining it or waiting behind it any more:
	// a text that was waiting has been handed over by drainQueueLocked below, and a text that joined was
	// read inside the run. An interface showing the footer for a chat with nothing in flight shows nothing.
	s.promptArrival = ArrivalNone
	s.promptArrivalAt = time.Time{}
	text, stopReason, errMsg := ending.Answer, ending.Stop, ending.Failure
	draftID := s.draftID
	streamThinkingLive := s.runThoughtLive
	streamAnswerLive := s.runAnswerLive
	liveAnswer := s.runLiveAnswer
	toolCount := s.runToolCount
	s.mu.Unlock()

	// Reasoning is streamed live via thinking_end. Emit it here only as a
	// fallback for runs whose deltas never arrived, so no reasoning is
	// silently lost.
	if !streamThinkingLive && s.detailLevel(StreamThinking) != DetailOff {
		if thinking := ending.Thinking; thinking != "" {
			switch s.detailLevel(StreamThinking) {
			case DetailSummary:
				s.emitBlock(&contract.Block{Kind: contract.BlockThinking, Text: truncateThinking(thinking)})
			default: // manager.DetailFull
				s.emitBlock(&contract.Block{Kind: contract.BlockThinking, Text: thinking})
			}
		}
	}

	// Collapse buffered tool actions for summary-level chats and surface them
	// before the final answer so they read as context, not noise.
	if s.detailLevel(StreamToolAction) == DetailSummary && toolCount > 0 {
		s.emitBlock(&contract.Block{Kind: contract.BlockToolCall, Text: collapsedToolActions(toolCount)})
	}

	// The answer is streamed live via text_end. Finalise without re-appending
	// it (empty text) so it is not duplicated; append the extracted answer only
	// when live streaming produced no answer block.
	// A run whose answer streamed live is finalised from the streamed text, so the
	// draft and the run-end outcome agree. When streaming produced no text — a
	// block closed by a marker that carried nothing — the answer extracted from the
	// run's messages is used instead of being dropped.
	finaliseText := text
	if ending.WroteAnswerWords {
		// Row 12.13: a run that did write the answer its reader was waiting for ends the chain of closing
		// asks. The budget is spent only by runs that left a reader without an answer, and a run the ask
		// itself opened is a new run that owes an answer of its own.
		s.mu.Lock()
		s.closingAskUsed = 0
		s.mu.Unlock()
	}
	if streamAnswerLive && liveAnswer != "" {
		// The answer was streamed live during this run, so the bridge finalises it
		// from the draft answer. Carry the streamed answer text onto the run-end
		// outcome as well, so final delivery does not depend solely on the bridge's
		// draft state and an answer the engine produced is never dropped.
		finaliseText = liveAnswer
	}

	if s.Manager != nil {
		traceID := contract.TraceIDFrom(s.ctx)
		if errMsg != "" {
			// A failed run surfaces as a first-class error event, distinct from
			// the run's streamed output: the error text travels on the error event
			// so the ui can answer the user with a plain message.
			s.Manager.EmitRunError(s.ConvID, draftID, errMsg, traceID)
			s.Manager.settleSelfWake(s.ConvID, false)
		} else {
			// Row 8.1: the ending the adapter measured travels on the cause the event carries, so the bridge's
			// door writes the reader's line from that name instead of measuring the ending again from the text it
			// happens to hold. The kind is measured on the ending pi reported, not on the text the draft is
			// finalised from - a run whose answer streamed live carries other words here. An ending with no stop
			// reason was never measured: that is what a process that died mid-run leaves behind, and the
			// interface's rule for it stays "an unrecognised reason is an interruption".
			kind := ""
			if stopReason != "" {
				kind = ending.Reached
			}
			s.Manager.EmitRunEnd(s.ConvID, draftID, finaliseText, stopReason, kind, traceID)
			// The wake-up of an accepted self-restart ask is spent here or not at all: what spends it is this
			// ending carrying something to the conversation, and the measured act of 2026-11-16 spent the debt on
			// an ending that carried nothing (`emit run_end chat=123456789 draft="3" text=""`).
			s.Manager.settleSelfWake(s.ConvID, finaliseText != "" || (streamAnswerLive && liveAnswer != ""))
		}
	}

	// Row 5.5 of work-resumes-on-the-readers-word: an accepted self-restart ask whose host outlived the run it
	// was armed in. pi waits for a moment a chat that keeps being used never offers, and the exit that would
	// have answered the ask is exactly the thing that does not come - so the ending of the run is where the
	// bridge ends the process it owns. It happens here, before any queued text is handed over, so the fresh
	// process is the one that meets the next prompt of this conversation.
	s.endHostForSelfRestartAsk(time.Now())

	// Drain queued prompts in order, each as its own run.
	s.mu.Lock()
	s.drainQueueLocked()
	s.mu.Unlock()
}

// drainQueueLocked hands the next parked prompt over to the agent, if this chat's queue holds one. The caller
// holds the session lock; the handoff itself runs as its own job, because a send holds that lock and the caller
// may be holding it.
func (s *Session) drainQueueLocked() {
	next, hasNext := s.queue.Next()
	if !hasNext {
		return
	}
	go func() {
		deliverCtx := contract.WithTraceID(s.ctx, next.Trace)
		// The prompt travels whole: what it was parked for is part of it, so a notice drained after a run
		// is still the notice it was, and not a sentence that has forgotten why it was written.
		_ = s.Manager.sendPromptPath(deliverCtx, chatIDNumber(s.ConvID), s.Dir, next)
		Trace(deliverCtx, chatIDNumber(s.ConvID), "handoff", next.Text)
	}()
}

// EmitRunStart reports a run_start to the centre for the chat: the run's
// first streamed text together with the draft id the ui binds the live draft to.
func (m *Manager) EmitRunStart(conv contract.ConversationID, draftID string, firstText string, traceID contract.TraceID) {
	// No context is in reach here, and the centre's door does not consult one: a run's
	// last report is the one that says it ended, and that arrives after its context is gone.
	if err := m.Reporter().Report(context.Background(), conv, contract.Event{Kind: contract.RunStart, Run: contract.RunRef(draftID), Text: firstText, Trace: contract.TraceID(traceID)}); err != nil {
		log.Printf("pibot: run_start report refused: %v", err)
	}
	log.Printf("pibot: emit run_start chat=%s draft=%q text=%q trace=%q", conv, draftID, firstText, traceID)
}

// EmitRunBlockGrowth reports the accumulated raw text of a thinking block that is still being
// written, carrying the draft the growth belongs to. It writes no journal record: the growth crosses at
// the transport's pace precisely so the journal keeps its rule that streamed pieces are not signals,
// and one line per delta would undo the quieting of 2026-11-06.
func (m *Manager) EmitRunBlockGrowth(conv contract.ConversationID, draftID string, text string, traceID contract.TraceID) {
	if err := m.Reporter().Report(context.Background(), conv, contract.Event{Kind: contract.RunBlockGrowth, Run: contract.RunRef(draftID), Block: &contract.Block{Kind: contract.BlockThinking, Text: text}, Trace: contract.TraceID(traceID)}); err != nil {
		log.Printf("pibot: run_block_growth report refused: %v", err)
	}
}

// EmitRunBlock reports one interim universal block of a run to the centre,
// carrying the draft the streamed message belongs to.
func (m *Manager) EmitRunBlock(conv contract.ConversationID, draftID string, block *contract.Block, traceID contract.TraceID) {
	if err := m.Reporter().Report(context.Background(), conv, contract.Event{Kind: contract.RunBlock, Run: contract.RunRef(draftID), Block: block, Trace: contract.TraceID(traceID)}); err != nil {
		log.Printf("pibot: run_block report refused: %v", err)
	}
	log.Printf("pibot: emit run_block chat=%s draft=%q kind=%s len=%d first=%q more=%t%s trace=%q", conv, draftID, block.Kind, len(block.Text), firstLineOf(block.Text, 120), strings.Contains(block.Text, "\n"), journalOfToolCall(block), traceID)
}

// journalOfToolCall names, for the tool call this centre just handed to the interface, what the call
// carries beyond its own first line. The measurement matters because of where the two halves live: the
// call itself rides on Block.Text, while what came back rides beside it on Block.ResultText - so a line
// that measured Text alone would report the arguments and fall silent about the answer, which is the one
// thing a reader reads these lines for. The silence was measured: a live run journalled `kind=tool_call
// len=367 first="bash"` and nothing of the 4 552 bytes of result the same block carried (chat 123456789,
// 2026-11-10 10:00:19), and the change that put the answer there (show-tool-calls-whole-while-they-run,
// row 6.1) had no way to be confirmed from the journal without it. A block of another kind answers "" -
// the line stays what it was for every other kind.
func journalOfToolCall(block *contract.Block) string {
	if block.Kind != contract.BlockToolCall {
		return ""
	}
	standing := "open"
	if block.ResultKnown {
		standing = "returned"
	}
	return fmt.Sprintf(" call=%s args_rune=%d result_rune=%d ms=%d", standing, utf8.RuneCountInString(block.Text), utf8.RuneCountInString(block.ResultText), block.ResultDurationMS)
}

// EmitAgentReport publishes a one-way word the agent side said about what it did, on its
// own rather than inside a run's draft: no run is claimed, no draft is opened, and no answer
// is invented for a chat that never asked for one.
// EmitFileSend reports the ask the agent side wrote for one file to be delivered to this chat's reader
// (row 3.1 of agent-sends-a-file-to-the-chat): no run is claimed, no draft is opened, and no answer is
// invented - the interface delivers the file, or states at the chat why it did not.
func (m *Manager) EmitFileSend(conv contract.ConversationID, ask contract.FileSendAsk) {
	if err := m.Reporter().Report(context.Background(), conv, contract.Event{Kind: contract.FileSend, File: &contract.FileSendAsk{Path: ask.Path, Caption: ask.Caption}}); err != nil {
		log.Printf("pibot: file_send report refused: %v", err)
	}
	log.Printf("pibot: emit file_send chat=%s path=%q caption=%q", conv, ask.Path, ask.Caption)
}

func (m *Manager) EmitAgentReport(conv contract.ConversationID, block *contract.Block, traceID contract.TraceID) {
	if err := m.Reporter().Report(context.Background(), conv, contract.Event{Kind: contract.AgentReport, Block: block, Trace: contract.TraceID(traceID)}); err != nil {
		log.Printf("pibot: agent_report report refused: %v", err)
	}
	log.Printf("pibot: emit agent_report chat=%s block=%+v trace=%q", conv, block, traceID)
}

// EmitRunEnd reports the run's final outcome to the centre: the final
// answer text (empty when the answer was streamed live), the stop reason pi reported, and the ending kind
// the agent adapter measured. Row 8.1 of openspec/changes/carry-agent-questions-to-the-interface: where the
// adapter measured an ending, its name travels as the cause the event carries, so the interface reads one
// place's decision instead of measuring the same ending twice. Where it measured nothing - kind is empty,
// which is what a stream that died before reporting a stop reason leaves behind - the raw reason travels
// unchanged and the interface keeps treating an unrecognised reason as an interruption, never a finish.
func (m *Manager) EmitRunEnd(conv contract.ConversationID, draftID string, text, stopReason, kind string, traceID contract.TraceID) {
	cause := stopReason
	if kind != "" {
		cause = kind
	}
	if err := m.Reporter().Report(context.Background(), conv, contract.Event{Kind: contract.RunEnd, Run: contract.RunRef(draftID), Text: text, Cause: contract.StopCause(cause), Trace: contract.TraceID(traceID)}); err != nil {
		log.Printf("pibot: run_end report refused: %v", err)
	}
	// The draft's terminal event is published here whatever the report made of it, and the session of that
	// conversation is told so: a process exit later asking "does this draft still need an ending" must find this
	// one and leave its words alone rather than publish an empty ending over them.
	m.noteDraftEnding(conv, draftID)
	log.Printf("pibot: emit run_end chat=%s draft=%q text=%q stop=%q kind=%q trace=%q", conv, draftID, text, stopReason, kind, traceID)
}

// noteDraftEnding records on the live session of a conversation which draft it has just received a terminal event
// for. The draft mark on a session is cleared when an ending is delivered, not when it is published, so an exit
// arriving between those two moments would otherwise mistake a draft it ended itself for a draft left without an
// ending (manager.go:998-1011 keeps that older shape alive on purpose).
func (m *Manager) noteDraftEnding(conv contract.ConversationID, draftID string) {
	if draftID == "" {
		return
	}
	m.mu.Lock()
	s := m.sessions[conv]
	m.mu.Unlock()
	if s == nil {
		return
	}
	s.mu.Lock()
	s.endingPublishedFor = draftID
	s.mu.Unlock()
}

// EmitRunError reports a run error to the centre: a first-class error
// outcome distinct from the run's streamed output, carrying the error text the
// ui layer surfaces to the user as a plain message.
func (m *Manager) EmitRunError(conv contract.ConversationID, draftID string, text string, traceID contract.TraceID) {
	if err := m.Reporter().Report(context.Background(), conv, contract.Event{Kind: contract.RunError, Run: contract.RunRef(draftID), Text: text, Trace: contract.TraceID(traceID)}); err != nil {
		log.Printf("pibot: run_error report refused: %v", err)
	}
	// An error event is a draft's terminal event too: after it, the exit of the process that failed it owes that
	// draft no further ending.
	m.noteDraftEnding(conv, draftID)
	log.Printf("pibot: emit run_error chat=%s draft=%q text=%q trace=%q", conv, draftID, text, traceID)
}

// nextDraftID is the transitional seam that still hands a session its draft id as a
// string. The allocation itself is the centre's: RunRefs.Next decides what a run
// identity is, and this call converts it for the session code that has not moved yet.
func (m *Manager) nextDraftID() string {
	return string(m.runRefs.Next())
}

// emitBlock emits one interim block for the current run, skipping when no run
// is in flight or the bridge did not register an update handler.
// emitBlock puts a block on the draft the session's run has open, and answers
// whether there was such a draft. A caller carrying something a reader is told about
// falls back to carryOnADraftOfItsOwn when the answer is no.
func (s *Session) emitBlock(block *contract.Block) bool {
	if s.Manager == nil || block == nil {
		return false
	}
	s.mu.Lock()
	draftID := s.draftID
	s.mu.Unlock()
	if draftID == "" {
		return false
	}
	s.Manager.EmitRunBlock(s.ConvID, draftID, block, contract.TraceIDFrom(s.ctx))
	return true
}

// carryOnADraftOfItsOwn delivers a one-way record to a chat that has no run in
// flight, which is how an extension speaks when its words ride a slash command: the
// bridge is asked to open a draft, the record is carried on it as the concept, and the
// draft closes with no answer invented for it. No sentence is spelled here - the
// interface that shows a report words it in its own table.
// carryAsItsOwnReport hands a one-way record to the centre as a report of its own, which is
// how an extension speaks when its words ride a slash command and no run is in flight. No draft
// is opened for it and no run is claimed: a draft asks the bridge to compose a live message, and
// a run that ends without an answer makes the bridge say the run was interrupted before its
// answer finished - a sentence about something that never happened. No sentence is spelled in
// this package: the interface that shows a report words it in its own table.
func (s *Session) carryAsItsOwnReport(block *contract.Block) {
	if s.Manager == nil || block == nil {
		return
	}
	s.Manager.EmitAgentReport(s.ConvID, block, contract.TraceIDFrom(s.ctx))
}

// growthCrossingPace is the shortest distance two crossings of one thought's growth may be put at: the
// transport's own pace, which internal/ui/telegram states as BoundaryFloor for the same reason - a draft
// edit made faster than the transport survives is answered with a refusal that delays everything the chat
// is owed. The figure is stated here because the centre, not the interface, keeps the pace (decision 2 of
// the-growing-thought-reaches-the-draft-before-it-finishes).
const growthCrossingPace = time.Second

// applyThoughtGrowth carries the growth of an open thought to the reader at the transport's pace. The
// detail level decides whether the growth is shown at all, and a growth whose text did not change, or
// that would cross within the pace of the last one, is held: the hub would otherwise be fed a draft edit
// per delta, which is the noise the journal already paid for once (18 614 deltas in one hour, measured
// 2026-11-06). The growth crosses as its own event and never as a block: it is the working text on its
// way to becoming one, and the finished block still travels the block's own door once.
func (s *Session) applyThoughtGrowth(block *contract.Block) {
	if block == nil || block.Kind != contract.BlockThinking || block.Text == "" {
		return
	}
	if s.detailLevel(StreamThinking) == DetailOff {
		return
	}
	now := time.Now()
	s.mu.Lock()
	if s.growthText == block.Text || now.Sub(s.growthAt) < growthCrossingPace {
		s.mu.Unlock()
		return
	}
	s.growthAt, s.growthText = now, block.Text
	draftID := s.draftID
	s.mu.Unlock()
	if draftID == "" || s.Manager == nil {
		return
	}
	s.Manager.EmitRunBlockGrowth(s.ConvID, draftID, block.Text, contract.TraceIDFrom(s.ctx))
}

// applyWords carries one closed piece of the agent's working text or answer to the reader, and keeps the
// two facts this side needs from it: whether reasoning reached the draft, and with which words the answer
// was written. Which deltas belong to which block, and when a block is finished, is decided by the side
// that reads this agent; blocks reach the reader in the order their pieces finished, which is what lets
// them interleave with tool actions.
func (s *Session) applyWords(block *contract.Block) {
	if block == nil {
		return
	}
	switch block.Kind {
	case contract.BlockThinking:
		// The mark is kept for reasoning that closed, whichever level this chat reads reasoning at: the
		// fallback at the run's end recovers reasoning only for runs whose reasoning never arrived, and
		// reasoning a detail level hid is not reasoning that was lost.
		s.mu.Lock()
		s.runThoughtLive = true
		s.mu.Unlock()
		switch s.detailLevel(StreamThinking) {
		case DetailOff:
			return
		case DetailSummary:
			block.Text = truncateThinking(block.Text)
		}
	case contract.BlockAnswer:
		s.mu.Lock()
		s.runAnswerLive = true
		// Only a block that carried words is the answer this run is finalised with: a marker that arrived
		// with nothing must not erase the answer an earlier block streamed.
		if trimmed := strings.TrimSpace(block.Text); trimmed != "" {
			s.runLiveAnswer = trimmed
		}
		s.mu.Unlock()
	}
	s.emitBlock(block)
}

// detailLevel returns the global detail level for a stream, defaulting to off.
func (s *Session) detailLevel(stream string) DetailLevel {
	if s.Manager == nil || s.Manager.detailStore == nil {
		return DetailOff
	}
	levels := s.Manager.detailStore.Levels()
	if stream == StreamThinking {
		return levels.Thinking
	}
	return levels.ToolAction
}

// collapsedToolActions phrases a run's tool ledger for a chat shown the count
// rather than each action. The count comes from the run's own ledger in
// internal/agent/pi; the wording is what a reader sees, so it is decided here.
func collapsedToolActions(count int) string {
	if count == 1 {
		return "ran 1 action"
	}
	return fmt.Sprintf("ran %d actions", count)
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
	return TruncateTotal(thinking, 400, "...")
}

// NoteCutRun records that a daemon restart cut this conversation's run, so the agent of that session is
// told it was restarted before it resumes work (row 12.7). The bridge reports it from what its own
// records say about the run; the centre holds the fact and carries it once.
func (m *Manager) NoteCutRun(chatID int64, reason string) {
	m.stateMu.Lock()
	m.noteCutRunLocked(chatID, reason)
	m.stateMu.Unlock()
	go m.driveRestartNotice(chatID)
}

// AnnounceReboots is the unconditional notice the Master asked for on 2026-11-03 - «Уведомлять сессию
// нужно независимо от того, закончен ран или нет», and before that: at the start of the manager the last
// working session is brought up and always told. Every conversation this centre remembers with a working
// directory is woken and told, whatever its run records say, because the fact the notice carries is not a
// fact about run records: pi does not keep the turn a restart cut (docs/message-types.md), so nothing
// inside a reopened session can tell its agent that the process reading it is a new one. A notice
// conditioned on records is also a notice that never arrives - measured the same day, every call site of
// the record-reading path in this tree was a test.
//
// It lives in the centre because the sentence belongs to the agent adapter module: the interface side may not
// import internal/agent/pi (measured twice by TestPackageDependencyArrows). It travels the door a reader
// message travels, and it takes the owed cut-run notice with it, so one restart is not told twice.

// announceReboot wakes the conversation own session and puts the reboot sentence in front of its agent.
// An owed cut-run notice is spent here rather than left for the next reader prompt: the same restart
// reaches one agent once.
func (m *Manager) announceReboot(chatID int64, dir string) {
	ctx, cancel := context.WithTimeout(context.Background(), driveNoticeTimeout)
	defer cancel()
	m.stateMu.Lock()
	reason, owed := m.restartNotices[contract.ConversationIDFromInt64(chatID)]
	if owed {
		delete(m.restartNotices, contract.ConversationIDFromInt64(chatID))
	}
	m.stateMu.Unlock()
	// Row 4.5 of bridge-doors-and-session-handoff: the order one run placed for its own next session stands in the
	// record the agent keeps, and a bridge that died between the order and the act did not take it along. The wake-up
	// reads the record before any memory of this process, and where an order stands it carries that order out - the
	// conversation goes to a fresh process with the words its own session wrote, rather than waking onto the session
	// that ordered its own successor.
	if m.handOffStandingOrder(chatID) {
		log.Printf("pibot: reboot announcement for chat=%d carried out the order its session left standing, instead of waking the session that ordered it", chatID)
		return
	}
	if _, err := m.GetOrCreate(ctx, chatID, dir); err != nil {
		log.Printf("pibot: reboot announcement for chat=%d could not bring up its last working session: %v", chatID, err)
		if owed {
			m.stateMu.Lock()
			m.noteCutRunLocked(chatID, reason)
			m.stateMu.Unlock()
		}
		return
	}
	// Row 8.5 of carry-agent-questions-to-the-interface, in the shape the Master gave on 2026-11-06
	// («при просыпании проверять историю и смотреть, не осталось ли не отправленного репорта … остановки и
	// рестарты не должны стать медленнее»): the record the agent keeps about its own session says how its
	// last turn ended, and that fact outlives the process that wrote it. A turn the record shows closing
	// without the report its reader was owed is asked for that report, in the sentence the wording module
	// says that ending calls for; every other session hears the reboot sentence it heard before. The read
	// is one bounded tail of one file, for one chat, on the path that was going to start this session
	// anyway — nothing of it is on the way a stop or a drain travels.
	// The centre states which fact the woken agent is being told and what the record says about the turn
	// that ended; the sentence the agent reads is composed by the side that speaks its language, when the
	// prompt leaves (row 16.5). Every branch of the choice below is a purpose, not a wording.
	prompt := agent.Prompt{Purpose: agent.PurposeTellReboot, Reason: reason}
	ending, askedFromRecord := m.closingAskTheRecordOwes(ctx, chatID)
	if askedFromRecord {
		prompt.Ending = &agent.Ending{Reached: ending.Reached, StoppedOn: ending.Tool}
	}
	// A conversation whose own host ended by an accepted self-restart ask is woken with the ask itself, and
	// that comes before either sentence above. The reason it wins is that the reader is the one who asked, and
	// the words in the marker are his: the drive at the exit normally spends this debt a moment after the
	// death, and reaching here means the session came up another way first - by the next reader message, or
	// because that drive could not open the session and left the wake-up owed.
	if wake, owed := m.selfWakePromptFor(chatID, dir); owed {
		prompt = wake
	}
	// The prompt travels on an unbounded context of its own: the prompt opens a run, and a run must not die
	// when the helper that carried the notice finishes its own short job. A cancelled context here would end
	// the wake-up announcement the same way the live journal recorded a session dying at 16:58:36.
	if err := m.sendPromptPath(context.Background(), chatID, dir, prompt); err != nil {
		log.Printf("pibot: reboot announcement for chat=%d did not reach the agent: %v", chatID, err)
		return
	}
	if askedFromRecord {
		log.Printf("pibot: closing ask re-driven from the record chat=%d kind=%s stop=%q session=%s: owed=%v", chatID, ending.Reached, ending.Kind, m.LastSession(chatID), owed)
		return
	}
	log.Printf("pibot: reboot announced to chat=%d at the wake-up of its session: owed=%v", chatID, owed)
}

// closingAskTheRecordOwes asks the agent's own record what this conversation's final turn reached, and
// answers with the sentence the ending calls for. It is empty when nothing is owed: when the record's tail
// is not a turn that closed wordless, when this centre was never handed a reading of the records, when the
// read could not happen, or when the conversation has no session bound to it. Every one of those answers is
// the reboot sentence of before, because the ask improves a sentence that is already spoken rather than
// becoming something the wake-up cannot proceed without.
func (m *Manager) closingAskTheRecordOwes(ctx context.Context, chatID int64) (agent.TurnEnding, bool) {
	ref := agent.SessionRef(m.LastSession(chatID))
	if ref == "" {
		return agent.TurnEnding{}, false
	}
	ending, held, err := m.recordReading().TurnEnding(ctx, ref)
	if err != nil {
		log.Printf("pibot: the wake-up read of the session record of chat=%d could not be made: %v", chatID, err)
		return agent.TurnEnding{}, false
	}
	// The record is only an ask when it names how the turn ended: a record that stops mid-action says the
	// turn never reached an end, and a turn that never reached one never owed a report to ask for.
	if !held || ending.Reached == "" {
		return agent.TurnEnding{}, false
	}
	return ending, true
}

// driveNoticeTimeout bounds a notice drive: it is a fact being carried, not a task to finish, and a drive
// that cannot reach the session leaves the notice owed rather than spending it.
const driveNoticeTimeout = 45 * time.Second

// driveRestartNotice wakes the conversation own session and puts the restart notice in front of the agent.
// It lives in the centre on purpose: the wording the agent is spoken to belongs to the agent adapter
// module, and the interface side is not allowed to reach into the concrete agent side (measured twice today by
// TestPackageDependencyArrows). The notice is taken off the owed list before it is sent, so one restart is
// not told twice - once by this drive and again carried in front of the next reader prompt.
func (m *Manager) driveRestartNotice(chatID int64) {
	dir := m.LastDir(chatID)
	if dir == "" {
		log.Printf("pibot: restart notice for chat=%d is kept owed: this centre has no working directory bound to that conversation", chatID)
		return
	}
	m.stateMu.Lock()
	reason, owed := m.restartNotices[contract.ConversationIDFromInt64(chatID)]
	if !owed {
		m.stateMu.Unlock()
		return
	}
	delete(m.restartNotices, contract.ConversationIDFromInt64(chatID))
	m.stateMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), driveNoticeTimeout)
	defer cancel()
	if _, err := m.GetOrCreate(ctx, chatID, dir); err != nil {
		log.Printf("pibot: restart notice for chat=%d could not be driven: the session did not open (%v); the notice stays owed", chatID, err)
		m.stateMu.Lock()
		m.noteCutRunLocked(chatID, reason)
		m.stateMu.Unlock()
		return
	}
	// The fact is the cut turn and the reason it was cut; the words are the adapter's (row 16.5).
	prompt := agent.Prompt{Purpose: agent.PurposeTellCutRun, Reason: reason}
	if err := m.sendPromptPath(ctx, chatID, dir, prompt); err != nil {
		log.Printf("pibot: restart notice drive for chat=%d did not reach the agent: %v", chatID, err)
		return
	}
	log.Printf("pibot: restart notice driven to chat=%d at its session wake-up: %s", chatID, reason)
}

func (m *Manager) noteCutRunLocked(chatID int64, reason string) {
	if m.restartNotices == nil {
		m.restartNotices = map[contract.ConversationID]string{}
	}
	if _, owed := m.restartNotices[contract.ConversationIDFromInt64(chatID)]; owed {
		return
	}
	if strings.TrimSpace(reason) == "" {
		reason = "the daemon restarted while this conversation was working"
	}
	m.restartNotices[contract.ConversationIDFromInt64(chatID)] = reason
}

// takeRestartNotice returns the notice this conversation owes, and takes it off the list: one notice per
// cut run, not one per message.
func (m *Manager) takeRestartNotice(chatID int64) string {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	notice, owed := m.restartNotices[contract.ConversationIDFromInt64(chatID)]
	if !owed {
		return ""
	}
	delete(m.restartNotices, contract.ConversationIDFromInt64(chatID))
	return notice
}
