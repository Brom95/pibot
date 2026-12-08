package pi

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// The live half of this adapter: raising one pi process for one conversation, saying the words that
// process reads, and translating what it says back into the core's notices.
//
// Decision 16 of design.md, the Master's word of 2026-11-11: «Менеджер отвечает за управление, а
// адаптер за запуск одного конкретного харнеса». Before this file the centre did the raising itself —
// `internal/pi` spawned the process, held it as `Session.Client`, probed it, replaced it when it
// stopped answering, subscribed to its events and read those events as `map[string]any` of pi's own
// field names. Row 14.5 of layered-module-architecture is the row that moves it, and
// `TestTheCentreRaisesNoHarnessOfItsOwn` in internal/pi is what says when it is done.
//
// What is deliberately *not* here: any opinion about conversations. Which conversation works in which
// project, which run is open, what a reader is owed and what a restart left cut stay with the centre,
// and this package asks no question back about them. The map below is not a second answer to "which
// conversations are live" — that fact belongs to the centre's registry and is never asked here. What
// this map answers is which process this adapter raised for a conversation it was told to serve, which
// is this side's own bookkeeping and invisible to every other layer.

// defaultTurnWait is the bound this side puts on a send waiting on pi's own work when the centre states
// no patience of its own. It is the number the centre had been passing on every call since row 12.13
// measured that a preflight can sit inside an automatic compaction; a centre that passes a patience
// wins, and the default exists so that a call site which forgot the question waits long rather than
// briefly.
const defaultTurnWait = 30 * time.Minute

// quickReadWait bounds a read of a live pi that should answer at once. It is kept apart from the turn
// bound because a state read that comes back late says something different from a send that is still
// inside the agent's work: the first means the process is not answering, the second means it is.
//
// The 15 s is not a guess and it is not the defect. Measured on this machine with
// PIBOT_RAISE_PROBE=1 go test ./internal/agent/pi -run TestRaiseStateReadTimings -v -count=1
// (2026-11-25, and 2026-11-20 before that): a fresh raise answers its first usable state read at +450 ms
// with no session of its own, at +1.214 s over a directory holding the largest session record here, and at
// +1.009 s over this repository. A raise that misses this bound was therefore not a slow harness; what it
// was is named by the attempt readings of errNoUsableRead, and a unit test bounds its own probes with
// Launcher.probeWait rather than sitting through this one.
const quickReadWait = 15 * time.Second

// freshRaiseReadWait bounds the readiness read asked of a process this raise has just started. Measured
// on this machine with
// PIBOT_RAISE_PROBE=1 go test ./internal/agent/pi -run TestRaiseDiagnosisShapes -v -count=1
// (2026-11-27): three freshly raised harnesses answered their first state read in 586 ms, 588 ms and
// 591 ms, and the reading of 2026-11-25 put the first usable read at +450 ms with no session of its
// own, at +1.009 s over this repository and at +1.214 s over the largest session record here. Eight
// seconds is the widest of those with room. The 15 s of quickReadWait belongs to the first read, which
// waits out a process that may be wedged; a second full bound buys nothing a fresh process can answer.
const freshRaiseReadWait = 8 * time.Second

// Launcher raises pi processes and answers, by conversation, what a centre may ask of one.
type Launcher struct {
	cliPath string
	args    []string

	// probeWait bounds one state read of the readiness probe. Production leaves it at quickReadWait;
	// a test that watches a raise shortens this field rather than sitting through two production bounds.
	probeWait time.Duration

	// freshProbeWait bounds the readiness read asked of a process this raise has just started. The two
	// reads ask different questions: the first waits out a process that may be wedged, the second asks
	// one that began seconds ago. A test stands its own bound in here as well.
	freshProbeWait time.Duration

	// startFn is the spawn, and the seam a test stands something in for. The default is this package's
	// own raising of a pi rpc process; a test that wants to watch a raise, a probe or a replacement
	// writes its own and never sits through a real process.
	startFn func(ctx context.Context, cliPath string, args []string, cwd string) (*Client, error)

	mu   sync.Mutex
	live map[contract.ConversationID]*live
}

// NewLauncher starts a launcher that has raised nothing. cliPath and args are what the wiring knows
// about this machine's pi, and nothing else in this package looks at them.
func NewLauncher(cliPath string, args []string) *Launcher {

	// One line, at the moment this side is assembled, naming which executable the runs of this
	// process belong to: the configured value is a command name the environment resolves, and the
	// resolution is the only way to tell two installs of the same machine apart afterwards.
	LogResolvedCLI(cliPath)
	return &Launcher{cliPath: cliPath, args: args, probeWait: quickReadWait, freshProbeWait: freshRaiseReadWait, live: map[contract.ConversationID]*live{}}
}

