// Package ui declares what an interface layer is, without being one.
//
// This package names the concepts a presentation layer works with — a draft, a message the
// interface already produced, a screen, a pane, a button key, a row of a list, the shape of a
// run as a reader sees it — and the two seams around them: Host, what an interface may ask the
// centre for, and Presenter, what the centre may deliver to an interface. It declares no
// Telegram button, no agent command, no conversation registry, and no policy about what a
// reader is shown: the Telegram rendering is internal/ui/telegram's job when it exists, the
// agent's answers are an adapter's, and which streams to surface is the centre's policy.
//
// The dependency rule is the point of this package, not a side effect of it: go list -deps
// ./internal/ui shows contract and the standard library and nothing else, so a concept here
// cannot smuggle a piece of the harness or the Telegram client into a presentation. The test
// in this package enumerates the package's own imports and asserts it.
//
// The concepts are named after the shapes this tree already builds, because a concept invented
// away from the code it replaces is a concept nobody moves into. Each declaration says which
// today's shape it stands for and where the behaviour that shape carries will go.
package ui

import (
	"context"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// DraftRef is a handle to a draft the interface layer is showing. It is issued by the interface
// adapter and nothing may interpret it: what a draft id means is Telegram's business, and today
// the rule behind it is Telegram's — a draft id must be non-zero, updates that reuse the same id
// are animated in place, and a different id replaces the draft without animation.
//
// It stands for today's bot.draftID string, the one produced by newDraftID and the one the
// delivery ledger remembers in ledgerDraftRef.
type DraftRef string

// DraftKind says what a draft is in the act of being. This package names the type and no value:
// which kinds exist is decided by the interface adapter that has to render them, the same way
// agent.ThinkingLevel names a type whose values belong to an agent.
//
// Today the distinction is implicit in bot code paths — a draft that is streaming a run, a draft
// that is showing the "thinking" placeholder, a draft that has been left as the reader's last
// visible progress. Naming the type is what lets those paths disagree out loud instead of by
// accident.
type DraftKind string

// DraftUpdate is what the centre may hand an interface about one draft: which draft, what it is
// carrying, the blocks it should now show, and whether the reader may ask for the generation to
// stop. Telegram's own constraints ride on it and are the adapter's to honour — a draft is a
// temporary preview that has to be re-pushed to stay alive and must be finalised as a real
// message to persist, and a draft may not upload new files.
//
// It stands for today's draftState plus the saveDraft call that pushes it.
type DraftUpdate struct {
	Ref  DraftRef
	Kind DraftKind

	Blocks []contract.Block

	// CanEnd reports that this draft may offer the reader a way to end the generation. Telegram
	// calls this knob can_stop and answers a press with a stopped_message_generation update; the
	// wire spelling stays in the interface adapter that has to honour it, not in the shared concept.
	CanEnd bool
}

// MessageRef is a handle to a message the interface layer already delivered. It is issued by the
// interface adapter, and a layer that holds one may point at it — edit it, refer to it, replace
// it — but never read inside it.
//
// It stands for today's bot.sentMessage and openRun.lastMessage bookkeeping, which carries
// Telegram's own message id inside the bridge.
type MessageRef string

// Screen is one view a reader can be shown for one conversation: a menu, a list, a settings
// page. Name is what the interface calls it, not what a reader reads — the wording a screen is
// rendered with is the interface adapter's wording table.
//
// It stands for today's handful of ad hoc screens in the bridge: the start menu, the statusline
// menu and its element page, the detail menu and its per-stream page, the session list, the
// manage page.
type Screen struct {
	Name  string
	Title string
	Panes []Pane
}

// View is one thing a reader could be shown for a conversation, stated as state: the identity the
// interface maps to a screen of its own, whether this conversation can be shown that view right now,
// and - when it cannot - a code the interface words a reason with.
//
// It exists because ui.Screen is not an answer the centre may give: a Screen carries a Title and Panes
// of Rows, which are a sentence and a transport key, and the layer-boundaries spec gives both to the
// layer that shows them (a sentence shown to a user is the interface's, and a button key is minted
// where the transport's byte rules live). The centre answers which views a conversation is in a state
// to be shown, and the interface turns an identity into a screen.
type View struct {
	// ID is the identity of the view, from a vocabulary the centre declares and the interface's own
	// screen inventory is checked against, so neither side can drift into naming a screen the other
	// does not have.
	ID string

	// Available reports that nothing this centre holds excludes the view for this conversation.
	Available bool

	// Barrier is the centre's code for why the view is not on offer - the name of the state it lacks,
	// never a sentence. An empty Barrier with Available=false is a hole in the answer, not a default.
	Barrier string
}

// Pane is one section inside a screen: a titled run of rows, and whether the rows of this pane
// are buttons the reader can press. A screen is a list of panes because that is what today's
// keyboards actually are — a header line, a group of entries, and a row of navigation buttons.
type Pane struct {
	Title string
	Rows  []Row

	// Navigable reports that this pane carries the reader's way in or out, which a rendering
	// layer typically puts apart from the content rows.
	Navigable bool
}

// Row is one entry of a pane, as a reader sees it: a label, an optional short right-hand figure
// set, and the key its button carries if pressing it does something.
//
// A row never carries a path, a session file name, or anything else a callback key cannot
// legally hold: a Telegram button key is 1 to 64 bytes of UTF-8, which is why an over-long
// label has to be shortened and a pointer has to be an index into state the interface already
// holds.
type Row struct {
	Label  string
	Detail string
	Key    CallbackKey
}

// StatusSettings is what one conversation's status line is made of and how each part is set,
// answered by the centre out of the per-chat document it holds. It carries no button and no callback
// key on purpose: a key is the interface's own transport currency, and the names and the order here
// are the centre's vocabulary - which parts exist, whether each is shown, and whether it sits above
// or below the message.
type StatusSettings struct {
	Enabled  bool
	Elements []StatusElementState
}

// StatusElementState is one part of a status line and its two settings. The words in Name and
// Position are the centre's own, spelled the way the centre spells them, because a reader's change
// has to be handed back to the same centre that answered it.
type StatusElementState struct {
	Name     string
	Visible  bool
	Position string
}

// Menu is the set of commands a conversation can be offered, in the order a reader should see
// them, with the entry limit already applied by the interface layer that owns the limit.
//
// It stands for today's applyMenuCommands and agentCommandPresentation: the sanitising of a
// derived name, the dedupe that keeps two colliding agent commands instead of losing one, and
// the truncation Telegram's command-list limit forces are interface concerns, not agent ones.
type Menu struct {
	Entries []MenuEntry
}

// MenuEntry is one command a reader is offered: the name as a reader types it and the short
// description as a reader reads it. The command's origin — which agent exposed it and where the
// agent found it — stays with the agent adapter, which is why it is not here.
type MenuEntry struct {
	Name        string
	Description string
}

// CallbackKey is the value a button carries. It is opaque to the centre: the interface adapter
// builds it, owns its byte budget, and reads it back.
type CallbackKey string

// PressedIntent is what one of a reader's presses meant, stated as data the centre can act on: which
// part of the interface the control belonged to, and the item inside that part.
//
// The seam used to hand the centre a CallbackKey and ask what it meant, which it cannot do: a key is
// minted where the transport's byte rules live (1 to 64 bytes of UTF-8 in Telegram's case), and the
// spelling of one is the interface's to change. The intent is the other half - the meaning - and the
// owners whose meanings the centre holds are listed by the centre itself.
type PressedIntent struct {
	Owner CallbackOwner

	// Item is the thing inside that part this press is about, spelled in the owner's own shape. An
	// item the centre cannot read is reported, never repaired.
	Item string
}

// CallbackOwner says which part of the interface a key belongs to, so a key that arrives back can
// be routed without any other layer guessing what it meant. This package names the type and no
// value: the owners are the interface adapter's own screens.
type CallbackOwner string

// MarkupIntent is what an interface is trying to put in front of a reader — a screen, a menu, a
// confirmation — stated without any Telegram object. Rendering it into Telegram's keyboard and
// rich-message shapes is the interface adapter's job, and only its job.
type MarkupIntent struct {
	Screen  *Screen
	Menu    *Menu
	Rows    []Row
	Owner   CallbackOwner
	Replace bool
}

// RunView is one run as a reader sees it: which run it is, how far it has got, what the reader
// is being shown of it, and whether the reader can ask for it to end.
//
// It stands for what today's bridge composes out of manager events, draft state and openRun
// bookkeeping, and it is the value a presentation layer needs in order to stop reaching into run
// state it has no business reading.
type RunView struct {
	Run    contract.RunRef
	Kind   DraftKind
	Blocks []contract.Block
	Active bool
	CanEnd bool

	// Truncated reports that the reader is seeing less than the run produced, and why is the
	// centre's verbosity policy — which streams exist to show is decided elsewhere.
	Truncated bool
}

// SessionRow is one session in the list a conversation is shown, stated as state rather than as the
// line a reader reads: the identity the record carries, whether this is the session the conversation is
// on now, and what the agent side says about the session in its own bytes.
//
// The row used to carry a Label and a Summary, and it no longer does: the spec of this change gives a
// sentence shown to a user to the layer that shows it, and a button line - a clock glyph, the agent's
// name or the first message, the truncation, the order the two halves read - is a sentence. So the
// centre answers what a session is, and the interface layer words it. That is also the reason the
// agent's own title is carried unchanged: a name exactly as an agent program spells it is the agent
// adapter's answer, and no layer between them may improve its spelling.
type SessionRow struct {
	// Ref is the identity the store gave the record. The interface acts on it; no reader sees it.
	Ref string

	// Active reports that this is the session the conversation is answering in now.
	Active bool

	// Name is the agent's own title for the session, empty when it has none. An empty Name means
	// the agent was never given one, not that its name was cleared - the agent records that difference.
	Name string

	// FirstPrompt is the first thing a user said in that session, as the record holds it.
	FirstPrompt string

	// LastActiveAt is when the record last moved, as the record reports it.
	LastActiveAt time.Time

	// Turns and Waiting are the agent's own counts, carried for an interface that shows them.
	Turns   int
	Waiting int
}

// ModelRow is one model a reader could be told to run, in the agent's own identifiers.
//
// It is declared before any model menu exists in this tree, on purpose: the row carries an
// agent.ModelRef-shaped identity — provider and id as the agent names them, with the agent's own
// label for display — and a presentation layer must not be the place that constructs one. There
// is no model menu today, so nothing renders this yet, and that is stated instead of implied.
type ModelRow struct {
	Provider string
	ID       string
	Label    string

	// Current reports that this is what the conversation is answering with now.
	Current bool
}

// DetailRow is one verbosity choice a reader can make about a stream: the stream's name, the
// levels offered for it, and which one is in force.
//
// It stands for today's detailMenuKeyboard and detailLevelKeyboard over pi.DetailLevels, where
// the level names are the centre's own vocabulary and the reader's wording for them is the
// interface's.
type DetailRow struct {
	Stream string
	Levels []string
	Active string
}

// Host is what an interface layer may ask the centre for. It is the interface's side of the seam,
// declared now so the centre that answers it in group 5 is answering a written ask rather than
// whatever the bridge happened to reach for.
//
// Every ask here is about a conversation the centre owns or a run inside one. An interface never
// asks for an agent: it asks for what the centre already knows about the conversation the agent
// is serving.
type Host interface {
	// Screens answers which views this conversation can be shown right now, as identities with
	// availability and a reason code. It does not answer with ui.Screen: that type carries a title and
	// rows with keys, which are the interface's to word and mint.
	Screens(ctx context.Context, c contract.ConversationID) ([]View, error)

	// Menu answers which commands this conversation can be offered, with the interface's entry
	// limit already applied by whoever composes the answer.
	Menu(ctx context.Context, c contract.ConversationID) (Menu, error)

	// Sessions answers the sessions this conversation can be moved onto, as records rather than as
	// lines: identity, which one it is on now, and what the agent side says about each.
	Sessions(ctx context.Context, c contract.ConversationID) ([]SessionRow, error)

	// Details answers what this conversation can be made to show, stream by stream.
	Details(ctx context.Context, c contract.ConversationID) ([]DetailRow, error)

	// SetDetail changes how much of one stream this conversation shows.
	SetDetail(ctx context.Context, c contract.ConversationID, stream string, level string) error

	// StatusSettings answers what a conversation's status line is made of and which settings are in
	// force, part by part. The answer carries state only: no button, no callback key. A key is how an
	// interface hands a tap back to itself, and Telegram's rule - 1 to 64 bytes of UTF-8 - belongs to
	// the layer that owns the transport, so a centre that invented one would offer a key no tap could
	// ever answer, and the menu that offers these settings stays the interface's own composition.
	StatusSettings(ctx context.Context, c contract.ConversationID) (StatusSettings, error)

	// SetStatusEnabled switches a conversation's status line on or off.
	SetStatusEnabled(ctx context.Context, c contract.ConversationID, on bool) error

	// SetStatusElementVisibility changes whether one part of a conversation's status line is shown.
	// The name is one the centre holds: a name it does not know is refused with the names it does
	// state, so a setting cannot be kept under a spelling that happens to be free.
	SetStatusElementVisibility(ctx context.Context, c contract.ConversationID, element string, visible bool) error

	// SetStatusElementPosition moves one part of a conversation's status line above or below the
	// message. The position words are the centre's own, and an unknown one is refused with them.
	SetStatusElementPosition(ctx context.Context, c contract.ConversationID, element string, position string) error

	// Submit hands the centre what a reader said, with the media the reader attached already
	// resolved to handles an interface is allowed to hand over.
	Submit(ctx context.Context, c contract.ConversationID, text string, media []contract.MediaRef) error

	// EndRun asks the centre to stop what this conversation is generating.
	EndRun(ctx context.Context, c contract.ConversationID, run contract.RunRef) error

	// StartRun asks the centre to begin a new conversation turn of its own kind — today's /new.
	StartRun(ctx context.Context, c contract.ConversationID) error

	// Pressed hands the centre what a press meant, as data rather than as the key: the interface mints
	// and reads its own keys (their byte budget is the transport's rule), and the centre acts on the
	// meaning a press carried. It answers for the owners whose meaning it holds and refuses the rest by
	// name, so a press that means nothing to the centre is not absorbed into silence.
	Pressed(ctx context.Context, c contract.ConversationID, intent PressedIntent) error
}

// Host no longer carries an ask to drop one session by reference. It used to, and the ask was
// removed on the reader's decision rather than by a refactor: measured across the product, no
// screen mints such a control, no wording waits to show it, and the one removal a reader can ask
// for - a project's finished sessions - is already answered by the centre through its own port
// (manager.SessionCatalogReader.DeleteCompletedSessions). An ask with no control behind it is not a
// seam: it is a promise the interface cannot keep and the centre has nothing to answer, so the
// question went away instead of standing refused.

// Presenter is what the centre may deliver to an interface. It is the only direction in which
// presentation moves: the centre decides what a run produced and which of it a reader is shown,
// and the interface decides how that becomes something a reader can read.
//
// No method here takes a Telegram object, an agent value, or a piece of run state an interface
// has no business reading — a delivery is a view, and a view is already cut for a reader.
type Presenter interface {
	// ShowRun delivers the current shape of a run, in the cadence the interface layer owns.
	ShowRun(ctx context.Context, c contract.ConversationID, view RunView) error

	// ShowDraft delivers one draft update.
	ShowDraft(ctx context.Context, c contract.ConversationID, update DraftUpdate) error

	// EndDraft closes a draft, delivering what it stands for as a message when it has to persist.
	EndDraft(ctx context.Context, c contract.ConversationID, ref DraftRef, persist bool) error

	// ShowMessage delivers a message the centre has content for, and says whether it may notify.
	ShowMessage(ctx context.Context, c contract.ConversationID, text string, notify bool) error

	// ReplaceMessage delivers a new body for a message the interface already delivered.
	ReplaceMessage(ctx context.Context, c contract.ConversationID, at MessageRef, text string) error

	// ShowScreen delivers a screen to present.
	ShowScreen(ctx context.Context, c contract.ConversationID, screen Screen) error

	// ShowIntent delivers a markup intent the interface adapter renders in its own objects.
	ShowIntent(ctx context.Context, c contract.ConversationID, intent MarkupIntent) error

	// ShowRefusal tells a reader an action did not happen, carrying the reason the centre has;
	// the sentence a reader reads is built by the interface adapter, not here.
	ShowRefusal(ctx context.Context, c contract.ConversationID, reason string) error
}
