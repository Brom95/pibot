package pi

import (
	"context"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/manager"
)

// The agent-side ports, named after the capabilities the bridge actually asks through. They replace
// `Harness`, the single 40-member seam the bridge held: one port per capability, so whoever stands
// behind the bridge can be given only the capabilities a caller exercises, and a capability nobody
// asks through cannot hide as a member no call site has ever reached (the seam guard in
// internal/pi/harness_seam_test.go is what measured that five such members existed).
//
// Row 3.5 of the layered-module-architecture change. These stay here because the types they speak -
// Session, SessionEntry, AgentCommand, PersistedChat, manager.DetailLevels - are still this package's, and
// the guard forbids the layers below from importing it; 9.3 moves both the types and these ports out
// when the package itself goes away.

// PromptRunner is what the bridge asks when a reader's words have to reach an agent run, and when that run has to be stopped, compressed, described, or let go.
type PromptRunner interface {
	SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []agent.Image, attachments []string) error
	Abort(ctx context.Context, chatID int64) error
	// CutRun is the stop as the centre understands it: it ends the run this conversation is in and
	// answers which of the four things that turned out to be, because a reader's stop is owed a sentence
	// the bridge can prove. `Abort` is the same mechanism wearing the drain's face — it answers only with
	// an error, which is all a drain can act on.
	CutRun(ctx context.Context, chatID int64, why string) CutResult
	Compact(ctx context.Context, chatID int64, instruction string) error
	State(ctx context.Context, chatID int64) (string, error)
	// LastPromptArrival answers what became of the last reader message of this chat: it joined the run that
	// was already going, it waits for a run to end, or nothing of the sort is in flight. The bridge shows
	// that answer in the run's own footer (reader-text-steers-the-run row 3.2), which is why the port carries
	// a fact and not a sentence: the centre states which of the two happened, the interface words it (row 3.1).
	LastPromptArrival(chatID int64) PromptArrival
	CloseAll(ctx context.Context)
}

// ChatSessionBinder is what the bridge asks when a conversation has to be put onto an agent session, taken off one, moved to another, or remembered across a restart - including what the centre still remembers about which conversations are bound, and how many sessions are live under it.
type ChatSessionBinder interface {
	GetOrCreate(ctx context.Context, chatID int64, dir string) (*Session, error)
	Create(ctx context.Context, chatID int64, dir string) (*Session, error)
	SetDir(ctx context.Context, chatID int64, dir string) error
	LastDir(chatID int64) string
	Detach(ctx context.Context, chatID int64) error
	Reattach(ctx context.Context, chatID int64, dir string) (*Session, error)
	SetRegistered(chatID int64, dir string) error
	SwitchSession(ctx context.Context, chatID int64, sessionPath string) error
	PersistedChats() []PersistedChat
	SessionCount() int
}

// SessionNamer is what the bridge asks when the reader names the session this chat works in (row 13.4 of
// layered-module-architecture). It is its own port rather than another method on the catalog reader because
// naming is a write, and it is keyed by the chat rather than by the session record because a chat is what an
// interface layer holds: the centre answers it through the agent that is live in that session, and never by
// editing the record on disk.
//
// It stayed declared here after row 14.3 slice 1 tried to move it and measured the blockers: this door is
// keyed by a chat, the chat-to-session registry is the orchestration this package holds, and the abstraction
// refuses a method carrying the transport word "chat" (TestAbstractionNamesNoForeignProtocol in internal/agent,
// which also refuses the same concept being declared in two packages). The blockers are recorded in row 14.3 and
// in the new row 14.5, which names the split this package owes: the orchestration it holds and the pi-specific
// translation it holds are one package today.
// NameChatSession names the session a chat works in, or clears the name when name is empty, and reports the
// name the reader asked for. A chat with no session bound to it and a session no live conversation holds are
// both refused, because a name nothing can be shown for is worse than a refusal that says why.
type SessionNamer interface {
	NameChatSession(ctx context.Context, chatID int64, name string) (string, error)
	// ChatSessionName reports the name the record of the session this chat works in carries, and nothing
	// else: empty when it carries none or when the name was cleared. It is deliberately kept apart from the
	// display fallback - a reader asking whether a name exists must not be told a first message is one.
	ChatSessionName(chatID int64) string
}