// The ports this side answers, proven by a compile rather than by a test that happens to call one
// method. Row 16.2 of layered-module-architecture hands the centre these ports instead of a harness
// value, and the centre compiles against the port - so the assertion belongs here, where the answer
// lives, in the shape row 5.2 set for agent.Reporter.
var (
	_ agent.HarnessLauncher = (*Launcher)(nil)
	_ agent.RunDriver       = (*Launcher)(nil)
	_ agent.LiveSession     = (*Launcher)(nil)
	_ agent.LiveFigures     = (*Launcher)(nil)
	_ agent.CommandSource   = (*Launcher)(nil)
	_ agent.ParkedQuestions = (*Launcher)(nil)
	_ agent.AnsweringModel  = (*Launcher)(nil)
	_ agent.ThinkingLevels  = (*Launcher)(nil)
)

// SetSpawn replaces the spawn. It exists for the tests that measure a raise, a probe or a replacement,
// and production never calls it: the default is the only way this package knows to raise pi.
func (l *Launcher) SetSpawn(fn func(ctx context.Context, cliPath string, args []string, cwd string) (*Client, error)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.startFn = fn
}

// statusPublisherOf asks whether the door the centre handed this launcher also holds a published status. A door
// that does not leaves the published status unheld rather than messaged to the reader.
func statusPublisherOf(reports agent.RunNotices) agent.StatusPublisher {
	if publisher, ok := reports.(agent.StatusPublisher); ok {
		return publisher
	}
	return nil
}

// live is one raised pi and the translation standing between its events and the centre's door.
type live struct {
	conv    contract.ConversationID
	dir     string
	reports agent.RunNotices
	asks    agent.DialogHost

	mu     sync.Mutex
	client *Client
	unsub  func()
	// reader is this run's reconstruction of what pi produced, and the reader of its one-way records.
	// Both belong to the side that reads pi's shapes: a centre that reconstructed a run from deltas
	// would have to know which marker closes which piece.
	reader *runReader
}

// Raise brings pi up for one conversation and starts reporting what it says.
//
// The return is not ready until pi has answered a state read, and a pi that came up and cannot answer
// is not reported as a live agent: the process is stopped and raised once more before this gives up,
// because a wedged child that leaves its rpc call hanging is a measured live failure — a hung process
// left a session open forever until the whole bridge had to be restarted.
func (l *Launcher) Raise(ctx context.Context, conv contract.ConversationID, dir string, reports agent.RunNotices, asks agent.DialogHost) error {
	l.mu.Lock()
	if _, held := l.live[conv]; held {
		l.mu.Unlock()
		return nil
	}
	start := l.startFn
	l.mu.Unlock()

	lv := &live{conv: conv, dir: dir, reports: reports, asks: asks, reader: newRunReader(statusPublisherOf(reports))}
	cli, err := l.raiseReady(ctx, start, dir)
	if err != nil {
		return err
	}
	lv.attach(cli)

	l.mu.Lock()
	if _, held := l.live[conv]; held {
		// A second raise of the same conversation raced the first. The one that loses stops the process
		// it raised rather than leaving two pi processes reading one session.
		l.mu.Unlock()
		_ = cli.Stop(ctx)
		return nil
	}
	l.live[conv] = lv
	l.mu.Unlock()
	return nil
}

// startedLine names the process a raise started - the command, the arguments it was given and the working
// directory it was asked to work in. A failure that cannot say what it ran is unreadable to anyone who was
// not standing next to it (row 1.3 of a-blocked-wake-up-names-the-process-it-could-not-read).
func (l *Launcher) startedLine(dir string) string {
	line := "started as " + l.cliPath
	if len(l.args) > 0 {
		line += " " + strings.Join(l.args, " ")
	}
	return line + " in " + dir
}

// raiseReady raises pi and probes it, raising once more if the fresh process does not answer.
func (l *Launcher) raiseReady(ctx context.Context, start func(context.Context, string, []string, string) (*Client, error), dir string) (*Client, error) {
	if start == nil {
		start = Start
	}
	cli, err := start(ctx, l.cliPath, l.args, dir)
	if err != nil {
		return nil, err
	}
	// The probe keeps what it got. A raise that gives up is read by someone who has to decide between a
	// harness that answers late and a harness that answers nothing, and the two need different fixes.
	raised := time.Now()
	attempt, ready := answersAStateRead(ctx, cli, time.Since(raised), l.probeWait)
	attempts := []stateReadAttempt{attempt}
	if !ready {
		_ = cli.Stop(context.WithoutCancel(ctx))
		cli, err = start(ctx, l.cliPath, l.args, dir)
		if err != nil {
			return nil, err
		}
		// The process behind this read was started a moment ago: quickReadWait is the bound for
		// waiting out a wedged one, and this read is not that.
		attempt, ready = answersAStateRead(ctx, cli, time.Since(raised), l.freshProbeWait)
		attempts = append(attempts, attempt)
		if !ready {
			_ = cli.Stop(context.WithoutCancel(ctx))
			return nil, errNoUsableRead{first: dir, started: l.startedLine(dir), attempts: attempts}
		}
	}
	takeEveryReaderTextAtOneBoundary(ctx, cli)
	return cli, nil
}

