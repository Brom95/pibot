package bot

// lanes_rows_4_1_4_3_tests — the three working sides of the bridge, and what may not wait on what.
//
// Row 4.1 claims the bridge recognises a command it answers itself before it has chosen the side that update
// is handed to, so no control can be put behind the work it is naming. Row 4.3 claims the split buys speed
// without losing order where order is owed: two texts of one chat are still worked in the order they arrived.
//
// The tests are driven through dispatchBatch - the one place the poll loop decides anything about an update -
// and through workQueuedUpdates, which is what a working side is. Neither is started as a background goroutine
// where the test can avoid it: a side worked in the test's own goroutine finishes its queue deterministically,
// so the order a test asserts is the order the side was handed, not the order a scheduler happened to choose.
// The one goroutine here is the prompt side, because row 4.1's claim needs a side that is *still inside* the
// handover while a control is worked, and only a real park can hold one open.

import (
	"context"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// laneProbe is the agent side of a bridge under a lane test. It does two things a stubAgent cannot: it says
// out loud, on a channel, when a control reached the cut, and it holds the prompt side inside SendPrompt for
// as long as the test wants - which is what "mid-handover" means at this layer (a prompt is answered when the
// run that took it ends, so the send is where the prompt side stands still).
type laneProbe struct {
	stubAgent
	cutDone   chan manager.CutOutcome
	questions []manager.OpenDialog
}

// The dialog door of the same agent side, carried so a test can say what the chat is answering. A lane test
// cares about it because a message that answers an open question is not a prompt, and the side it belongs to
// follows from that (controlAnswerUpdate).
func (p *laneProbe) OpenAnswerableQuestions(int64) []manager.OpenDialog { return p.questions }

func (p *laneProbe) OpenAnswerableQuestionCount(int64) int { return len(p.questions) }

func (p *laneProbe) AnswerDialogIndex(int64, string, int) bool { return false }

func (p *laneProbe) RefuseDialog(int64, string) bool { return false }

func (p *laneProbe) AnswerSoleQuestion(int64, string) (manager.OpenDialog, bool) {
	return manager.OpenDialog{}, false
}

func (p *laneProbe) CutRun(ctx context.Context, chatID int64, why string) manager.CutResult {
	res := p.stubAgent.CutRun(ctx, chatID, why)
	if p.cutDone != nil {
		p.cutDone <- res.Outcome
	}
	return res
}

// laneQueues is the three working sides of Run, with the ledger that moves the poll offset along the prefix of
// finished work. The queues are buffered so a hand-off never blocks in a test that has not started a worker yet.
type laneQueues struct {
	prompts, answers, controls chan *telegram.TelegramUpdate
	ledger                     *pollLedger
}

func newLaneQueues() laneQueues {
	return laneQueues{
		prompts:  make(chan *telegram.TelegramUpdate, 8),
		answers:  make(chan *telegram.TelegramUpdate, 8),
		controls: make(chan *telegram.TelegramUpdate, 8),
		ledger:   newPollLedger(0, func(int64) {}),
	}
}

// hand returns the three channels as the receive-side values workQueuedUpdates wants, and closes them so a
// side worked in the test's goroutine ends once its queue is empty.
func (q laneQueues) hand() {
	close(q.prompts)
	close(q.answers)
	close(q.controls)
}

// dispatch is the poll loop's whole decision about a batch, with an offset the caller can watch.
func (b *Bot) dispatch(q laneQueues, updates ...*telegram.TelegramUpdate) (dispatchResult, int64) {
	batch := make([]telegram.TelegramUpdate, 0, len(updates))
	for _, u := range updates {
		batch = append(batch, *u)
	}
	offset := int64(0)
	res := b.dispatchBatch(context.Background(), context.Background(), batch, q.ledger, q.prompts, q.answers, q.controls, &offset)
	return res, offset
}

func numbered(updateID int64, text string) *telegram.TelegramUpdate {
	u := messageUpdate(text)
	u.UpdateID = updateID
	return u
}

// pressed is a tap of the same chat the texts come from. Two things a real Telegram press carries and a bare
// Callback literal does not: the Message the control sits on, which is where this bridge reads the chat from,
// and the From of the reader who pressed it - without which a press that arrives after the first message of the
// chat has registered its user is refused as not the allowed user's.
func pressed(updateID int64, data string) *telegram.TelegramUpdate {
	u := callbackUpdate(data)
	u.UpdateID = updateID
	u.Callback.From = &telegram.TelegramUser{ID: 42}
	u.Callback.Chat = telegram.TelegramChat{ID: 42, Type: "private"}
	u.Callback.Message = &telegram.TelegramMessage{
		ID:   7,
		Chat: telegram.TelegramChat{ID: 42, Type: "private"},
		Date: 1,
	}
	return u
}

// TestAControlIsWorkedWhileAPromptIsStillInTheHandover is row 4.1's Verify line in one shape: a reader text
// stands mid-handover on the prompt side - the send that waits for the run to answer has been entered and has
// not come back - and the /stop that arrives after it is worked anyway.
//
// This is the trap the reader of 2026-11-06 fell into: with one working side, his five presses for a stop were
// fetched and then queued behind the run they were typed to end, which went on for 4 min 18.7 s more
// (research.md of emergency-stop-for-runs, "The live wedge"). A control that ends a run may not wait for it.
func TestAControlIsWorkedWhileAPromptIsStillInTheHandover(t *testing.T) {
	probe := &laneProbe{cutDone: make(chan manager.CutOutcome, 4)}
	probe.sendPark = make(chan struct{})
	probe.sendParked = make(chan struct{})
	probe.cutOutcome = contract.RunStopAcknowledged

	b, _ := newRecordBot(t)
	wireAllPorts(b, probe)
	ft, ok := b.tg.(*fakeTransport)
	if !ok {
		t.Fatalf("the bridge was not built over the fake transport this package uses")
	}

	q := newLaneQueues()
	ctx := context.Background()
	var promptSide sync.WaitGroup
	promptSide.Add(1)
	go func() {
		defer promptSide.Done()
		b.workQueuedUpdates(ctx, q.prompts, q.ledger)
	}()

	text := numbered(1, "проработай правку до конца")
	stop := numbered(2, "/stop")
	if res, offset := b.dispatch(q, text, stop); res != dispatchDone {
		t.Fatalf("the batch ended with %v before it had handed everything over", res)
	} else if offset != 3 {
		t.Fatalf("the offset moved to %d for two updates handed over", offset)
	}

	// The prompt side is inside the send now. Until the test closes sendPark, that side cannot move.
	<-probe.sendParked

	q.hand()
	b.workQueuedUpdates(ctx, q.controls, q.ledger)

	var outcome manager.CutOutcome
	select {
	case outcome = <-probe.cutDone:
	default:
		t.Fatalf("the /stop was never worked while the prompt side stood in its handover: sends=%v", ft.sentTexts)
	}
	if outcome != contract.RunStopAcknowledged {
		t.Fatalf("the stop came back as %q, not the acknowledged cut the agent side reports", outcome)
	}
	select {
	case <-probe.sendPark:
		t.Fatalf("the prompt side was let go before the test released it")
	default:
	}
	if len(probe.promptCalls) != 1 || probe.promptCalls[0].text != "проработай правку до конца" {
		t.Fatalf("the reader text did not reach the prompt side on its own: %+v", probe.promptCalls)
	}
	// The chat is told which stop it got, on the lane that answered - not left holding a status line that
	// says nothing happened.
	notice := unescapeTelegram(strings.Join(ft.sentTexts, "\n"))
	if !strings.Contains(notice, "принял остановку") {
		t.Fatalf("the chat was not told which stop it got: %q", notice)
	}

	close(probe.sendPark)
	promptSide.Wait()
}

// TestTheDialogAnswerStillReachesTheAnswersLaneItAlwaysUsed is the other half of row 4.1's Verify line: the
// control lane must not swallow the traffic the answers lane was made for. A press on a question this daemon
// put in front of the chat, and a message that answers an open text question, both belong to the answers side,
// because the run that asked can only end once the answer is worked out.
func TestTheDialogAnswerStillReachesTheAnswersLaneItAlwaysUsed(t *testing.T) {
	probe := &laneProbe{}
	b, _ := newRecordBot(t)
	wireAllPorts(b, probe)
	// A text of a chat with nothing open is a prompt, and it stays on the prompt side.
	if got := b.laneOf(numbered(10, "просто текст читателя")); got != lanePrompts {
		t.Fatalf("a reader text was pulled off the prompt side to the %s side", got)
	}
	probe.questions = []manager.OpenDialog{{Token: "q1", Prompt: "Which of the two?"}}
	if got := b.laneOf(callbackUpdate(tui.DialogCallbackPrefix + "q1")); got != laneAnswers {
		t.Fatalf("a press answering a dialog question was handed the %s side, and the run that asked it waits on that press", got)
	}
	if got := b.laneOf(numbered(9, "да, делай так")); got != laneAnswers {
		t.Fatalf("a message the chat is answering with was handed the %s side", got)
	}
	// What the answers lane was never for stays where it was: a press that rebuilds a screen can wait as
	// long as a run can, and two presses of one screen are read best in the order they were pressed.
	if got := b.laneOf(callbackUpdate("nav:action:detail")); got != lanePrompts {
		t.Fatalf("a settings press was pulled to the %s side, where it can delay the work a reader is waiting on", got)
	}
	// And the same words with the question gone are a prompt again: they are the reader's own text, not an
	// answer to anything.
	probe.questions = nil
	if got := b.laneOf(numbered(11, "да, делай так")); got != lanePrompts {
		t.Fatalf("words the chat is not answering with were handed the %s side", got)
	}
}

// TestTwoReaderTextsOfOneChatAreHandedOverInTheOrderTheyArrived is row 4.3. Three updates of one chat arrive in
// one fetch: a text, a control of the same chat, another text. The two texts must be handed to the prompt side
// in the order they were read - and the control between them must not be handed to that side at all, which is
// what makes the sentence "in the order they arrived" about the reader's texts rather than about everything the
// chat ever sent.
//
// The split is allowed to reorder a control past a text of the same chat, and does (the Master named that on
// 2026-11-06); it is not allowed to reorder two texts, because a reader who writes "stop" and then "no wait,
// do it this way" must not have his second thought worked first.
func TestTwoReaderTextsOfOneChatAreHandedOverInTheOrderTheyArrived(t *testing.T) {
	probe := &laneProbe{cutDone: make(chan manager.CutOutcome, 4)}
	b, _ := newRecordBot(t)
	wireAllPorts(b, probe)

	q := newLaneQueues()
	first := numbered(10, "сначала вот это")
	press := pressed(11, "nav:action:stop")
	second := numbered(12, "а потом вот это")

	if res, offset := b.dispatch(q, first, press, second); res != dispatchDone {
		t.Fatalf("the batch ended with %v before it had handed everything over", res)
	} else if offset != 13 {
		t.Fatalf("the offset moved to %d, not past the last update handed over", offset)
	}

	q.hand()
	ctx := context.Background()
	b.workQueuedUpdates(ctx, q.prompts, q.ledger)
	b.workQueuedUpdates(ctx, q.controls, q.ledger)
	b.workQueuedUpdates(ctx, q.answers, q.ledger)

	if len(probe.promptCalls) != 2 {
		t.Fatalf("the prompt side was handed %d updates, not the two texts of this chat: %+v",
			len(probe.promptCalls), probe.promptCalls)
	}
	if probe.promptCalls[0].text != "сначала вот это" || probe.promptCalls[1].text != "а потом вот это" {
		t.Fatalf("the two texts of one chat were worked out of order: %q then %q",
			probe.promptCalls[0].text, probe.promptCalls[1].text)
	}
	if len(probe.abortedChats) != 1 || probe.abortedChats[0] != 42 {
		t.Fatalf("the control between the two texts did not reach the cut on its own side: %v", probe.abortedChats)
	}
	// The offset the next start reads is the prefix of finished work across all three sides, not the last id
	// one side happened to finish.
	if acked := q.ledger.acknowledged(); acked != 12 {
		t.Fatalf("the ledger acknowledged offset %d after every side finished its queue", acked)
	}
}

// TestTheCommandsTheBridgeAnswersAreTheCommandsTheLanesKnowAbout is row 5.3's predicate half, and it is written
// as a drift pin rather than a list: the set the lanes recognise is held against the dispatcher's own switch,
// read out of the source of the function that answers the commands. A command the bridge answers which is
// missing from bridgeCommands waits behind whatever the prompt side is standing in, and that is exactly the
// bug this change set out to end - so it is not allowed to arrive by editing one list and forgetting the other.
func TestTheCommandsTheBridgeAnswersAreTheCommandsTheLanesKnowAbout(t *testing.T) {
	src, err := os.ReadFile("bot.go")
	if err != nil {
		t.Fatalf("cannot read the bridge's own module: %v", err)
	}
	body := string(src)
	at := strings.Index(body, "func (b *Bot) HandleUpdate(")
	if at < 0 {
		t.Fatalf("the bridge no longer carries HandleUpdate, where the command switch lives")
	}
	switchAt := strings.Index(body[at:], "cmd, args := parseCommand(msg.Text)")
	if switchAt < 0 {
		t.Fatalf("HandleUpdate no longer parses a command out of the message text")
	}
	rest := body[at+switchAt:]
	caseAt := strings.Index(rest, "switch cmd {")
	if caseAt < 0 {
		t.Fatalf("HandleUpdate no longer switches on the command word")
	}
	rest = rest[caseAt:]
	if end := strings.Index(rest, "\n\tdefault:"); end < 0 {
		t.Fatalf("the command switch no longer ends in a default branch, which is what sends a message to the agent")
	} else {
		rest = rest[:end]
	}

	// Constant spellings of command words are resolved from the package's own const declarations, so a case
	// written as restartCommandName is compared as the word the reader types.
	consts := map[string]string{}
	for _, file := range []string{"bot.go", "restart.go"} {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("cannot read %s: %v", file, err)
		}
		for _, m := range regexp.MustCompile(`const (\w+CommandName) = "([^"]+)"`).FindAllStringSubmatch(string(text), -1) {
			consts[m[1]] = m[2]
		}
	}

	answered := map[string]bool{}
	for _, line := range strings.Split(rest, "\n") {
		trimmed := strings.TrimSpace(line)
		guard, ok := strings.CutPrefix(trimmed, "case ")
		if !ok {
			continue
		}
		labels := strings.Split(strings.TrimSuffix(guard, ":"), ",")
		for _, label := range labels {
			label = strings.TrimSpace(label)
			if unq, err := strconv.Unquote(label); err == nil {
				answered[unq] = true
				continue
			}
			word, ok := consts[label]
			if !ok {
				t.Fatalf("the command switch answers a case written as %q, which this test cannot read as a word the reader types", label)
			}
			answered[word] = true
		}
	}

	for word := range answered {
		if !bridgeCommands[word] {
			t.Errorf("the bridge answers /%s itself, but the lanes do not know it is a control: it waits behind whatever the prompt side is standing in", word)
		}
	}
	for word := range bridgeCommands {
		if !answered[word] {
			t.Errorf("the lanes treat /%s as a control, but the command switch has no case for it: the reader's message falls through to the agent", word)
		}
	}

	b, _ := newRecordBot(t)
	for word := range answered {
		u := numbered(1, "/"+word)
		if got := b.laneOf(u); got != laneControls {
			t.Errorf("a typed /%s was handed the %s side, not the controls side", word, got)
		}
		edited := editedUpdate("/" + word)
		if got := b.laneOf(edited); got != laneControls {
			t.Errorf("an edited /%s was handed the %s side, not the controls side", word, got)
		}
	}
	// The emergency buttons are the taps that leave the prompt side, and they reach the controls side in the
	// grammar the start screen sends them in.
	for _, tap := range []string{"nav:action:stop", "nav:action:reboot"} {
		if got := b.laneOf(callbackUpdate(tap)); got != laneControls {
			t.Errorf("a press on %s was handed the %s side; a control that ends a run may not wait for it", tap, got)
		}
	}
	// And a message that is not one of the bridge's words still belongs to the agent's side: what a reader
	// installs in his own settings folder is the bridge's blind spot by design (D7 of the design notes).
	if got := b.laneOf(numbered(1, "/search-config pibot")); got != lanePrompts {
		t.Fatalf("a command the bridge has never heard of was pulled to the %s side; pi answers it on the run's side", got)
	}
}
