package pi

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// These tests hold the launcher with two harnesses at once and no pi process anywhere, which is D4 of
// design.md («the test holds two harnesses at once») and the reason the raising is reached through one seam
// rather than through a process: what is measured is which process this side raised for which
// conversation, what it said about the turn it read, and what it answered when a conversation had no
// process at all. None of that is knowable through a real pi, and none of it should need one.

// harness is one mockup of a raised pi: a client with the state a live one has, a pipe that records every
// frame written to it, and an answer written back the moment the frame arrives — which is what lets a
// readiness probe finish without a sleep anywhere in this file.
type harness struct {
	cli *Client

	// session is the session record this mockup claims to be working in, and cwd is the project it was
	// raised for: both are read by a test that asks which session a live agent said it was on.
	session string

	mu sync.Mutex
	// sent keeps the frames in the order they went out, and auto answers a command other than a state
	// read — enough to be pi's answer to a prompt without teaching this mockup any other verb.
	sent []map[string]any
	auto func(id, command string) string
	// failed answers that the command did not work: a process that is up and refuses the read.
	failed bool
}

func newHarness() *harness {
	h := &harness{}
	h.cli = NewSilentClient()
	h.cli.stdin = h
	return h
}

// Write is the pipe: every request the launcher sends arrives here, and the answer is written straight
// back. The reply travels from its own goroutine, because a reply written on the caller's goroutine is
// written by a goroutine that is about to wait for it.
func (h *harness) Write(p []byte) (int, error) {
	var command map[string]any
	if err := json.Unmarshal(p, &command); err != nil {
		return len(p), nil
	}
	id, _ := command["id"].(string)
	typ, _ := command["type"].(string)
	h.mu.Lock()
	h.sent = append(h.sent, command)
	auto, failed := h.auto, h.failed
	h.mu.Unlock()
	if id == "" {
		return len(p), nil
	}
	go h.cli.DeliverLine(h.answerFor(id, typ, auto, failed))
	return len(p), nil
}

func (h *harness) Close() error { return nil }

// answerFor is what a healthy pi answers: a state read comes back with the session this mockup stands in,
// a command the caller named an answer for comes back with that answer, and anything else is taken.
func (h *harness) answerFor(id, command string, auto func(string, string) string, failed bool) string {
	if command == "get_state" {
		if failed {
			return `{"type":"response","id":"` + id + `","command":"get_state","success":false,"error":"the agent declined"}`
		}
		return `{"type":"response","id":"` + id + `","command":"get_state","success":true,"data":{"sessionId":"sess-1","sessionFile":"` + h.session + `","thinkingLevel":"medium","model":{"provider":"anthropic","id":"claude-sonnet-4-5","name":"Sonnet 4.5","reasoning":false,"contextWindow":200000}}}`
	}
	if command == "get_session_stats" {
		return `{"type":"response","id":"` + id + `","command":"get_session_stats","success":true,"data":{"contextUsage":{"tokens":1234,"contextWindow":200000,"percent":0.6},"tokens":{"input":10,"output":4}}}`
	}
	if auto != nil {
		return auto(id, command)
	}
	return `{"type":"response","id":"` + id + `","command":"` + command + `","success":true,"data":{}}`
}

// promptText is the message of the first frame carrying one, which is where a test checks the words the
// agent was actually given rather than the shape they travelled in.
func (h *harness) promptText() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, frame := range h.sent {
		if message, ok := frame["message"].(string); ok {
			return message
		}
	}
	return ""
}

// notices is the door a centre stands behind: it remembers what arrived, in the order it arrived, and for
// which conversation.
type notices struct {
	mu  sync.Mutex
	got []noticeArrived
	// woke carries one knock per notice, in a buffer big enough for a whole run: a token left over from
	// a notice already counted makes the next recount immediate rather than wrong.
	woke chan struct{}
}

type noticeArrived struct {
	conv   contract.ConversationID
	notice agent.Notice
}

func newNotices() *notices { return &notices{woke: make(chan struct{}, 256)} }

