package telegram

import (
	"context"
	"fmt"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/ui"
)

// The per-port stand-ins a bridge test can be given. The shared record (stubAgent, renamed from the
// bridge's old stubAgent) holds the state a test asserts against; each capability is answered by a
// distinct wrapper type over that record, so a test can hand the bridge exactly the capabilities its
// stub implements and leave a port nil when the point of the test is that the capability is absent -
// which is what row 3.5 exists to make possible, and what the old single god-seam forced every test to
// fake whether it wanted to or not.
type stubPorts struct {
	prompts     promptDoor
	sessions    chatSessionDoor
	catalog     sessionStoreDoor
	catalogRead sessionRecordDoor
	naming      sessionNameDoor
	verbosity   detailDoor
	statusline  statusDoor
	cadence     cadenceDoor
	usage       usageDoor
	notices     noticeDoor
	projects    projectDoor
	commands    commandDoor
}

// statuslinePorts and verbosityPorts are the centre's own names for the settings the bridge now asks through
// the seam. Most of this package's harnesses keep movable state under those older names, and the adapters
// below are how such a harness is read through the ask the bridge actually makes: the harness's own override is
// what the bridge reaches, rather than a copy promoted out of an embedded stand-in (row 1.2 of
// the-bridge-asks-the-centre-where-it-asks-the-orchestration).
type statuslinePorts interface {
	StatusLineEnabled(chatID int64) bool
	StatusLineVisibility(chatID int64, element string) bool
	StatusLinePosition(chatID int64, element string) string
	SetStatusLineEnabled(chatID int64, enabled bool) error
	SetStatusLineVisibility(chatID int64, element string, visible bool) error
	SetStatusLinePosition(chatID int64, element string, position string) error
}

type verbosityPorts interface {
	DetailLevels(chatID int64) manager.DetailLevels
	SetDetailLevel(chatID int64, stream string, level manager.DetailLevel)
}

// seamSettings answers the seam's status door over a stand-in that keeps the state under the centre's names. It
// stores nothing of its own: every ask is handed on, with the conversation identity turned back into the chat
// number these stand-ins are keyed by.
type seamSettings struct{ ports statuslinePorts }

func (s seamSettings) StatusSettings(_ context.Context, c contract.ConversationID) (ui.StatusSettings, error) {
	chatID, _ := c.Int64()
	settings := ui.StatusSettings{Enabled: s.ports.StatusLineEnabled(chatID)}
	for _, element := range manager.StatusElements() {
		name := string(element)
		settings.Elements = append(settings.Elements, ui.StatusElementState{
			Name:     name,
			Visible:  s.ports.StatusLineVisibility(chatID, name),
			Position: s.ports.StatusLinePosition(chatID, name),
		})
	}
	return settings, nil
}

func (s seamSettings) SetStatusEnabled(_ context.Context, c contract.ConversationID, on bool) error {
	chatID, _ := c.Int64()
	return s.ports.SetStatusLineEnabled(chatID, on)
}

func (s seamSettings) SetStatusElementVisibility(_ context.Context, c contract.ConversationID, element string, visible bool) error {
	chatID, _ := c.Int64()
	return s.ports.SetStatusLineVisibility(chatID, element, visible)
}

func (s seamSettings) SetStatusElementPosition(_ context.Context, c contract.ConversationID, element string, position string) error {
	chatID, _ := c.Int64()
	return s.ports.SetStatusLinePosition(chatID, element, position)
}

// seamDetails answers the seam's verbosity door the same way.
type seamDetails struct{ ports verbosityPorts }

func (s seamDetails) Details(_ context.Context, c contract.ConversationID) ([]ui.DetailRow, error) {
	chatID, _ := c.Int64()
	levels := s.ports.DetailLevels(chatID)
	offered := []string{string(manager.DetailOff), string(manager.DetailSummary), string(manager.DetailFull)}
	return []ui.DetailRow{
		{Stream: string(manager.StreamThinking), Levels: offered, Active: string(levels.Thinking)},
		{Stream: string(manager.StreamToolAction), Levels: offered, Active: string(levels.ToolAction)},
	}, nil
}