// takeEveryReaderTextAtOneBoundary asks a freshly raised pi to put every reader text waiting in its
// steering queue into the same boundary. pi's default puts one through per boundary, and the boundary
// itself is not quick: measured over 7 days of this machine's journal, the wait from the bridge's
// hand-over of a reader text to the assistant block that follows it is 22.6 s at the median and
// 91.9 s at p90, so a second text of the reader's that had to wait for a second boundary waited that
// much again (row 1.3 of reader-text-joins-the-run-at-the-nearest-boundary). The ask is not a condition
// of serving: an agent that refuses it keeps its default, and the conversation is held on it all the
// same - which is why the refusal is written out rather than swallowed.
func takeEveryReaderTextAtOneBoundary(ctx context.Context, cli *Client) {
	resp, err := cli.SetSteeringMode(probeContext(ctx, quickReadWait), "all")
	switch {
	case err != nil:
		log.Printf("pibot: the ask to take every queued reader text at one boundary never reached the agent: %v", err)
	case resp == nil:
		log.Printf("pibot: the ask to take every queued reader text at one boundary answered nothing, so the agent keeps one text per boundary")
	case !resp.Success:
		log.Printf("pibot: the agent refused to take every queued reader text at one boundary and keeps one text per boundary: %s", resp.Error)
	default:
		log.Printf("pibot: the agent takes every reader text queued at one boundary at that boundary")
	}
}

// answersAStateRead asks the raised process which session it is on, which is the cheapest read that
// proves both that it answers and that its answer can be read: a response arriving with "the command did
// not work" in it is a process replying, not a process ready, and the old probe that looked only at the
// error would have called it live.
func answersAStateRead(ctx context.Context, cli *Client, asked time.Duration, wait time.Duration) (stateReadAttempt, bool) {
	if wait <= 0 {
		wait = quickReadWait
	}
	// A process this client already knows is gone cannot answer, and asking it costs the whole bound for
	// a verdict this side holds before the write leaves. Measured 2026-11-27 on this machine: a state read
	// asked of a process that had been ended for under a second waited 15.000452142 s.
	beforeFrames, exitedBefore, _ := cli.ChannelState()
	if exitedBefore {
		return stateReadAttempt{asked: asked, took: 0, bound: wait, outcome: "the read was not asked: the process had already exited", observed: whatTheProcessDid(cli, beforeFrames)}, false
	}
	probeStart := time.Now()
	path, id, err := cli.SessionInfo(probeContext(ctx, wait))
	took := time.Since(probeStart)
	if err != nil {
		return stateReadAttempt{asked: asked, took: took, bound: wait, outcome: fmt.Sprintf("the read get_state failed: %v", err), observed: whatTheProcessDid(cli, beforeFrames)}, false
	}
	if path == "" {
		return stateReadAttempt{asked: asked, took: took, bound: wait, outcome: fmt.Sprintf("the read get_state answered with no session file (session id %q)", id), observed: whatTheProcessDid(cli, beforeFrames)}, false
	}
	return stateReadAttempt{asked: asked, took: took, bound: wait, outcome: fmt.Sprintf("the read get_state answered with session file %s", path)}, true
}

// stateReadAttempt is one readiness probe of one freshly raised process: when it was asked since the
// raise began, how long the answer took, and what came back. It is kept because the verdict alone -
// usable or not - discards the only evidence about the harness the bridge ever holds.
type stateReadAttempt struct {
	asked time.Duration
	took  time.Duration
	// bound is the wait this read was given before it was called a failure. It travels with the
	// attempt because the two reads of a raise are not given the same wait, and a reader who
	// is told only that a read failed cannot tell a running-out from an unbounded wait.
	bound   time.Duration
	outcome string
	// observed names what the process was doing while the read waited: gone, alive and silent, or
	// alive and printing something that was not the reply asked for.
	observed string
}

// whatTheProcessDid reads the channel state of the client the probe just asked and turns it into the
// sentence a reader needs to tell the three shapes of a failed raise apart. beforeFrames is what the
// channel had already carried when the read began: the sentence is about the wait the probe stood in,
// not about every line since the process started. Measured 2026-11-27 on a real harness that answered
// one read and was then stopped: it was named as producing 2 lines, and those 2 lines were its answer
// to the earlier read.
func whatTheProcessDid(cli *Client, beforeFrames int) string {
	if cli == nil {
		return "no process was attached to the channel"
	}
	frames, exited, tail := cli.ChannelState()
	during := frames - beforeFrames
	if during < 0 {
		during = 0
	}
	switch {
	case exited:
		return "the process had exited"
	case during == 0:
		if tail != "" {
			return "the process was alive and the channel answered with nothing; its error stream tail: " + tail
		}
		return "the process was alive and the channel answered with nothing"
	default:
		return fmt.Sprintf("the process was alive and the channel produced %s while the read waited, none of them the reply asked for", lineCount(during))
	}
}

