package telegram

import (
	"context"
	"log"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/ui"
)

// statusDoor and detailDoor are the halves of the centre's side of the seam this bridge asks a conversation's
// settings through (row 1.2 of the-bridge-asks-the-centre-where-it-asks-the-orchestration). They are not new
// capabilities: ui.Host already names these asks and manager.Centre already answers them out of the chat state
// and the verbosity store it holds. Naming them here is what lets the bridge hold the seam's own answer for one
// family of asks instead of the whole orchestration it is also handed, and lets a test be given exactly this
// half rather than a stand-in for everything the centre can do.
type statusDoor interface {
	StatusSettings(ctx context.Context, c contract.ConversationID) (ui.StatusSettings, error)
	SetStatusEnabled(ctx context.Context, c contract.ConversationID, on bool) error
	SetStatusElementVisibility(ctx context.Context, c contract.ConversationID, element string, visible bool) error
	SetStatusElementPosition(ctx context.Context, c contract.ConversationID, element string, position string) error
}

type detailDoor interface {
	Details(ctx context.Context, c contract.ConversationID) ([]ui.DetailRow, error)
	SetDetail(ctx context.Context, c contract.ConversationID, stream string, level string) error
}

// thinkingDoor is the reasoning-level half of the same seam: the levels the conversation's model accepts,
// the level the conversation is on, and the set carried to the agent in its own words. The centre answers
// both asks (manager.Centre.ThinkingChoice, SetThinkingLevel), so the screen reads the choice the live
// agent itself carries rather than a copy of it.
type thinkingDoor interface {
	ThinkingChoice(ctx context.Context, c contract.ConversationID) (manager.ThinkingChoice, error)
	SetThinkingLevel(ctx context.Context, c contract.ConversationID, level string) error
}

// commandDoor and workDoor are the next halves of the same seam (row 1.3 of
// the-bridge-asks-the-centre-where-it-asks-the-orchestration): what the agent said it can do in the project this
// conversation works in, whether that answer is held at all and how it is warmed or dropped, and which change the
// project's work stands on with how far its task rows have come.
//
// The command answer travels as the agent's own specification rather than as ui.MenuEntry, because this bridge
// curates the offer against the project root and against the kind of each command, and ui.MenuEntry carries only
// the name a reader types and the description the agent spells. The seam's ui-shaped answer for the same state
// stays ui.Host.Menu, and both are projections of one command answer rather than two answers.
type commandDoor interface {
	AgentCommands(ctx context.Context, c contract.ConversationID) ([]agent.CommandSpec, error)
	WarmCommands(ctx context.Context, c contract.ConversationID) error
	RefreshCommands(ctx context.Context, c contract.ConversationID) error
	HasCommands(ctx context.Context, c contract.ConversationID) (bool, error)
}

// workDoor answers the planning state of the project this conversation works in. The centre already answers it -
// manager.Centre.ChatWork - out of the bindings it holds and the reader of the planning directory the composition
// root hands it; this bridge was reaching the same decision through the orchestration's reader port.
type workDoor interface {
	ChatWork(ctx context.Context, c contract.ConversationID) (manager.WorkAnswer, error)
}

// publishedDoor answers what an extension published for this chat's status line. The centre holds it
// (internal/manager/published_status.go) between the record that published it and the message it is drawn into;
// this bridge asks once per composed message, the way it asks the work figures.
type publishedDoor interface {
	PublishedStatus(ctx context.Context, c contract.ConversationID) ([]manager.PublishedStatus, error)
}