func (s seamDetails) SetDetail(_ context.Context, c contract.ConversationID, stream string, level string) error {
	chatID, _ := c.Int64()
	parsed, ok := manager.DetailLevelFromString(level)
	if !ok {
		return fmt.Errorf("the verbosity stand-in was handed a level it does not name: %q", level)
	}
	s.ports.SetDetailLevel(chatID, stream, parsed)
	return nil
}

// seamCadence, seamUsage, seamNotices and seamProjects answer the seam's settings and registry doors over a
// stand-in that keeps the orchestration's older shapes (row 1.6 of
// the-bridge-asks-the-centre-where-it-asks-the-orchestration).
type seamCadence struct{ ports manager.StreamCadenceSettings }

func (s seamCadence) DeliveryCadence(c contract.ConversationID) (manager.Cadence, error) {
	chatID, _ := c.Int64()
	return s.ports.CadenceMode(chatID), nil
}

func (s seamCadence) SetDeliveryCadence(_ context.Context, c contract.ConversationID, mode string) error {
	chatID, _ := c.Int64()
	return s.ports.SetCadenceMode(chatID, mode)
}

// usagePort is the orchestration's own shape of the session's figures, kept here because the manager no longer
// declares it as a port of the bridge (row 1.6 of
// the-bridge-asks-the-centre-where-it-asks-the-orchestration): the stand-ins keep answering it, and seamUsage is
// what turns their answer into the seam's ask.
type usagePort interface {
	SessionTokenStats(chatID int64) (input int, output int, total int)
	SessionContextUsage(chatID int64) (tokens int, window int, percent float64)
}

type seamUsage struct{ ports usagePort }

func (s seamUsage) SessionUsage(c contract.ConversationID) (int, int, float64, error) {
	chatID, _ := c.Int64()
	tokens, window, percent := s.ports.SessionContextUsage(chatID)
	return tokens, window, percent, nil
}

func (s seamUsage) SessionTokenUse(c contract.ConversationID) (int, int, int, error) {
	chatID, _ := c.Int64()
	input, output, total := s.ports.SessionTokenStats(chatID)
	return input, output, total, nil
}

type seamNotices struct{ ports noticePort }

func (s seamNotices) NoteCutRun(_ context.Context, c contract.ConversationID, reason string) {
	if chatID, ok := c.Int64(); ok {
		s.ports.NoteCutRun(chatID, reason)
	}
}

type seamProjects struct{ source agent.ProjectSource }

func (s seamProjects) ProjectList(ctx context.Context) ([]agent.ProjectMeta, error) {
	return s.source.Projects(ctx)
}

func (s seamProjects) MergedProjectList(ctx context.Context) ([]agent.ProjectMeta, error) {
	return s.source.MergedProjects(ctx)
}

// promptPorts is the orchestration's own shape of the prompt path - the same methods the deleted PromptRunner
// port declared - so a harness that answers them keeps answering them, and seamPrompts is the ask the bridge
// now makes (row 1.4 of the-bridge-asks-the-centre-where-it-asks-the-orchestration).
type promptPorts interface {
	SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []agent.Image, attachments []string) error
	Abort(ctx context.Context, chatID int64) error
	CutRun(ctx context.Context, chatID int64, why string) manager.CutResult
	Compact(ctx context.Context, chatID int64, instruction string) error
	State(ctx context.Context, chatID int64) (string, error)
	LastPromptArrival(chatID int64) manager.PromptArrival
	CloseAll(ctx context.Context)
}

// seamPrompts answers the seam's prompt door over a stand-in that keeps the older shape. The project directory
// is not carried through: the stand-in reads it from the same state it is keyed by, which is what the centre's
// own answer does.
type seamPrompts struct{ ports promptPorts }

func (s seamPrompts) SendPrompt(ctx context.Context, c contract.ConversationID, text string, images []agent.Image, attachments []string) error {
	chatID, _ := c.Int64()
	return s.ports.SendPrompt(ctx, chatID, "", text, images, attachments)
}

func (s seamPrompts) AbortTurn(ctx context.Context, c contract.ConversationID) error {
	chatID, _ := c.Int64()
	return s.ports.Abort(ctx, chatID)
}