// SessionCatalogReader is what the bridge asks when a reader chooses among sessions or projects: which exist, how they are named, what a finished one holds, and which completed ones
// may be deleted. The short key a session press carries is not here: mapping a session file to the key a button can carry is a Telegram fact, and it lives in the Telegram
// interface module (internal/ui/telegram), which is where the Master put it on 2026-11-03 - «короткие/длинные ключи разве не особенность именно транспортного уровня и конкретно
// телеграма? Значит в его модуле этот функционал и должен жить».
// What sits behind each member, after row 3.4: which sessions exist, what they are named and what a
// finished one holds is the agent store's reading (internal/agent/pi SessionStore, proven by its own
// tests there). What a session listing adds - which session a live conversation is on - and which
// sessions a deletion must spare are this centre's own knowledge.
//
// Three members this port used to declare are gone: asking which sessions a project holds, what one
// session is, and what a finished session holds is already declared in the core (agent.SessionCatalog:
// Sessions, SessionByRef, History), and the bridge asks them through that port now. A second
// declaration of the same capability under this package's own entry type is the coupling row 14.3 named
// - moving an import line only changes its spelling - so the listing entry type went with them.
//
// What stays here is what the core port cannot say yet, and each reason is written rather than assumed:
// LastSession and SessionName are keyed by a chat, and the chat-to-session registry is the orchestration
// this package holds (row 14.5 is what moves it, and row 14.3 slice 1 measured the blockers);
// DeleteCompletedSessions is scoped to the project directory the reader chose on the screen, while
// agent.SessionCatalog.ClearSettled is scoped to a conversation, and a screen that deletes the project
// you were browsing cannot be served by a door that only knows the project you are working in.
type SessionCatalogReader interface {
	LastSession(chatID int64) string
	SessionName(chatID int64) string
	DeleteCompletedSessions(projectDir string) (int, error)
}

// RestartNoticeCarrier is what the bridge asks when its own records say a daemon restart cut a
// conversation's run (row 12.7 of layered-module-architecture). The bridge knows which conversations were
// cut because it holds the run records; the centre carries that fact once to the agent of the session - in
// the agent adapter's own words, because pi does not keep the cut turn in the record a reopened session
// reads (docs/message-types.md: a pending assistant message is not persisted) - and never as a message to
// the chat.
type RestartNoticeCarrier interface {
	NoteCutRun(chatID int64, reason string)
}

// VerbositySettings is what the bridge asks for how much of each run stream this conversation shows.
type VerbositySettings interface {
	DetailLevels(chatID int64) manager.DetailLevels
	SetDetailLevel(chatID int64, stream string, level manager.DetailLevel)
}

// StatuslineSettings is what the bridge asks for the values behind a conversation's status line - whether it shows, which parts of it show, and where each part sits. The words a reader taps with belong to the interface layer; these are the settings behind them.
type StatuslineSettings interface {
	StatusLineEnabled(chatID int64) bool
	// SetStatusLineEnabled stores the state the statusline switch of the settings menu shows. The port read
	// the state without a way to write it, which is how a switch that named a state ended up unable to change
	// one (change every-menu-redrawn-in-its-message, row 1.4).
	SetStatusLineEnabled(chatID int64, enabled bool) error
	StatusLineOption(chatID int64, option string) bool
	SetStatusLineOption(chatID int64, option string, enabled bool) error
	StatusLineVisibility(chatID int64, element string) bool
	SetStatusLineVisibility(chatID int64, element string, visible bool) error
	StatusLinePosition(chatID int64, element string) string
	SetStatusLinePosition(chatID int64, element string, position string) error
}

// StreamCadenceSettings is what the bridge asks for the way one chat wants its run delivered: every
// finalised block as a message of its own, or the blocks gathered into 30-second windows. The words a
// reader taps with belong to the interface layer; these are the values behind them.
type StreamCadenceSettings interface {
	CadenceMode(chatID int64) manager.Cadence
	SetCadenceMode(chatID int64, mode string) error
}

// UsageReader is what the bridge asks for the size of what a session has already spent and how close that leaves the model's window.
type UsageReader interface {
	SessionTokenStats(chatID int64) (input int, output int, total int)
	SessionContextUsage(chatID int64) (tokens int, window int, percent float64)
}

// CommandWarmer is what the bridge asks for the commands an agent said it can do in the project a conversation works in, for warming them before a menu is offered, for dropping a cached answer so it is asked again, and for whether a real answer is held at all.
type CommandWarmer interface {
	AgentCommands(ctx context.Context, chatID int64) ([]AgentCommand, error)
	RefreshAgentCommands(ctx context.Context, chatID int64) error
	WarmAgentCommands(ctx context.Context, chatID int64) error
	HasAgentCommands(chatID int64) bool
}

// The compile-time half: a Manager that stops answering one of the ports the bridge asks
// through stops compiling, rather than losing a capability in front of a reader.
var (
	_ PromptRunner         = (*Manager)(nil)
	_ DialogDoor           = (*Manager)(nil)
	_ ChatSessionBinder    = (*Manager)(nil)
	_ SessionCatalogReader = (*Manager)(nil)
	_ SessionNamer         = (*Manager)(nil)
	_ agent.ProjectSource  = (*Manager)(nil)
	_ VerbositySettings    = (*Manager)(nil)
	_ StatuslineSettings   = (*Manager)(nil)
	_ UsageReader          = (*Manager)(nil)
	_ CommandWarmer        = (*Manager)(nil)
)