// promptDoor is the run-control half of the same seam (row 1.4 of
// the-bridge-asks-the-centre-where-it-asks-the-orchestration): what a reader said, the stop he asked for, the
// compression he asked for, what the run of this conversation is doing, what became of his last message, and the
// letting-go of every run when the process is asked to stop.
//
// The directory a prompt runs in is not carried here: the centre decides it once, from the bindings it holds and
// the deployment default the composition root states through WithDefaultDir. The bridge used to carry its own
// copy of that default, which is the second answer this row removes.
type promptDoor interface {
	SendPrompt(ctx context.Context, c contract.ConversationID, text string, images []agent.Image, attachments []string) error
	CutRun(ctx context.Context, c contract.ConversationID, why string) manager.CutResult
	CompactRun(ctx context.Context, c contract.ConversationID, instruction string) error
	RunState(ctx context.Context, c contract.ConversationID) (string, error)
	LastPromptArrival(ctx context.Context, c contract.ConversationID) manager.PromptArrival
	CloseRuns(ctx context.Context)
	// AbortTurn is the drain's shape of a stop: end the turn this conversation's run is working on and answer
	// only with an error, which is all a drain can act on. CutRun above is the same mechanism wearing the
	// reader's face, because a reader's stop is owed a sentence about which of the four things happened.
	AbortTurn(ctx context.Context, c contract.ConversationID) error
}

// cadenceDoor, usageDoor, noticeDoor and projectDoor are the settings and registry halves of the same seam
// (row 1.6 of the-bridge-asks-the-centre-where-it-asks-the-orchestration): how this conversation's run is
// delivered, what its session has spent, the notice that a daemon restart cut its run, and which projects the
// agent side knows.
//
// DeliveryCadence takes no context on purpose: it is a read of state the centre keeps, asked at the moment a
// block or a menu is composed, and neither of those moments is inside a request being served.
type cadenceDoor interface {
	DeliveryCadence(c contract.ConversationID) (manager.Cadence, error)
	SetDeliveryCadence(ctx context.Context, c contract.ConversationID, mode string) error
}

type usageDoor interface {
	SessionUsage(c contract.ConversationID) (tokens int, window int, percent float64, err error)
	SessionTokenUse(c contract.ConversationID) (input int, output int, total int, err error)
}

type noticeDoor interface {
	NoteCutRun(ctx context.Context, c contract.ConversationID, reason string)
}

type projectDoor interface {
	ProjectList(ctx context.Context) ([]agent.ProjectMeta, error)
	MergedProjectList(ctx context.Context) ([]agent.ProjectMeta, error)
}

// chatSessionDoor, sessionStoreDoor, sessionRecordDoor and sessionNameDoor are the session half of the same
// seam (row 1.5 of the-bridge-asks-the-centre-where-it-asks-the-orchestration): which session a conversation
// works in and how it came to be on one, what the agent's store holds, and what the reader called the live
// session.
//
// The binding asks answer the fact the interface needs - the session started, or the reason it did not - rather
// than handing back a session handle, because only the centre knows which agent is live on one.
type chatSessionDoor interface {
	StartChatSession(ctx context.Context, c contract.ConversationID, dir string) error
	NewChatSession(ctx context.Context, c contract.ConversationID, dir string) error
	ReattachChatSession(ctx context.Context, c contract.ConversationID, dir string) error
	ReleaseChatSession(ctx context.Context, c contract.ConversationID) error
	MoveChatToSession(ctx context.Context, c contract.ConversationID, sessionPath string) error
	SetChatSessionDir(ctx context.Context, c contract.ConversationID, dir string) error
	RememberChatSession(c contract.ConversationID, dir string) error
	ChatWorkingDir(c contract.ConversationID) string
	ChatSessionBindings() []manager.PersistedChat
	LiveChatSessions() int
}

type sessionStoreDoor interface {
	ChatSessionPath(c contract.ConversationID) string
	ChatSessionTitle(c contract.ConversationID) string
	ClearFinishedSessions(dir string) (int, error)
	DeleteProject(dir string) (int, error)
}

type sessionRecordDoor interface {
	SessionRecords(ctx context.Context, dir string) ([]agent.SessionMeta, error)
	SessionRecord(ctx context.Context, ref agent.SessionRef) (agent.SessionMeta, error)
	SessionExchanges(ctx context.Context, ref agent.SessionRef, limit int) ([]agent.QAExchange, error)
}