// lineCount says how many lines the channel carried during the wait, in the shape the sentence needs:
// one line is named as one line, and any other number keeps its digit.
func lineCount(n int) string {
	if n == 1 {
		return "1 line"
	}
	return fmt.Sprintf("%d lines", n)
}

func (a stateReadAttempt) String() string {
	head := fmt.Sprintf("probe asked at +%s and given %s to answer, answered in %s",
		a.asked.Round(time.Millisecond), a.bound.Round(time.Millisecond), a.took.Round(time.Millisecond))
	if a.observed == "" {
		return head + ": " + a.outcome
	}
	return head + ": " + a.outcome + "; " + a.observed
}

// errNoUsableRead names the ending of a raise whose second fresh process answered no usable read.
type errNoUsableRead struct {
	first    string
	started  string
	attempts []stateReadAttempt
}

func (e errNoUsableRead) Error() string {
	text := "the harness raised for " + e.first + " answered no usable read of itself, twice"
	if e.started != "" {
		text += " (" + e.started + ")"
	}
	for i, attempt := range e.attempts {
		text += fmt.Sprintf("; attempt %d - %s", i+1, attempt)
	}
	return text
}

// probeContext bounds one state read of the readiness probe, so a wedged process cannot hold the raise
// open past the bound the read itself deserves.
func probeContext(ctx context.Context, wait time.Duration) context.Context {
	if wait <= 0 {
		wait = quickReadWait
	}
	got, cancel := context.WithTimeout(ctx, wait)
	_ = cancel
	return got
}

// attach puts a live client behind this conversation, with its events translated and its exit reported.
func (lv *live) attach(cli *Client) {
	lv.unsub = cli.Subscribe(func(ev map[string]any) {
		ctx := context.Background()
		for _, notice := range lv.reader.read(ev) {
			lv.reports.Notice(ctx, lv.conv, notice)
		}
	})
	cli.SetOnExit(func() {
		lv.reports.Notice(context.Background(), lv.conv, agent.Notice{Kind: agent.NoticeExited})
	})
	// A question pi asks its reader is answered by the centre that holds the conversation: this side
	// carries the ask and waits for nothing it could answer itself.
	cli.SetDialogHost(lv.asks)

	lv.mu.Lock()
	lv.client = cli
	lv.mu.Unlock()
}

// detach stops reporting and ends the process. The order is the one the centre had: stop the event
// listener first, so a process that dies mid-stop cannot publish into a subscription nobody drains.
func (lv *live) detach(ctx context.Context) {
	lv.mu.Lock()
	unsub, cli := lv.unsub, lv.client
	lv.client = nil
	lv.unsub = nil
	lv.mu.Unlock()
	if unsub != nil {
		unsub()
	}
	if cli != nil {
		_ = cli.Stop(ctx)
	}
}

// Release ends this conversation's pi and forgets it.
func (l *Launcher) Release(ctx context.Context, conv contract.ConversationID) error {
	l.mu.Lock()
	lv := l.live[conv]
	delete(l.live, conv)
	l.mu.Unlock()
	if lv == nil {
		return nil
	}
	lv.detach(ctx)
	return nil
}

// Revive replaces pi with a fresh process in the same directory, reporting to the same door.
//
// Whether the measurement that this one answers nothing more licenses a replacement is the centre's
// decision and is made before this is asked: a compaction pi announced outranks a death and a backstop,
// because replacing a process that is inside an eleven-minute local summarisation starts the same
// summarisation again (measured in chat 123456789: five ReportContextCompacted reports and four summarisations
// thrown away). That reading is not available here, which is why this method is asked and never implied.
func (l *Launcher) Revive(ctx context.Context, conv contract.ConversationID) error {
	l.mu.Lock()
	lv := l.live[conv]
	start := l.startFn
	l.mu.Unlock()
	if lv == nil {
		return agent.ErrHarnessGone
	}
	lv.detach(ctx)

	cli, err := l.raiseReady(ctx, start, lv.dir)
	if err != nil {
		return err
	}
	lv.attach(cli)
	return nil
}

// lookup answers the live bookkeeping for one conversation.
func (l *Launcher) lookup(conv contract.ConversationID) *live {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.live[conv]
}

// hold hands out the conversation's client and the errors that stand in for not having one. The client
// is copied out under the live lock and used outside it, exactly as the centre copied it out before: a
// send holds the lock for as long as pi works, and an event loop may replace the client while it does.
func (l *Launcher) hold(conv contract.ConversationID) (*Client, error) {
	lv := l.lookup(conv)
	if lv == nil {
		return nil, agent.ErrHarnessGone
	}
	lv.mu.Lock()
	defer lv.mu.Unlock()
	if lv.client == nil {
		return nil, agent.ErrHarnessGone
	}
	return lv.client, nil
}