func (s seamPrompts) CutRun(ctx context.Context, c contract.ConversationID, why string) manager.CutResult {
	chatID, _ := c.Int64()
	return s.ports.CutRun(ctx, chatID, why)
}

func (s seamPrompts) CompactRun(ctx context.Context, c contract.ConversationID, instruction string) error {
	chatID, _ := c.Int64()
	return s.ports.Compact(ctx, chatID, instruction)
}

func (s seamPrompts) RunState(ctx context.Context, c contract.ConversationID) (string, error) {
	chatID, _ := c.Int64()
	return s.ports.State(ctx, chatID)
}

func (s seamPrompts) LastPromptArrival(_ context.Context, c contract.ConversationID) manager.PromptArrival {
	chatID, _ := c.Int64()
	return s.ports.LastPromptArrival(chatID)
}

func (s seamPrompts) CloseRuns(ctx context.Context) { s.ports.CloseAll(ctx) }

// commandPorts and workReader are the centre's own names for the command answer and for a chat's work state.
// Like the statusline ports above, they are how a harness that keeps its state under those names is read through
// the ask the bridge now makes.
type commandPorts interface {
	AgentCommands(ctx context.Context, chatID int64) ([]agent.CommandSpec, error)
	RefreshAgentCommands(ctx context.Context, chatID int64) error
	WarmAgentCommands(ctx context.Context, chatID int64) error
	HasAgentCommands(chatID int64) bool
}

type workReader interface {
	WorkForChat(chatID int64) (manager.WorkAnswer, error)
}

// seamCommands answers the seam's command door over a stand-in that keeps the answer under those names.
type seamCommands struct{ ports commandPorts }

func (s seamCommands) AgentCommands(ctx context.Context, c contract.ConversationID) ([]agent.CommandSpec, error) {
	chatID, _ := c.Int64()
	return s.ports.AgentCommands(ctx, chatID)
}

func (s seamCommands) WarmCommands(ctx context.Context, c contract.ConversationID) error {
	chatID, _ := c.Int64()
	return s.ports.WarmAgentCommands(ctx, chatID)
}

func (s seamCommands) RefreshCommands(ctx context.Context, c contract.ConversationID) error {
	chatID, _ := c.Int64()
	return s.ports.RefreshAgentCommands(ctx, chatID)
}

func (s seamCommands) HasCommands(_ context.Context, c contract.ConversationID) (bool, error) {
	chatID, _ := c.Int64()
	return s.ports.HasAgentCommands(chatID), nil
}

// seamWork answers the seam's work door over a stand-in that keeps the answer under the older name.
type seamWork struct{ ports workReader }

func (s seamWork) ChatWork(_ context.Context, c contract.ConversationID) (manager.WorkAnswer, error) {
	chatID, _ := c.Int64()
	return s.ports.WorkForChat(chatID)
}

// seamStandIn answers the seam's two settings doors the way a chat that chose nothing does. wireAllPorts falls
// back to it for the harnesses that stand only for the dialog half of the centre, so a test that is not about
// settings does not have to write an answer for them.
type seamStandIn struct{}

func (seamStandIn) StatusSettings(context.Context, contract.ConversationID) (ui.StatusSettings, error) {
	return ui.StatusSettings{}, nil
}

func (seamStandIn) SetStatusEnabled(context.Context, contract.ConversationID, bool) error { return nil }

func (seamStandIn) SetStatusElementVisibility(context.Context, contract.ConversationID, string, bool) error {
	return nil
}

func (seamStandIn) SetStatusElementPosition(context.Context, contract.ConversationID, string, string) error {
	return nil
}

func (seamStandIn) Details(_ context.Context, _ contract.ConversationID) ([]ui.DetailRow, error) {
	offered := []string{string(manager.DetailOff), string(manager.DetailSummary), string(manager.DetailFull)}
	return []ui.DetailRow{
		{Stream: string(manager.StreamThinking), Levels: offered, Active: string(manager.DetailOff)},
		{Stream: string(manager.StreamToolAction), Levels: offered, Active: string(manager.DetailSummary)},
	}, nil
}