func (n *notices) Notice(_ context.Context, conv contract.ConversationID, notice agent.Notice) {
	n.mu.Lock()
	n.got = append(n.got, noticeArrived{conv: conv, notice: notice})
	n.mu.Unlock()
	select {
	case n.woke <- struct{}{}:
	default:
	}
}

// arrived hands out everything this door has been told, oldest first.
func (n *notices) arrived() []noticeArrived {
	n.mu.Lock()
	defer n.mu.Unlock()
	out := make([]noticeArrived, len(n.got))
	copy(out, n.got)
	return out
}

// waitFor keeps the order of a run visible rather than lucky: a test that asserted on a slice read once
// could pass on a notice still in flight and call that a sequence. Every notice this test sends is
// answered by a mock, so a missing notice is a missing notice and not slowness.
func (n *notices) waitFor(t *testing.T, want int) []noticeArrived {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		got := n.arrived()
		if len(got) >= want {
			return got
		}
		select {
		case <-n.woke:
		case <-deadline:
			t.Fatalf("this door was handed %d notice(s), want %d: %s", len(got), want, kindsOf(got))
		}
	}
}

func kindsOf(arrived []noticeArrived) []agent.NoticeKind {
	out := make([]agent.NoticeKind, 0, len(arrived))
	for _, a := range arrived {
		out = append(out, a.notice.Kind)
	}
	return out
}

// raising builds a launcher whose every spawn is recorded, so a test can say how many harnesses this side
// raised and for which conversation — the one fact a centre that raised them itself used to hide.
func raising() (*Launcher, *[]*harness) {
	var got []*harness
	l := NewLauncher("pi", nil)
	l.SetSpawn(func(context.Context, string, []string, string) (*Client, error) {
		h := newHarness()
		h.session = "/project/session.jsonl"
		got = append(got, h)
		return h.cli, nil
	})
	return l, &got
}

func TestTheLauncherRaisesOneHarnessPerConversationAndKeepsThemApart(t *testing.T) {
	ctx := context.Background()
	l, got := raising()
	first := contract.ConversationIDFromInt64(1)
	second := contract.ConversationIDFromInt64(2)
	door := newNotices()
	if err := l.Raise(ctx, first, "/project", door, nil); err != nil {
		t.Fatalf("the first raise failed: %v", err)
	}
	if err := l.Raise(ctx, second, "/other", door, nil); err != nil {
		t.Fatalf("the second raise failed: %v", err)
	}
	if len(*got) != 2 {
		t.Fatalf("raising two conversations raised %d harnesses: a centre holds many conversations, and each deserves an agent of its own", len(*got))
	}

	// A second ask for a conversation already served raises nothing: the alternative is two processes
	// reading one session, and the loser of that race would be a process nobody is listening to.
	if err := l.Raise(ctx, first, "/project", door, nil); err != nil {
		t.Fatalf("raising a conversation twice failed: %v", err)
	}
	if len(*got) != 2 {
		t.Fatalf("raising a served conversation again raised a third harness (%d)", len(*got))
	}

	// Each conversation is told about its own agent alone: a notice carried to the wrong conversation
	// would put one reader's run into another reader's draft.
	(*got)[0].cli.DeliverLine(`{"type":"agent_start"}`)
	arrived := door.waitFor(t, 1)
	if arrived[0].conv != first || arrived[0].notice.Kind != agent.NoticeBegins {
		t.Fatalf("the first conversation's agent_start arrived as %+v", arrived[0])
	}
	(*got)[1].cli.DeliverLine(`{"type":"agent_settled"}`)
	arrived = door.waitFor(t, 2)
	if arrived[1].conv != second {
		t.Fatalf("the second conversation's settle arrived for %v", arrived[1].conv)
	}

	if err := l.Release(ctx, first); err != nil {
		t.Fatalf("releasing the first conversation failed: %v", err)
	}
	// A released harness answers nothing more: releasing without stopping it would leave a pi process
	// running for a conversation nobody holds, which is the leak every row about shutdown is about.
	if _, err := (*got)[0].cli.GetState(ctx); err == nil {
		t.Fatal("the released harness still answers reads: Release stopped nothing")
	}
	// The other conversation is untouched by its neighbour's release.
	if _, err := (*got)[1].cli.GetState(ctx); err != nil {
		t.Fatalf("releasing one conversation disturbed another: %v", err)
	}
}