// PromptRun puts one text in front of pi, in the frame the reason for the text calls for.
//
// pi says the reason a text is sent is a different command each time (docs/rpc-commands.md: prompt,
// steer, follow_up, clear_queue), so the centre carries the reason as agent.Prompt.Purpose and this side
// chooses the frame. The marker that separates a reader's words from pi's own instructions — the prefix
// that keeps a text beginning with "/" a command pi will run — is written here and nowhere else.
func (l *Launcher) PromptRun(ctx context.Context, conv contract.ConversationID, prompt agent.Prompt) (agent.RunResult, error) {
	cli, err := l.hold(conv)
	if err != nil {
		return agent.RunResult{Disposition: agent.DispositionUnknown, Refusal: refusalOf(err), Reason: err.Error()}, err
	}
	command, noticeCarried, err := l.frame(conv, prompt)
	if err != nil {
		return agent.RunResult{Disposition: agent.DispositionUnknown, Refusal: agent.RefusalAgentRefused, Reason: err.Error()}, err
	}
	resp, sendErr := cli.SendAwaiting(ctx, command, whySaid(prompt.Purpose), bound(prompt.Patience))
	if sendErr != nil {
		return agent.RunResult{Trace: prompt.Trace, Refusal: refusalOf(sendErr), Reason: sendErr.Error(), CutRunNoticeCarried: noticeCarried}, sendErr
	}
	if resp == nil || !resp.Success {
		reason := ""
		if resp != nil {
			reason = resp.Error
		}
		return agent.RunResult{Disposition: agent.DispositionUnknown, Trace: prompt.Trace, Refusal: agent.RefusalAgentRefused, Reason: reason}, nil
	}
	switch {
	case resp.Handled():
		// pi's own word for having taken the text into itself: a command the reader installed, or a text
		// an extension consumed. No run opened, so no terminal event is coming (docs/rpc.md:67).
		return agent.RunResult{Disposition: agent.DispositionConsumed, Trace: prompt.Trace}, nil
	case resp.SteerQueued():
		return agent.RunResult{Disposition: agent.DispositionQueued, Trace: prompt.Trace}, nil
	default:
		return agent.RunResult{Disposition: agent.DispositionStarted, Trace: prompt.Trace, CutRunNoticeCarried: noticeCarried}, nil
	}
}

// frame builds the command a purpose becomes, composing the text pi is to read. The second answer says
// whether a cut-run notice was asked to travel in front of the text. Which conversation the text belongs
// to is settled by the caller, which holds the client; the command itself carries no conversation.
func (l *Launcher) frame(_ contract.ConversationID, prompt agent.Prompt) (map[string]any, bool, error) {
	images := imagesOf(prompt.Images)
	switch prompt.Purpose {
	case agent.PurposeJoinsRun:
		return SteerCommand(AgentFacingMessage(prompt.Text, prompt.Files), images), false, nil
	case agent.PurposeAskToEnding:
		ending := agent.Ending{}
		if prompt.Ending != nil {
			ending = *prompt.Ending
		}
		return ClosingAskCommand(ClosingAskWithToolName(ending.Reached, contract.CallAsTextToolName(ending.StoppedOn))), false, nil
	case agent.PurposeTellReboot:
		return PromptCommand(rebootSentence(ending(prompt.Ending), prompt.Reason), nil), false, nil
	case agent.PurposeTellCutRun:
		return PromptCommand(cutRunSentence(prompt.Reason), nil), false, nil
	case agent.PurposeStartNextSession:
		// The ordered words are the run own; this side only frames them and says who sent them.
		return PromptCommand(StartNextSessionNotice(prompt.Text, prompt.Reason), nil), false, nil
	case agent.PurposeSelfWake:
		return PromptCommand(SelfWakeNoticeWithAsk(prompt.Reason), nil), false, nil
	case agent.PurposeReader, "":
		// The notice about a cut turn travels in front of the reader's words, so the agent reads the cut
		// before it reads what he asked. Gluing it in front of words pi must read as a command would make
		// them not a command, so such a text travels without it and the answer says it did — which is how
		// the centre knows to put the notice back on what that conversation is owed.
		message := AgentFacingMessage(prompt.Text, prompt.Files)
		carried := false
		if prompt.CarryCutRunNotice {
			if withNotice, ok := CarryRestartNotice(message); ok {
				message, carried = withNotice, true
			}
		}
		return PromptCommand(message, images), carried, nil
	default:
		return nil, false, fmt.Errorf("this adapter was asked to send text for a purpose it does not know: %q", prompt.Purpose)
	}
}