func (seamStandIn) SetDetail(context.Context, contract.ConversationID, string, string) error {
	return nil
}

func (seamStandIn) AgentCommands(context.Context, contract.ConversationID) ([]agent.CommandSpec, error) {
	return nil, nil
}

func (seamStandIn) WarmCommands(context.Context, contract.ConversationID) error    { return nil }
func (seamStandIn) RefreshCommands(context.Context, contract.ConversationID) error { return nil }

func (seamStandIn) HasCommands(context.Context, contract.ConversationID) (bool, error) {
	return false, nil
}

func (seamStandIn) ChatWork(context.Context, contract.ConversationID) (manager.WorkAnswer, error) {
	return manager.WorkAnswer{None: true}, nil
}

func (seamStandIn) SendPrompt(context.Context, contract.ConversationID, string, []agent.Image, []string) error {
	return nil
}

func (seamStandIn) AbortTurn(context.Context, contract.ConversationID) error { return nil }

func (seamStandIn) CutRun(context.Context, contract.ConversationID, string) manager.CutResult {
	return manager.CutResult{Outcome: manager.CutNothingInFlight}
}

func (seamStandIn) CompactRun(context.Context, contract.ConversationID, string) error { return nil }

func (seamStandIn) RunState(context.Context, contract.ConversationID) (string, error) { return "", nil }

func (seamStandIn) LastPromptArrival(context.Context, contract.ConversationID) manager.PromptArrival {
	return manager.ArrivalNone
}

func (seamStandIn) CloseRuns(context.Context) {}

func (seamStandIn) DeliveryCadence(contract.ConversationID) (manager.Cadence, error) {
	return manager.CadenceDefault, nil
}

func (seamStandIn) SetDeliveryCadence(context.Context, contract.ConversationID, string) error {
	return nil
}

func (seamStandIn) SessionUsage(contract.ConversationID) (int, int, float64, error) {
	return 0, 0, 0, nil
}
func (seamStandIn) SessionTokenUse(contract.ConversationID) (int, int, int, error) {
	return 0, 0, 0, nil
}

func (seamStandIn) NoteCutRun(context.Context, contract.ConversationID, string) {}

func (seamStandIn) ProjectList(context.Context) ([]agent.ProjectMeta, error) { return nil, nil }
func (seamStandIn) MergedProjectList(context.Context) ([]agent.ProjectMeta, error) {
	return nil, nil
}

type stubRuns struct{ *stubAgent }
type stubSessions struct{ *stubAgent }
type stubCatalog struct{ *stubAgent }
type stubProjects struct{ *stubAgent }
type stubVerbosity struct{ *stubAgent }
type stubStatusline struct{ *stubAgent }
type stubCadence struct{ *stubAgent }
type stubUsage struct{ *stubAgent }
type stubCommands struct{ *stubAgent }

type stubNotices struct{ *stubAgent }

// allPorts is any stand-in that answers every capability the bridge declares - the harnesses some
// tests already had, which implemented the whole old seam and now implement its seven ports instead.
// stubAgent carries the centre's restart-notice door (row 12.7) because the bridge asks it through
// pi.RestartNoticeCarrier, and every stand-in the bridge tests run against is given the same answer.
func (f *stubAgent) NoteCutRun(chatID int64, reason string) {
	if f.cutRuns == nil {
		f.cutRuns = map[int64]string{}
	}
	f.cutRuns[chatID] = reason
}

// chatBindingPort, sessionStorePort, sessionNamerPort and noticePort are the orchestration's own shapes of the
// session and notice answers, kept here as test shapes because the manager retired those ports (row 1.5 and row
// 1.6 of the-bridge-asks-the-centre-where-it-asks-the-orchestration): the harnesses still keep their state under
// those names, and the seam adapters below are what turn a harness answer into the ask the bridge now makes of
// the centre.
type chatBindingPort interface {
	GetOrCreate(ctx context.Context, chatID int64, dir string) (*manager.Session, error)
	Create(ctx context.Context, chatID int64, dir string) (*manager.Session, error)
	SetDir(ctx context.Context, chatID int64, dir string) error
	LastDir(chatID int64) string
	Detach(ctx context.Context, chatID int64) error
	Reattach(ctx context.Context, chatID int64, dir string) (*manager.Session, error)
	SetRegistered(chatID int64, dir string) error
	SwitchSession(ctx context.Context, chatID int64, sessionPath string) error
	PersistedChats() []manager.PersistedChat
	SessionCount() int
}