func TestAFreshHarnessThatAnswersNoUsableReadIsRaisedOnceMoreAndThenGivenUpOn(t *testing.T) {
	ctx := context.Background()
	var spawns int
	l := NewLauncher("pi", nil)
	l.SetSpawn(func(context.Context, string, []string, string) (*Client, error) {
		spawns++
		h := newHarness()
		h.failed = true
		return h.cli, nil
	})
	door := newNotices()
	if err := l.Raise(ctx, contract.ConversationIDFromInt64(3), "/project", door, nil); err == nil {
		t.Fatal("a harness whose fresh process answered no usable read was reported as a live agent")
	}
	// The raise tries once more with a fresh process, because a wedged child that leaves its read hanging
	// is a measured live failure — and then it gives up rather than pretending. Two attempts and not
	// three: a loop that raises forever is a worse failure than one that reports.
	if spawns != 2 {
		t.Fatalf("a harness that answered nothing usable was raised %d times, want a second attempt and then a refusal", spawns)
	}
	if _, err := l.PromptRun(ctx, contract.ConversationIDFromInt64(3), agent.Prompt{Text: "hello", Purpose: agent.PurposeReader}); err == nil {
		t.Fatal("a failed raise left the conversation looking drivable")
	}
}

func TestTheLauncherAnswersThatThereIsNoHarnessForAConversationItNeverRaised(t *testing.T) {
	ctx := context.Background()
	l := NewLauncher("pi", nil)
	conv := contract.ConversationIDFromInt64(9)
	result, err := l.PromptRun(ctx, conv, agent.Prompt{Text: "hello", Purpose: agent.PurposeReader})
	if err != agent.ErrHarnessGone {
		t.Fatalf("a prompt to a conversation with no harness errored %v, want the harness gone", err)
	}
	if result.Refusal != agent.RefusalHarnessGone {
		t.Fatalf("the refusal says %q: a centre decides whether to replace a harness on this name, and must not have to guess", result.Refusal)
	}
	verdict, err := l.CutTurn(ctx, conv, "the reader asked", quickReadWait, true)
	if err != agent.ErrHarnessGone || verdict.Refusal != agent.RefusalHarnessGone {
		t.Fatalf("a cut with no harness: err=%v refusal=%q", err, verdict.Refusal)
	}
	if got := l.ParkedQuestions(ctx, conv); got != 0 {
		t.Fatalf("an absent harness reported %d parked questions", got)
	}
}

func TestTheLauncherReplacesAHarnessWithoutMovingItsDoor(t *testing.T) {
	ctx := context.Background()
	l, got := raising()
	conv := contract.ConversationIDFromInt64(11)
	door := newNotices()
	if err := l.Raise(ctx, conv, "/project", door, nil); err != nil {
		t.Fatalf("the raise failed: %v", err)
	}
	if err := l.Revive(ctx, conv); err != nil {
		t.Fatalf("the revive failed: %v", err)
	}
	if len(*got) != 2 {
		t.Fatalf("a revive raised %d harnesses in all, want the second one", len(*got))
	}
	// The process that was replaced answers nothing: a replacement that left the old process reading one
	// session is two agents for one conversation.
	if _, err := (*got)[0].cli.GetState(ctx); err == nil {
		t.Fatal("the replaced harness still answers reads")
	}
	// And the door is the same door: what the new process says still reaches the centre that holds this
	// conversation, without the centre subscribing again.
	(*got)[1].cli.DeliverLine(`{"type":"agent_start"}`)
	arrived := door.waitFor(t, 1)
	if arrived[0].conv != conv || arrived[0].notice.Kind != agent.NoticeBegins {
		t.Fatalf("after a revive the notices arrived at %+v", arrived[0])
	}
	if err := l.Revive(ctx, contract.ConversationIDFromInt64(12)); err != agent.ErrHarnessGone {
		t.Fatalf("reviving a conversation this side never raised errored %v", err)
	}
}