// rebootSentence is what a pi that woke up in a new bridge is told. When this adapter's reading of the
// record says the turn that ended there left its reader without a report, the reboot sentence carries
// that ask instead: the record outlives the process that wrote it, and the bridge that reads it can say
// what the woken pi cannot.
func rebootSentence(ending agent.Ending, reason string) string {
	text := RebootNotice
	if ending.Reached != "" {
		text = ClosingAskAfterRestart(ending.Reached, contract.CallAsTextToolName(ending.StoppedOn))
	}
	if named := trimSpace(reason); named != "" {
		text += " The bridge names the reason it gave up on the run: " + named
	}
	return text
}

// cutRunSentence is what a pi whose turn was cut on the far side is told, and why this side has to say
// it at all: pi does not keep the cut turn where a reopened session could read it
// (docs/message-types.md: a pending assistant message is not persisted), so nothing inside the session
// can tell its own agent that the process reading it is a new one.
func cutRunSentence(reason string) string {
	text := RestartNotice
	if named := trimSpace(reason); named != "" {
		text += " The bridge names the reason: " + named
	}
	return text
}

func ending(e *agent.Ending) agent.Ending {
	if e == nil {
		return agent.Ending{}
	}
	return *e
}

func trimSpace(s string) string {
	out := []rune{}
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\n' || s[start] == '\t' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\n' || s[end-1] == '\t' || s[end-1] == '\r') {
		end--
	}
	_ = out
	return s[start:end]
}

// imagesOf turns a reader's own pictures into the payload pi reads them in. The base64 is this side's:
// no other layer encodes them, which is what lets the same reader's image reach a different agent
// encoded however that agent wants them.
func imagesOf(images []agent.Image) []ImageContent {
	if len(images) == 0 {
		return nil
	}
	out := make([]ImageContent, 0, len(images))
	for _, img := range images {
		mime := img.MimeType
		if mime == "" {
			mime = "image/jpeg"
		}
		out = append(out, ImageContent{Type: "image", Data: base64.StdEncoding.EncodeToString(img.Bytes), MimeType: mime})
	}
	return out
}

// whySaid names what a waiting send is waiting for, in the log line this side writes when it has to say
// why a caller is still sitting there. It is a log sentence about this package's own act, not a sentence
// any reader or agent is shown.
func whySaid(purpose agent.PromptPurpose) string {
	switch purpose {
	case agent.PurposeJoinsRun:
		return "text joining the turn in flight"
	case agent.PurposeAskToEnding:
		return "the ask for the missing answer"
	case agent.PurposeTellReboot, agent.PurposeTellCutRun:
		return "the notice about the cut turn"
	default:
		return "prompt preflight"
	}
}

// bound turns the patience a centre states into this side's bound, and answers the default when the
// centre stated none.
func bound(patience time.Duration) AwaitingBound {
	if patience <= 0 {
		patience = defaultTurnWait
	}
	return AwaitingBound(patience)
}

// refusalOf reads what a failed send says about the harness, into the names the centre acts on. The
// three facts it reports as harness answers are exactly the three that let a centre decide to replace
// one, and every other ending is left as itself: the caller's own deadline, or a compaction pi is still
// working through, is not evidence about a harness.
func refusalOf(err error) agent.PromptRefusal {
	switch {
	case err == nil:
		return agent.RefusalNone
	case errors.Is(err, ErrProcessGone), errors.Is(err, agent.ErrHarnessGone):
		return agent.RefusalHarnessGone
	case errors.Is(err, ErrStopped), errors.Is(err, agent.ErrHarnessStopped):
		return agent.RefusalHarnessStopped
	case errors.Is(err, ErrAwaitingCeiling), errors.Is(err, agent.ErrGaveUpWaiting):
		return agent.RefusalGaveUpWaiting
	case errors.Is(err, ErrRPCTimeout), errors.Is(err, agent.ErrReadUnanswered):
		return agent.RefusalHarnessSilent
	default:
		return agent.RefusalNone
	}
}

// CutTurn ends the turn this conversation is in, and answers with the facts a reader's stop is owed:
// whether pi acknowledged it, how many of its own questions the cut had to release, and what it said if
// it said no.
func (l *Launcher) CutTurn(ctx context.Context, conv contract.ConversationID, reason string, patience time.Duration, mayEndProcess bool) (agent.CutVerdict, error) {
	cli, err := l.hold(conv)
	if err != nil {
		return agent.CutVerdict{Refusal: refusalOf(err), Reason: err.Error()}, err
	}
	verdict := agent.CutVerdict{ParkedQuestions: cli.OutstandingDialogs()}
	err = cli.Cut(ctx, reason, bound(patience), mayEndProcess)
	verdict.Acknowledged = err == nil
	if err != nil {
		verdict.Refusal = refusalOf(err)
		verdict.Reason = err.Error()
	}
	return verdict, err
}