type sessionStorePort interface {
	LastSession(chatID int64) string
	SessionName(chatID int64) string
	DeleteCompletedSessions(projectDir string) (int, error)
	DeleteProject(projectDir string) (int, error)
}

type sessionNamerPort interface {
	NameChatSession(ctx context.Context, chatID int64, name string) (string, error)
	ChatSessionName(chatID int64) string
}

type noticePort interface {
	NoteCutRun(chatID int64, reason string)
}

// seamChatSessions, seamSessionStore, seamSessionRecords and seamSessionNames are the seam's shape of the session
// half (row 1.5). A stand-in is asked the conversation question and answers the chat question it already knows.
type seamChatSessions struct{ ports chatBindingPort }

func (s seamChatSessions) StartChatSession(ctx context.Context, c contract.ConversationID, dir string) error {
	chatID, _ := c.Int64()
	_, err := s.ports.GetOrCreate(ctx, chatID, dir)
	return err
}

func (s seamChatSessions) NewChatSession(ctx context.Context, c contract.ConversationID, dir string) error {
	chatID, _ := c.Int64()
	_, err := s.ports.Create(ctx, chatID, dir)
	return err
}

func (s seamChatSessions) ReattachChatSession(ctx context.Context, c contract.ConversationID, dir string) error {
	chatID, _ := c.Int64()
	_, err := s.ports.Reattach(ctx, chatID, dir)
	return err
}

func (s seamChatSessions) ReleaseChatSession(ctx context.Context, c contract.ConversationID) error {
	chatID, _ := c.Int64()
	return s.ports.Detach(ctx, chatID)
}

func (s seamChatSessions) MoveChatToSession(ctx context.Context, c contract.ConversationID, sessionPath string) error {
	chatID, _ := c.Int64()
	return s.ports.SwitchSession(ctx, chatID, sessionPath)
}

func (s seamChatSessions) SetChatSessionDir(ctx context.Context, c contract.ConversationID, dir string) error {
	chatID, _ := c.Int64()
	return s.ports.SetDir(ctx, chatID, dir)
}

func (s seamChatSessions) RememberChatSession(c contract.ConversationID, dir string) error {
	chatID, _ := c.Int64()
	return s.ports.SetRegistered(chatID, dir)
}

func (s seamChatSessions) ChatWorkingDir(c contract.ConversationID) string {
	chatID, _ := c.Int64()
	return s.ports.LastDir(chatID)
}

func (s seamChatSessions) ChatSessionBindings() []manager.PersistedChat {
	return s.ports.PersistedChats()
}
func (s seamChatSessions) LiveChatSessions() int { return s.ports.SessionCount() }

type seamSessionStore struct{ ports sessionStorePort }

func (s seamSessionStore) ChatSessionPath(c contract.ConversationID) string {
	chatID, _ := c.Int64()
	return s.ports.LastSession(chatID)
}

func (s seamSessionStore) ChatSessionTitle(c contract.ConversationID) string {
	chatID, _ := c.Int64()
	return s.ports.SessionName(chatID)
}

func (s seamSessionStore) ClearFinishedSessions(dir string) (int, error) {
	return s.ports.DeleteCompletedSessions(dir)
}

func (s seamSessionStore) DeleteProject(dir string) (int, error) {
	return s.ports.DeleteProject(dir)
}

type seamSessionRecords struct{ catalog agent.SessionCatalog }

func (s seamSessionRecords) SessionRecords(ctx context.Context, dir string) ([]agent.SessionMeta, error) {
	return s.catalog.Sessions(ctx, dir)
}

func (s seamSessionRecords) SessionRecord(ctx context.Context, ref agent.SessionRef) (agent.SessionMeta, error) {
	return s.catalog.SessionByRef(ctx, ref)
}