func TestOneHarnessSaysWhatItsRunDidInTheOrderItSaidIt(t *testing.T) {
	ctx := context.Background()
	l, got := raising()
	conv := contract.ConversationIDFromInt64(21)
	door := newNotices()
	if err := l.Raise(ctx, conv, "/project", door, nil); err != nil {
		t.Fatalf("the raise failed: %v", err)
	}
	pipe := (*got)[0].cli
	pipe.DeliverLine(`{"type":"agent_start"}`)
	pipe.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"thinking_delta","contentIndex":0,"delta":"counting to three"}}`)
	pipe.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"thinking_end","contentIndex":0}}`)
	pipe.DeliverLine(`{"type":"tool_execution_start","toolCallId":"call-1","toolName":"bash","args":{"command":"ls"}}`)
	pipe.DeliverLine(`{"type":"tool_execution_end","toolCallId":"call-1","toolName":"bash","result":{"content":[{"type":"text","text":"file one"}]}}`)
	pipe.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","contentIndex":1,"delta":"done"}}`)
	pipe.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"text_end","contentIndex":1}}`)
	pipe.DeliverLine(`{"type":"extension_ui_request","method":"notify","message":"the plugin has something to say"}`)
	pipe.DeliverLine(`{"type":"extension_ui_request","method":"setWidget","widget":{"name":"spinner"}}`)
	pipe.DeliverLine(`{"type":"compaction_start","reason":"manual"}`)
	pipe.DeliverLine(`{"type":"agent_settled"}`)

	arrived := door.waitFor(t, 10)
	kinds := kindsOf(arrived)
	want := []agent.NoticeKind{
		agent.NoticeBegins,
		agent.NoticeThoughtGrows, // the thought's growth, while the block is still open
		agent.NoticeWords,        // the reasoning, closed by its end marker
		agent.NoticeToolBegins,
		agent.NoticeToolEnds,
		agent.NoticeWords, // the answer, closed by its end marker
		agent.NoticeShown,
		agent.NoticeUncarryable,
		agent.NoticeReport,
		agent.NoticeSettled,
	}
	if len(kinds) != len(want) {
		t.Fatalf("the run produced %d notices (%v), want %d (%v)", len(kinds), kinds, len(want), want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("notice %d is %q, want %q: the whole sequence was %v", i, kinds[i], want[i], kinds)
		}
	}

	// What each notice carries is the fact and not the wire shape: the thinking block says what the agent
	// wrote, the finished tool call carries both halves of it, and the refusal names the thing that was
	// asked for instead of pretending the request was nothing.
	if b := arrived[1].notice.Block; b == nil || b.Kind != contract.BlockThinking || b.Text != "counting to three" {
		t.Fatalf("the growth arrived as %+v: the open thought's raw text travels while the block is open", b)
	}
	if b := arrived[2].notice.Block; b == nil || b.Kind != contract.BlockThinking || b.Text != "counting to three" {
		t.Fatalf("the reasoning arrived as %+v", b)
	}
	if b := arrived[4].notice.Block; b == nil || !b.ResultKnown || b.CallRef != "call-1" || !strings.Contains(b.ResultText, "file one") {
		t.Fatalf("the finished tool call arrived as %+v: a result has to be paired onto the call it belongs to", b)
	}
	if b := arrived[5].notice.Block; b == nil || b.Kind != contract.BlockAnswer || b.Text != "done" {
		t.Fatalf("the answer arrived as %+v", b)
	}
	if got := arrived[7].notice.AskedFor; got != "setWidget" {
		t.Fatalf("the uncarryable request named %q, want the method the agent actually asked with", got)
	}
	if b := arrived[8].notice.Block; b == nil || b.Report.Kind != contract.ReportContextCompacting {
		t.Fatalf("the compaction arrived as %+v", b)
	}
}

func TestTwoConversationsOfOneLauncherNeverShareARun(t *testing.T) {
	ctx := context.Background()
	l, got := raising()
	left, right := contract.ConversationIDFromInt64(31), contract.ConversationIDFromInt64(32)
	one, two := newNotices(), newNotices()
	if err := l.Raise(ctx, left, "/a", one, nil); err != nil {
		t.Fatalf("raise: %v", err)
	}
	if err := l.Raise(ctx, right, "/b", two, nil); err != nil {
		t.Fatalf("raise: %v", err)
	}
	// Both are mid-thought at once, and both close the thought at content index 0 — the same index,
	// because every agent numbers the pieces of its own answer from the start. A reconstruction shared
	// between two conversations would answer one reader with the other reader's reasoning.
	(*got)[0].cli.DeliverLine(`{"type":"agent_start"}`)
	(*got)[1].cli.DeliverLine(`{"type":"agent_start"}`)
	(*got)[0].cli.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"thinking_delta","contentIndex":0,"delta":"about the left conversation"}}`)
	(*got)[1].cli.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"thinking_delta","contentIndex":0,"delta":"about the right conversation"}}`)
	(*got)[0].cli.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"thinking_end","contentIndex":0}}`)
	(*got)[1].cli.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"thinking_end","contentIndex":0}}`)

	first := one.waitFor(t, 3)
	second := two.waitFor(t, 3)
	if b := first[2].notice.Block; b == nil || !strings.Contains(b.Text, "left") {
		t.Fatalf("the left conversation was told %+v", b)
	}
	if b := second[2].notice.Block; b == nil || !strings.Contains(b.Text, "right") {
		t.Fatalf("the right conversation was told %+v", b)
	}
}

func TestEveryReasonForATextChoosesTheFramePiReadsItIn(t *testing.T) {
	l := NewLauncher("pi", nil)
	conv := contract.ConversationIDFromInt64(1)

	command, carried, err := l.frame(conv, agent.Prompt{Text: "hello there", Purpose: agent.PurposeReader})
	if err != nil {
		t.Fatalf("the reader's text could not be framed: %v", err)
	}
	// The marker that keeps a reader's words a message and not a command is written by this side, and a
	// centre that had to write it itself would be spelling pi's protocol.
	if command["type"] != "prompt" || command["message"] != "[reader] hello there" || carried {
		t.Fatalf("a reader's text was framed as %v (notice carried %v)", command, carried)
	}

	// Words an agent has to read as a command travel as themselves; gluing a notice in front of them
	// would make them not a command, and the answer says so instead of losing the notice silently.
	if _, carried, err = l.frame(conv, agent.Prompt{
		Text: "/compact please", Purpose: agent.PurposeReader, CarryCutRunNotice: true,
	}); err != nil || carried {
		t.Fatalf("a slash command carried the cut-run notice (carried=%v, err=%v) when carrying it would have broken the command", carried, err)
	}

	command, carried, err = l.frame(conv, agent.Prompt{Text: "what changed?", Purpose: agent.PurposeReader, CarryCutRunNotice: true})
	if err != nil || !carried {
		t.Fatalf("ordinary words did not carry the notice the centre asked for: %v carried=%v err=%v", command, carried, err)
	}
	if message, _ := command["message"].(string); !strings.HasPrefix(message, RestartNotice) {
		t.Fatalf("the notice did not travel in front of the reader's words: %q", message)
	}

	// Text joining a turn already going is a different command, because pi says so — and it is chosen
	// here rather than named by the centre, which does not know pi's verbs.
	command, _, err = l.frame(conv, agent.Prompt{Text: "stop, do it slower", Purpose: agent.PurposeJoinsRun})
	if err != nil || command["type"] != "steer" {
		t.Fatalf("text joining a run in flight was framed as %v (err %v)", command, err)
	}

	// The ask for a missing answer is composed from the ending the adapter itself reported, and carries
	// the name of the call the turn stopped on when there was one.
	command, _, err = l.frame(conv, agent.Prompt{
		Purpose: agent.PurposeAskToEnding,
		// pi writes a call the harness never took as text in the harness's own shape, and the name inside
		// it is the fact both the ask and the journal line are about (measured 2026-11-08).
		Ending: &agent.Ending{
			Reached:   contract.RunEndingCallNotExecuted,
			StoppedOn: "let me look that up.\n<function=ripgrep>\npattern\nx\n</function>",
		},
	})
	if err != nil || command["type"] != "prompt" {
		t.Fatalf("the closing ask was framed as %v (err %v)", command, err)
	}
	if message, _ := command["message"].(string); !strings.Contains(message, "ripgrep") {
		t.Fatalf("the closing ask lost the name of the call the turn stopped on: %q", message)
	}

	// The reboot sentence names the reason the centre gave, because the reason is a fact about the bridge
	// and the standing words alone would leave the agent guessing which of its bridges went away.
	command, _, err = l.frame(conv, agent.Prompt{
		Purpose: agent.PurposeTellReboot, Reason: "the daemon restarted while this conversation was working",
	})
	if err != nil || command["type"] != "prompt" {
		t.Fatalf("the reboot notice was framed as %v (err %v)", command, err)
	}
	message, _ := command["message"].(string)
	if !strings.HasPrefix(message, RebootNotice) || !strings.Contains(message, "the daemon restarted") {
		t.Fatalf("the reboot sentence came out as %q", message)
	}

	// A reboot whose record says the cut turn left its reader without a report is asked for that report in
	// the same sentence, and is not told the turn was cut as well: the record is the fact, and it says the
	// turn reached its end. This is the pair the centre used to assert over the sentence itself (row 16.5
	// moves the assertion to where the sentence is written).
	command, _, err = l.frame(conv, agent.Prompt{
		Purpose: agent.PurposeTellReboot,
		Ending:  &agent.Ending{Reached: contract.RunEndingWithoutAnswerWords},
	})
	if err != nil || command["type"] != "prompt" {
		t.Fatalf("the reboot ask over a record ending was framed as %v (err %v)", command, err)
	}
	message, _ = command["message"].(string)
	if !strings.Contains(message, ClosingAsk) || !strings.Contains(message, "a new process of the bridge is reading this session") {
		t.Fatalf("the reboot ask over a record ending came out as %q, want the ask for the report and the new process named", message)
	}
	if strings.Contains(message, "The turn that was cut is not in your record") {
		t.Fatalf("a turn the record says reached its end was told it was cut: %q", message)
	}

	// A process the bridge ended itself at the reader's tap is woken with the standing words about that,
	// and with the reader's own ask inside them: the ask is his wording, so it travels as the reason.
	command, _, err = l.frame(conv, agent.Prompt{Purpose: agent.PurposeSelfWake, Reason: "keep going"})
	if err != nil || command["type"] != "prompt" {
		t.Fatalf("the self-restart wake-up was framed as %v (err %v)", command, err)
	}
	if message, _ := command["message"].(string); !strings.Contains(message, SelfWakeNotice) || !strings.Contains(message, "keep going") {
		t.Fatalf("the self-restart wake-up came out as %q, want the standing wake-up words carrying the reader's ask", message)
	}

	// A notice about a cut turn says what the bridge named as its reason, and the standing words when the
	// centre named none — which is the case a session that woke blind is in.
	command, _, err = l.frame(conv, agent.Prompt{Purpose: agent.PurposeTellCutRun})
	if err != nil {
		t.Fatalf("the cut-run notice could not be framed: %v", err)
	}
	if message, _ := command["message"].(string); message != RestartNotice {
		t.Fatalf("a cut-run notice with no reason named came out as %q, want the standing words alone", message)
	}

	if _, _, err = l.frame(conv, agent.Prompt{Text: "x", Purpose: agent.PromptPurpose("made-up")}); err == nil {
		t.Fatal("a purpose this side does not know was framed anyway")
	}
}

// TestTheWordsTheAgentIsGivenAreTheWordsThisSideComposed is the half a frame test cannot reach: that the
// sentence chosen for a purpose is the sentence that goes out the door, and not one the caller spelled.
// The reason is carried in, because which bridge went away is a fact about the bridge and the standing
// words alone would leave the agent guessing.
func TestTheWordsTheAgentIsGivenAreTheWordsThisSideComposed(t *testing.T) {
	ctx := context.Background()
	l, got := raising()
	conv := contract.ConversationIDFromInt64(51)
	if err := l.Raise(ctx, conv, "/project", newNotices(), nil); err != nil {
		t.Fatalf("raise: %v", err)
	}
	reason := "the daemon restarted while this conversation was working"
	if _, err := l.PromptRun(ctx, conv, agent.Prompt{
		Purpose:  agent.PurposeTellReboot,
		Reason:   reason,
		Patience: quickReadWait,
	}); err != nil {
		t.Fatalf("the notice could not be sent: %v", err)
	}
	want := RebootNotice + " The bridge names the reason it gave up on the run: " + reason
	if message := (*got)[0].promptText(); message != want {
		t.Fatalf("the agent was given %q, want %q", message, want)
	}
}

// TestTheFiguresAndTheModelComeFromThisConversationsOwnHarness is the read behind a status line: what the
// agent says about itself, and which model is saying it. Both are asked of the process standing for that
// conversation, and a conversation with no process is answered with the fact rather than with zeros — a
// status line that shows 0% for a session nobody raised is a lie about a figure it never read.
func TestTheFiguresAndTheModelComeFromThisConversationsOwnHarness(t *testing.T) {
	ctx := context.Background()
	l, _ := raising()
	conv := contract.ConversationIDFromInt64(61)
	if err := l.Raise(ctx, conv, "/project", newNotices(), nil); err != nil {
		t.Fatalf("raise: %v", err)
	}

	stats, err := l.Stats(ctx, conv)
	if err != nil {
		t.Fatalf("the figures could not be read: %v", err)
	}
	if stats.ContextUsed != 1234 || stats.ContextWindow != 200000 || stats.Input != 10 || stats.Output != 4 || stats.Total != 14 {
		t.Fatalf("the agent's figures arrived as %+v", stats)
	}

	ref, err := l.AnsweringModel(ctx, conv)
	if err != nil {
		t.Fatalf("the model could not be read: %v", err)
	}
	if ref.Provider != "anthropic" || ref.ID != "claude-sonnet-4-5" {
		t.Fatalf("the model arrived as %+v: the identifiers are the agent's own words, not this side's", ref)
	}

	absent := contract.ConversationIDFromInt64(62)
	if _, err := l.Stats(ctx, absent); err != agent.ErrHarnessGone {
		t.Fatalf("figures for a conversation with no harness errored %v", err)
	}
	if _, err := l.AnsweringModel(ctx, absent); err != agent.ErrHarnessGone {
		t.Fatalf("the model for a conversation with no harness errored %v", err)
	}
}

func TestAPromptTheAgentTookIsReportedAsTakenAndNotAsAStartedRun(t *testing.T) {
	ctx := context.Background()
	l, got := raising()
	first, second := contract.ConversationIDFromInt64(41), contract.ConversationIDFromInt64(42)
	if err := l.Raise(ctx, first, "/project", newNotices(), nil); err != nil {
		t.Fatalf("raise: %v", err)
	}
	if err := l.Raise(ctx, second, "/project", newNotices(), nil); err != nil {
		t.Fatalf("raise: %v", err)
	}
	// pi's own two answers, delivered as they come back.
	(*got)[0].mu.Lock()
	(*got)[0].auto = func(id, command string) string {
		return `{"type":"response","id":"` + id + `","command":"` + command + `","success":true,"data":{"disposition":"handled"}}`
	}
	(*got)[0].mu.Unlock()
	result, err := l.PromptRun(ctx, first, agent.Prompt{Text: "/status", Purpose: agent.PurposeReader})
	if err != nil {
		t.Fatalf("the send failed: %v", err)
	}
	if result.Disposition != agent.DispositionConsumed {
		t.Fatalf("a text pi said it handled is reported as %q: no run opened, and a centre that waited for one would wait forever", result.Disposition)
	}

	(*got)[1].mu.Lock()
	(*got)[1].auto = func(id, command string) string {
		return `{"type":"response","id":"` + id + `","command":"` + command + `","success":true,"data":{"disposition":"queued"}}`
	}
	(*got)[1].mu.Unlock()
	result, err = l.PromptRun(ctx, second, agent.Prompt{Text: "slower", Purpose: agent.PurposeJoinsRun})
	if err != nil {
		t.Fatalf("the steer failed: %v", err)
	}
	if result.Disposition != agent.DispositionQueued {
		t.Fatalf("a steer pi queued is reported as %q", result.Disposition)
	}
}