// Abort is the same mechanism wearing the drain's face: it answers only with an error, which is all a
// drain can act on, and it leaves the decision about ending the process to the same patience the
// centre's own stop uses.
func (l *Launcher) Abort(ctx context.Context, conv contract.ConversationID) error {
	_, err := l.CutTurn(ctx, conv, "the daemon is ending this conversation's turn", 0, true)
	return err
}

// Compact asks pi to narrow its own memory for this conversation.
//
// The answer distinguishes a pi that said nothing usable from a pi that refused: an error is the frame
// failing, and a refusal carries pi's own reason, because "the agent refused" alone is a fact nobody can
// act on.
func (l *Launcher) Compact(ctx context.Context, conv contract.ConversationID, instructions string) error {
	cli, err := l.hold(conv)
	if err != nil {
		return err
	}
	// The bound is this side's default and not the centre's, because the port states no patience for a
	// compaction — and it is the same number the centre has been passing since 12.13 measured that a
	// pi-initiated compaction can sit inside a prompt's own wait: what a compaction costs is the wait of
	// a whole run of local summarising, measured here at 11 min 10 s.
	resp, err := cli.Compact(ctx, instructions, bound(0))
	if err != nil {
		return err
	}
	if resp == nil || !resp.Success {
		reason := ""
		if resp != nil {
			reason = resp.Error
		}
		return fmt.Errorf("the agent refused to narrow its context: %s", reason)
	}
	return nil
}

// ParkedQuestions reports how many of pi's own questions stand open in front of this conversation's
// reader, which is asked before a turn is ended so a stop can say that its reader was being asked
// something and that his silence is not an answer.
func (l *Launcher) ParkedQuestions(ctx context.Context, conv contract.ConversationID) int {
	cli, err := l.hold(conv)
	if err != nil {
		return 0
	}
	return cli.OutstandingDialogs()
}

// Commands reports the commands pi says it can do for this conversation's project. The classification
// and the description are pi's answer; this side re-cuts nothing.
func (l *Launcher) Commands(ctx context.Context, conv contract.ConversationID) ([]agent.CommandSpec, error) {
	cli, err := l.hold(conv)
	if err != nil {
		return nil, err
	}
	return cli.AgentCommandSpecs(ctx)
}

// RefreshCommands asks pi to read its own commands again. The answer is the same read: this agent has
// no separate verb for "forget what you offered and look again", and inventing one would be inventing a
// command its documentation does not carry.
func (l *Launcher) RefreshCommands(ctx context.Context, conv contract.ConversationID) error {
	cli, err := l.hold(conv)
	if err != nil {
		return err
	}
	_, err = cli.GetCommands(ctx)
	return err
}

// CurrentSession reports the session this conversation's live pi is on, as this side reads it: pi
// addresses its own live session by the record path it was given (docs and client.go's switch_session
// frame), which is the one place in this tree where that fact is read.
func (l *Launcher) CurrentSession(ctx context.Context, conv contract.ConversationID) (agent.SessionMeta, error) {
	cli, err := l.hold(conv)
	if err != nil {
		return agent.SessionMeta{}, err
	}
	path, id, err := cli.SessionInfo(ctx)
	if err != nil {
		return agent.SessionMeta{}, err
	}
	_ = id
	return agent.SessionMeta{Ref: agent.SessionRef(path), Current: true}, nil
}

// OpenFreshSession asks this conversation's live pi to start a session of its own, naming parentSession as
// the record it comes from (the RPC command new_session, docs/rpc-commands.md): the reader's /new, asked by
// the bridge on a session's behalf. Row 1.1 of a-hand-off-successor-opens-its-own-session-record.
func (l *Launcher) OpenFreshSession(ctx context.Context, conv contract.ConversationID, parentSession string) error {
	cli, err := l.hold(conv)
	if err != nil {
		return err
	}
	resp, err := cli.NewSession(ctx, parentSession)
	if err != nil {
		return err
	}
	if resp != nil && !resp.Success {
		return fmt.Errorf("the agent did not open a session of its own: %s", resp.Error)
	}
	return nil
}

// SetSession moves this conversation's live pi onto another session record.
func (l *Launcher) SetSession(ctx context.Context, conv contract.ConversationID, ref agent.SessionRef) error {
	cli, err := l.hold(conv)
	if err != nil {
		return err
	}
	resp, err := cli.SwitchSession(ctx, string(ref))
	if err != nil {
		return err
	}
	if resp != nil && !resp.Success {
		return fmt.Errorf("the agent did not move this conversation onto that session: %s", resp.Error)
	}
	return nil
}