func (s seamSessionRecords) SessionExchanges(ctx context.Context, ref agent.SessionRef, limit int) ([]agent.QAExchange, error) {
	return s.catalog.History(ctx, ref, limit)
}

type seamSessionNames struct{ ports sessionNamerPort }

func (s seamSessionNames) NameChatSession(ctx context.Context, c contract.ConversationID, name string) (string, error) {
	chatID, _ := c.Int64()
	return s.ports.NameChatSession(ctx, chatID, name)
}

func (s seamSessionNames) ChatSessionName(c contract.ConversationID) string {
	chatID, _ := c.Int64()
	return s.ports.ChatSessionName(chatID)
}

type allPorts interface {
	// promptPorts stands where manager.PromptRunner used to: the harnesses that record a prompt, a
	// cut or a state answer it under the orchestration's own shape, and seamPrompts is the ask the bridge makes
	// of them now (row 1.4 of the-bridge-asks-the-centre-where-it-asks-the-orchestration).
	promptPorts
	chatBindingPort
	sessionStorePort
	// agent.SessionCatalog is the core's own session port, which is what the bridge asks a session
	// listing, a single session, and a finished session's exchanges through since row 3.4 closed. It is
	// installed as its own field rather than folded into pi.SessionCatalogReader because the two ask the
	// same centre value with different names: one is the centre's own reader port, the other is the core's.
	agent.SessionCatalog
	sessionNamerPort
	usagePort
	noticePort
}

// wireAllPorts installs one value across every port. Wiring a bridge through this says the stand-in
// answers everything; a test that wants a capability absent wires the ports it wants by hand and names
// the one it left out, or clears the field after installing. The optional ports are installed only when
// the stand-in answers them, which is a test's way of modelling an adapter that does not implement an
// optional port - the bridge itself never discovers a capability, it reads the field it was given.

// seamDialogs answers the seam's dialog asks over a stand-in that keeps the answer under the names the
// orchestration declares. The seam carries the answering of a question and the memory of an unanswered one as
// one door (row 1.7 of the-bridge-asks-the-centre-where-it-asks-the-orchestration); a stand-in that keeps no
// memory of an unanswered question is wrapped with a nil memory half, which is the same shape the bridge
// already treats as "nothing to re-ask".
type dialogPorts interface {
	AnswerDialogIndex(int64, string, int) bool
	RefuseDialog(int64, string) bool
	AnswerSoleQuestion(int64, string) (manager.OpenDialog, bool)
	OpenAnswerableQuestions(int64) []manager.OpenDialog
	OpenAnswerableQuestionCount(int64) int
}

// dialogMemoryPorts is the half of the dialog door that remembers which of the bridge's messages an open
// question's controls rode on, and hands the unanswered one to the next run once.
type dialogMemoryPorts interface {
	MarkQuestionShown(int64, string, string)
	TakeQuestionForReask(int64) (manager.ReaskedDialog, bool)
}

type seamDialogs struct {
	ports  dialogPorts
	memory dialogMemoryPorts
}

func (s seamDialogs) AnswerQuestionChoice(c contract.ConversationID, token string, index int) bool {
	if s.ports == nil {
		return false
	}
	chatID, _ := c.Int64()
	return s.ports.AnswerDialogIndex(chatID, token, index)
}

func (s seamDialogs) RefuseQuestionAnswer(c contract.ConversationID, token string) bool {
	if s.ports == nil {
		return false
	}
	chatID, _ := c.Int64()
	return s.ports.RefuseDialog(chatID, token)
}

func (s seamDialogs) AnswerOpenQuestion(c contract.ConversationID, value string) (manager.OpenDialog, bool) {
	if s.ports == nil {
		return manager.OpenDialog{}, false
	}
	chatID, _ := c.Int64()
	return s.ports.AnswerSoleQuestion(chatID, value)
}

func (s seamDialogs) OpenQuestionCount(c contract.ConversationID) int {
	if s.ports == nil {
		return 0
	}
	chatID, _ := c.Int64()
	return s.ports.OpenAnswerableQuestionCount(chatID)
}