type sessionNameDoor interface {
	NameChatSession(ctx context.Context, c contract.ConversationID, name string) (string, error)
	ChatSessionName(c contract.ConversationID) string
}

// dialogDoor and resumeDoor are the dialog and resume halves of the same seam (row 1.7 of
// the-bridge-asks-the-centre-where-it-asks-the-orchestration): what the reader answered a question with, which of
// his questions are still open, which question a previous process left unanswered, and how a run the drain ended
// is carried back onto its session.
//
// The two halves the bridge used to assert apart - the dialog door and the question memory of an unanswered
// question - are one door now, because a bridge that can answer but cannot remember re-asks a question it already
// asked.
type dialogDoor interface {
	AnswerQuestionChoice(c contract.ConversationID, token string, index int) bool
	RefuseQuestionAnswer(c contract.ConversationID, token string) bool
	AnswerOpenQuestion(c contract.ConversationID, value string) (manager.OpenDialog, bool)
	OpenQuestionCount(c contract.ConversationID) int
	OpenQuestionList(c contract.ConversationID) []manager.OpenDialog
	MarkQuestionShown(c contract.ConversationID, token string, onMessage string)
	TakeQuestionForReask(c contract.ConversationID) (manager.ReaskedDialog, bool)
}

type resumeDoor interface {
	ResumeRun(ctx context.Context, req agent.ResumeRequest) error
}

// centreSide is the whole of the centre's side of the seam this bridge asks through: the seam's own host asks plus
// every half declared above. The composition root hands one value that answers all of it - the centre it raised -
// and a bridge handed a value that answers less does not start, rather than discovering the gap when a reader asks.
type centreSide interface {
	ui.Host
	statusDoor
	detailDoor
	thinkingDoor
	commandDoor
	workDoor
	publishedDoor
	promptDoor
	cadenceDoor
	usageDoor
	noticeDoor
	projectDoor
	chatSessionDoor
	sessionStoreDoor
	sessionRecordDoor
	sessionNameDoor
	dialogDoor
	resumeDoor
}

// A centre that stops answering one of these halves stops this package compiling, instead of drifting back into
// whatever the bridge happens to hold.
var (
	_ statusDoor = ui.Host(nil)
	_ detailDoor = ui.Host(nil)
	_ centreSide = (*manager.Centre)(nil)
)

// statusSettings asks the centre, once, what this conversation's status line is made of. A centre that cannot
// answer costs the status line and nothing else: the message is still sent, and the log says why its parts are
// absent - which is what layer-boundaries requires of a capability that is not there.
func (b *Bot) statusSettings(ctx context.Context, chatID int64) (ui.StatusSettings, bool) {
	if b.statusline == nil {
		log.Printf("pibot: chat %d asks for a status line and this bridge was handed no status door; the parts stay out of the line", chatID)
		return ui.StatusSettings{}, false
	}
	settings, err := b.statusline.StatusSettings(ctx, chatRef(chatID))
	if err != nil {
		log.Printf("pibot: the centre could not answer chat %d's status line, so its messages carry no status parts: %v", chatID, err)
		return ui.StatusSettings{}, false
	}
	return settings, true
}

func statusElementVisible(settings ui.StatusSettings, name string) bool {
	element, ok := statusElement(settings, name)
	if !ok {
		return false
	}
	return element.Visible
}

func statusElementPosition(settings ui.StatusSettings, name string) string {
	element, ok := statusElement(settings, name)
	if !ok {
		return ""
	}
	return element.Position
}

func statusElement(settings ui.StatusSettings, name string) (ui.StatusElementState, bool) {
	for _, element := range settings.Elements {
		if element.Name == name {
			return element, true
		}
	}
	return ui.StatusElementState{}, false
}