// NameSession names the session this side is working in, or clears the name.
//
// It is refused when no live process of this adapter works in that session: a name nothing can be shown
// for is worse than a refusal that says why, and this side names only the session a reader can be looking
// at. The record on disk is not edited here — naming is what the live agent says about itself, and only
// it can say it.
func (l *Launcher) NameSession(ctx context.Context, ref agent.SessionRef, name string) error {
	l.mu.Lock()
	var candidates []*live
	for _, candidate := range l.live {
		candidates = append(candidates, candidate)
	}
	l.mu.Unlock()

	// Which process works in that session is read from the processes themselves rather than guessed from
	// this side's bookkeeping: pi addresses its own live session by the record path it was given, and a
	// name written on the wrong one would be a name a reader could never find again.
	for _, candidate := range candidates {
		if !candidate.worksIn(ctx, string(ref)) {
			continue
		}
		cli, err := l.hold(candidate.conv)
		if err != nil {
			return err
		}
		resp, err := cli.SetSessionName(ctx, name)
		if err != nil {
			return err
		}
		if resp != nil && !resp.Success {
			return fmt.Errorf("the agent refused the name: %s", resp.Error)
		}
		return nil
	}
	return fmt.Errorf("no live agent of this adapter works in that session")
}

// worksIn reports whether this conversation's live pi is on the named session record. A process that does
// not answer the read is not taken for a process that works there — naming a session on the strength of a
// read that failed would edit a name onto a guess.
func (lv *live) worksIn(ctx context.Context, ref string) bool {
	lv.mu.Lock()
	cli := lv.client
	lv.mu.Unlock()
	if cli == nil {
		return false
	}
	path, _, err := cli.SessionInfo(probeContext(ctx, quickReadWait))
	return err == nil && path != "" && path == ref
}

// Stats reports what this conversation's live pi says about itself. A conversation with no live process
// is answered with the same error every other ask gives, so a centre that displays figures shows "nothing
// to say" rather than the zeros of a figure that was never read.
func (l *Launcher) Stats(ctx context.Context, conv contract.ConversationID) (agent.TokenStats, error) {
	cli, err := l.hold(conv)
	if err != nil {
		return agent.TokenStats{}, err
	}
	return cli.SessionStats(ctx)
}

// AnsweringModel reports which model this conversation's live pi is answering with. The identifiers are
// pi's own words for its provider and model, and this side composes nothing out of them: an agent that
// named no model stays nameless rather than being handed the model this adapter happens to prefer.
func (l *Launcher) AnsweringModel(ctx context.Context, conv contract.ConversationID) (agent.ModelRef, error) {
	cli, err := l.hold(conv)
	if err != nil {
		return agent.ModelRef{}, err
	}
	return cli.ModelState(ctx)
}

// AvailableLevels reports the reasoning levels this conversation's live pi accepts for its model, in the
// agent's own words. A model without reasoning support answers the single level "off", and this side
// composes nothing onto the list.
func (l *Launcher) AvailableLevels(ctx context.Context, conv contract.ConversationID) ([]agent.ThinkingLevel, error) {
	cli, err := l.hold(conv)
	if err != nil {
		return nil, err
	}
	return cli.AvailableThinkingLevels(ctx)
}

// CurrentThinkingLevel reports the level this conversation's live pi is on, read from the same state the
// AnsweringModel answer reads. A state that names no level reports the empty word, not a preferred one.
func (l *Launcher) CurrentThinkingLevel(ctx context.Context, conv contract.ConversationID) (agent.ThinkingLevel, error) {
	cli, err := l.hold(conv)
	if err != nil {
		return "", err
	}
	return cli.ThinkingState(ctx)
}

// SetThinkingLevel puts this conversation on the named level, carried to the agent in its own words. A
// refusal is the agent's answer and reaches the caller as the agent gave it.
func (l *Launcher) SetThinkingLevel(ctx context.Context, conv contract.ConversationID, level agent.ThinkingLevel) error {
	cli, err := l.hold(conv)
	if err != nil {
		return err
	}
	resp, err := cli.SetThinkingLevel(ctx, string(level))
	if err != nil {
		return err
	}
	if resp == nil {
		return fmt.Errorf("pi set_thinking_level: no response")
	}
	if !resp.Success {
		return fmt.Errorf("pi set_thinking_level failed: %s", resp.Error)
	}
	return nil
}

// The compile-time half. The launcher answers the asks a centre holds a live agent for; it is
// deliberately not asserted as agent.SessionCatalog, whose four remaining members read the records a
// centre holds rather than the live process, and which a centre answers by combining this side's live
// half with the records it was handed.
var (
	_ agent.HarnessLauncher = (*Launcher)(nil)
	_ agent.RunDriver       = (*Launcher)(nil)
	_ agent.ParkedQuestions = (*Launcher)(nil)
	_ agent.LiveSession     = (*Launcher)(nil)
	_ agent.CommandSource   = (*Launcher)(nil)
	_ agent.LiveFigures     = (*Launcher)(nil)
	_ agent.AnsweringModel  = (*Launcher)(nil)
)