func (s seamDialogs) OpenQuestionList(c contract.ConversationID) []manager.OpenDialog {
	if s.ports == nil {
		return nil
	}
	chatID, _ := c.Int64()
	return s.ports.OpenAnswerableQuestions(chatID)
}

func (s seamDialogs) MarkQuestionShown(c contract.ConversationID, token string, onMessage string) {
	if s.memory == nil {
		return
	}
	chatID, _ := c.Int64()
	s.memory.MarkQuestionShown(chatID, token, onMessage)
}

func (s seamDialogs) TakeQuestionForReask(c contract.ConversationID) (manager.ReaskedDialog, bool) {
	if s.memory == nil {
		return manager.ReaskedDialog{}, false
	}
	chatID, _ := c.Int64()
	return s.memory.TakeQuestionForReask(chatID)
}

// seamResume answers the seam's resume ask over the agent side's own resumer, which is the shape the
// centre's resume director already drives.
type seamResume struct{ ports agent.Resumer }

func (s seamResume) ResumeRun(ctx context.Context, req agent.ResumeRequest) error {
	return s.ports.ResumeRun(ctx, req)
}

func wireAllPorts(b *Bot, h allPorts) {
	// The session half is installed through the seam adapters: a stand-in keeps answering the orchestration's
	// own shapes, and the bridge asks it the conversation question (row 1.5).
	b.sessions = seamChatSessions{ports: h}
	b.catalog = seamSessionStore{ports: h}
	b.catalogRead = seamSessionRecords{catalog: h}
	b.naming = seamSessionNames{ports: h}
	// The status and verbosity halves of the seam are installed the way the optional ports are. A stand-in that
	// keeps this state is read through the seam ask in the shape the bridge makes it; one that stands only for
	// the dialog half of the centre is given the answer a chat that chose nothing has, rather than a nil door the
	// bridge would trip over.
	if ports, ok := h.(statuslinePorts); ok {
		b.statusline = seamSettings{ports: ports}
	} else {
		b.statusline = seamStandIn{}
	}
	if ports, ok := h.(verbosityPorts); ok {
		b.verbosity = seamDetails{ports: ports}
	} else {
		b.verbosity = seamStandIn{}
	}
	if ports, ok := h.(commandPorts); ok {
		b.commands = seamCommands{ports: ports}
	} else {
		b.commands = seamStandIn{}
	}
	if ports, ok := h.(promptPorts); ok {
		b.prompts = seamPrompts{ports: ports}
	} else {
		b.prompts = seamStandIn{}
	}
	// The dialog half arrives through the seam door too: a stand-in that answers the orchestration's own
	// question shape is wrapped rather than rewritten, so the tests that hold a question open keep saying what
	// they say while the bridge asks the seam (row 1.7).
	// The dialog half arrives through the seam door too: a stand-in that answers the orchestration's own
	// question shape is wrapped rather than rewritten, so the tests that hold a question open keep saying what
	// they say while the bridge asks the seam (row 1.7). A stand-in that keeps no memory of an unanswered
	// question is wrapped with that half missing, which is the shape the bridge reads as nothing to re-ask.
	if ports, ok := h.(dialogPorts); ok {
		memory, _ := h.(dialogMemoryPorts)
		b.dialogs = seamDialogs{ports: ports, memory: memory}
	}
	if resumer, ok := h.(agent.Resumer); ok {
		b.resumer = seamResume{ports: resumer}
	}
	if settings, ok := h.(manager.StreamCadenceSettings); ok {
		b.cadence = seamCadence{ports: settings}
	} else {
		b.cadence = seamStandIn{}
	}
	if reader, ok := h.(usagePort); ok {
		b.usage = seamUsage{ports: reader}
	} else {
		b.usage = seamStandIn{}
	}
	if carrier, ok := h.(noticePort); ok {
		b.notices = seamNotices{ports: carrier}
	} else {
		b.notices = seamStandIn{}
	}
	// The delivery-cadence door is not installed here. A stand-in that embeds the allPorts interface is
	// read by Go as answering every capability that interface names, and several dialog stand-ins in this
	// package do exactly that while answering none of them - so installing the cadence door through this
	// one call would put a nil interface where the bridge reads a value. Tests that exercise delivery
	// install the door themselves (inWindowsCadence, stubCadence), and a bridge given no door answers the
	// cadence the centre states for a chat that chose nothing, which is the answer the delivery path
	// gives in production as well.
	// The dialog and resume halves are installed through the seam doors too, so no stand-in is ever handed
	// to the bridge under the shape of the orchestration itself (row 1.7).
	if door, ok := h.(manager.DialogDoor); ok {
		memory, _ := h.(dialogMemoryPorts)
		b.dialogs = seamDialogs{ports: door, memory: memory}
	}
	if resumer, ok := h.(agent.Resumer); ok {
		b.resumer = seamResume{ports: resumer}
	}
	// The abstraction's project port is installed the same way the optional ports are:
	// a stand-in that answers it is read through it, and one that does not leaves the
	// capability absent, which is a test's way of modelling an adapter without it.
	if source, ok := h.(agent.ProjectSource); ok {
		b.projects = seamProjects{source: source}
	}
	// The core's session port is installed the same way: a stand-in that answers it is read through it,
	// and one that does not leaves the listing capability absent rather than answered by a copy the centre
	// declared for itself (row 3.4).

}

