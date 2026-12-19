package manager

import (
	"github.com/brom/pibot/internal/agent"
)

// The agent-side ports, named after the capabilities the bridge actually asks through. They replace
// `Harness`, the single 40-member seam the bridge held: one port per capability, so whoever stands
// behind the bridge can be given only the capabilities a caller exercises, and a capability nobody
// asks through cannot hide as a member no call site has ever reached (the seam guard in
// internal/pi/harness_seam_test.go is what measured that five such members existed).
//
// Row 3.5 of the layered-module-architecture change, and row 16.13 moved the code that speaks them
// into this package. The types they speak - Session, PersistedChat, DetailLevels - are the centre's
// own; the command vocabulary is not: the commands travel as agent.CommandSpec, the core's words,
// because an interface that shows a command sends the agent's own words back (row 16.8).

// ChatSessionBinder is what the bridge asks when a conversation has to be put onto an agent session, taken off one, moved to another, or remembered across a restart - including what the centre still remembers about which conversations are bound, and how many sessions are live under it.
// ChatSessionBinder is gone (row 1.5 of the-bridge-asks-the-centre-where-it-asks-the-orchestration): putting a
// conversation onto a session, moving it to another one, remembering it across a restart and counting the live
// sessions are asked of the centre through its own asks, and the centre reaches the registry through
// chatSessionBinding (centre_chat_sessions.go). A port the interface side no longer asks through is a capability of
// nobody, and TestTheBridgeAsksOnlyWhatItsPortsDeclare is what says so.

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
// SessionNamer is gone (row 1.5 of the-bridge-asks-the-centre-where-it-asks-the-orchestration): the name a reader
// gives the session a conversation works in is asked of the centre, which reaches the pair through
// sessionNamerDoor (centre_chat_sessions.go). What stays true is what row 14.3 measured: the pair is keyed by a
// chat, the chat-to-session registry is this package's, and the abstraction refuses a method carrying the
// transport word "chat" - which is why the ask crosses the seam rather than moving into the core.

// SessionCatalogReader is what the bridge asks when a reader chooses among sessions or projects: which exist, how they are named, what a finished one holds, and which completed ones
// may be deleted. The short key a session press carries is not here: mapping a session file to the key a button can carry is a Telegram fact, and it lives in the Telegram
// interface module (internal/ui/telegram), which is where the Master put it on 2026-11-03 - «aren't short/long keys a feature of the transport level specifically and of telegram
// in particular? Then in its module this functionality must live».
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
// SessionCatalogReader is gone (row 1.5 of the-bridge-asks-the-centre-where-it-asks-the-orchestration): the record
// a conversation's session stands on, what the reader called it, and the sweep of settled records of a project
// directory are asked of the centre, which reaches them through sessionStoreReader (centre_chat_sessions.go). The
// reasons those three could not move into the core are unchanged from row 3.4: two are keyed by a chat, and
// agent.SessionCatalog.ClearSettled is scoped to a conversation while the project screen deletes the project you
// were browsing.

// RestartNoticeCarrier is what the bridge asks when its own records say a daemon restart cut a
// conversation's run (row 12.7 of layered-module-architecture). The bridge knows which conversations were
// cut because it holds the run records; the centre carries that fact once to the agent of the session - in
// the agent adapter's own words, because pi does not keep the cut turn in the record a reopened session
// reads (docs/message-types.md: a pending assistant message is not persisted) - and never as a message to
// the chat.
// RestartNoticeCarrier is gone (row 1.6 of the-bridge-asks-the-centre-where-it-asks-the-orchestration): the bridge
// says which conversations a restart cut, and the centre carries that fact once to the agent of the session
// through its own NoteCutRun ask, reaching the carrier through restartNoticeCarrier (centre_settings.go).

// UsageReader is gone (row 1.6 of the-bridge-asks-the-centre-where-it-asks-the-orchestration): what a session has
// spent is asked of the centre through SessionUsage and SessionTokenUse, and the centre answers it from the session
// reader it already holds. TestTheBridgeAsksOnlyWhatItsPortsDeclare is what noticed that no call site asked it.

// The compile-time half: a Manager that stops answering one of the ports the bridge asks
// through stops compiling, rather than losing a capability in front of a reader. The asks row 1.5 and row 1.6 moved
// onto the centre are asserted over Manager in centre_chat_sessions.go and centre_settings.go, where their doors
// are now declared.
var (
	_ VerbositySettings     = (*Manager)(nil)
	_ StatuslineSettings    = (*Manager)(nil)
	_ StreamCadenceSettings = (*Manager)(nil)
	_ DialogDoor            = (*Manager)(nil)
	_ agent.ProjectSource   = (*Manager)(nil)
)