// portsOfStub splits one stub into the port values the bridge holds. The wrappers share the record, so
// assertions about "what the agent side saw" stay one object rather than several copies that have to be
// reconciled; the two settings ports are handed over wrapped in the seam's own shape.
func portsOfStub(a *stubAgent) stubPorts {
	return stubPorts{
		prompts:     seamPrompts{ports: &stubRuns{a}},
		sessions:    seamChatSessions{ports: &stubSessions{a}},
		catalog:     seamSessionStore{ports: &stubCatalog{a}},
		catalogRead: seamSessionRecords{catalog: a},
		naming:      seamSessionNames{ports: a},
		verbosity:   seamDetails{ports: &stubVerbosity{a}},
		statusline:  seamSettings{ports: &stubStatusline{a}},
		cadence:     seamCadence{ports: &stubCadence{a}},
		usage:       seamUsage{ports: &stubUsage{a}},
		notices:     seamNotices{ports: &stubNotices{a}},
		projects:    seamProjects{source: &stubProjects{a}},
		commands:    seamCommands{ports: &stubCommands{a}},
	}
}

// CadenceMode answers the delivery cadence this chat holds, and SetCadenceMode stores the one the reader
// tapped: the two halves of the door the bridge reads the cadence through and writes it through. The zero
// record answers what a chat that chose nothing gets - each block as a message of its own - so a test of
// the 30-second windows names that cadence instead of relying on an answer it does not care about.
func (f *stubAgent) CadenceMode(chatID int64) manager.Cadence {
	if f.cadenceMode == "" {
		return manager.CadenceDefault
	}
	return f.cadenceMode
}

func (f *stubAgent) SetCadenceMode(chatID int64, mode string) error {
	parsed, ok := manager.ParseCadence(mode)
	if !ok {
		return fmt.Errorf("the cadence stand-in was handed a value that names no cadence: %q", mode)
	}
	f.cadenceMode = parsed
	f.cadenceTaps = append(f.cadenceTaps, mode)
	return nil
}

// windowsCadence is the door a test names when the thing it pins is the 30-second window: it answers that
// one cadence for every chat and stores nothing. A chat that chose nothing gets each block as its own
// message, and in that cadence nothing accumulates in a window at all - which is the whole content of
// rows 3.1 and 3.2, and why a window test that did not say so would be testing a cadence it never chose.
type windowsCadence struct{}

func (windowsCadence) CadenceMode(int64) manager.Cadence  { return manager.CadenceWindows }
func (windowsCadence) SetCadenceMode(int64, string) error { return nil }

// inWindowsCadence gives a bridge the cadence door of a chat that chose the 30-second window, in the seam's
// shape (row 1.6 of the-bridge-asks-the-centre-where-it-asks-the-orchestration).
func inWindowsCadence(b *Bot) { b.cadence = seamCadence{ports: windowsCadence{}} }
