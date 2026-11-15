package bot

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// Row 7.3 of openspec/changes/carry-agent-questions-to-the-interface: the interface side proves it
// understands a question that arrives from the agent. Requirement `agent-questions`, "An interface
// understands that a question can arrive from the agent" - a question is something the interface is asked
// to put in front of the reader on the controls it already owns, never answer text and never the outcome
// line of a run; it stays open until the reader answers or refuses it; a refusal is reported as the
// reader's own refusal; and the interface learns all of this from the centre's own question concept, never
// from the record that produced it.
//
// The seam this file must not cross: the kernel facade names (`select`, `confirm`, `input`, `editor` on the
// extension-UI sub-protocol, the request type `extension_ui_request`, and the third-party ask tool's name)
// belong to `internal/agent/pi`, which maps them into `agent.Dialog`. Nothing in this package reads them,
// and TestTheBridgeReadsNoAgentDialogFacadeName keeps that true rather than assuming it.

const agentQuestionPrompt = "Что берём дальше?"
const agentQuestionChat int64 = 42

// agentQuestionHarness is the centre these tests stand on. It holds the questions this chat has not
// answered, the way `DialogLedger` does, and it records every way the interface reached it: which handle
// was answered by a tap, which was refused, and never with what invented value.
type agentQuestionHarness struct {
	// stubAgent carries the ports a run touches that this row is not about (the draft door, the agent
	// door, the status line), so the run path here behaves exactly as it does in every other bridge test.
	stubAgent
	open     []manager.OpenDialog
	refused  []string
	answered []string
}

func (h *agentQuestionHarness) OpenAnswerableQuestions(int64) []manager.OpenDialog { return h.open }

func (h *agentQuestionHarness) OpenAnswerableQuestionCount(int64) int { return len(h.open) }

func (h *agentQuestionHarness) AnswerDialogIndex(_ int64, token string, index int) bool {
	h.answered = append(h.answered, fmt.Sprintf("%s:%d", token, index))
	return true
}

func (h *agentQuestionHarness) RefuseDialog(_ int64, token string) bool {
	h.refused = append(h.refused, token)
	return true
}

func (h *agentQuestionHarness) AnswerSoleQuestion(int64, string) (manager.OpenDialog, bool) {
	return manager.OpenDialog{}, false
}

// agentQuestionBridge builds a bridge wired through one centre, with the state a run leaves behind: the
// draft a question closed, and the fresh stream the run goes on to after being asked.
func agentQuestionBridge(t *testing.T, h *agentQuestionHarness) (*Bot, *fakeTransport) {
	t.Helper()
	ft := &fakeTransport{}
	b := &Bot{
		tg:           ft,
		drafts:       map[int64]*tui.Draft{},
		bufferStates: map[int64]*tui.BufferWindow{},
		batches:      map[int64]*tui.BatchRun{},
		stoppedChats: map[int64]bool{},
	}
	wireAllPorts(b, h)
	return b, ft
}

// askAgentQuestion carries one question the centre holds, on the event the centre publishes it with. The
// words and the handle are the centre's: this test gives the prompt and the options, and never a method
// name, because the interface is not supposed to be able to see one.
func askAgentQuestion(b *Bot) {
	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.QuestionAsked,
		Conversation: contract.ConversationIDFromInt64(agentQuestionChat),
		AnswerToken:  "11",
		Text:         agentQuestionPrompt,
		Options:      []string{"слои", "новый change"},
		Recommended:  "новый change",
	})
}

// goOnAfterAsking is the run going on after its question was delivered, which the telegram-bridge
// requirement "A question reaches the chat on a stream that has been closed" already promises: the content
// after the question travels on a stream that started fresh. The run-end event is then handed over the way
// the centre hands it over, with the cause the adapter measured on it.
func goOnAfterAsking(b *Bot, text, cause string) {
	ctx := context.Background()
	b.handleStreamEvent(ctx, contract.Event{
		Kind:         contract.RunStart,
		Conversation: contract.ConversationIDFromInt64(agentQuestionChat),
	})
	b.handleStreamEvent(ctx, contract.Event{
		Kind:         contract.RunEnd,
		Conversation: contract.ConversationIDFromInt64(agentQuestionChat),
		Text:         text,
		Cause:        contract.StopCause(cause),
	})
}

func allDeliveries(ft *fakeTransport) []delivered {
	return append(plainDeliveries(ft), richDeliveries(ft)...)
}

// TestAQuestionFromTheAgentReachesTheReaderOnControlsAndNeverAsAnAnswer is the requirement's first shape:
// the interface is asked to put the question in front of the reader, on the controls it already owns - one
// control per option plus the refusal control - and the words of the question travel as a question, never
// as the run's answer text and never as its outcome line. The run then closes with its own words, and
// those words are a different message from the one the question rode on.
func TestAQuestionFromTheAgentReachesTheReaderOnControlsAndNeverAsAnAnswer(t *testing.T) {
	h := &agentQuestionHarness{open: []manager.OpenDialog{{Token: "11", Prompt: agentQuestionPrompt}}}
	b, ft := agentQuestionBridge(t, h)

	askAgentQuestion(b)

	var asked []delivered
	for _, d := range allDeliveries(ft) {
		if strings.Contains(d.text, agentQuestionPrompt) {
			asked = append(asked, d)
		}
	}
	if len(asked) != 1 {
		t.Fatalf("the question reached the chat %d times, want once as its own message: %s",
			len(asked), describeDeliveries(allDeliveries(ft)))
	}
	if !asked[0].menu {
		t.Fatalf("the reader was asked in words and given no control to answer with: %s",
			describeDeliveries(allDeliveries(ft)))
	}
	for _, option := range []string{"слои", "новый change"} {
		if !strings.Contains(asked[0].text, option) {
			t.Fatalf("the option %q was not offered to the reader: %q", option, asked[0].text)
		}
	}

	goOnAfterAsking(b, "готово", "stop")

	if got := len(ft.editedTexts); got != 0 {
		t.Fatalf("the run rewrote a message instead of delivering its answer: %v", ft.editedTexts)
	}
	var answer []delivered
	for _, d := range allDeliveries(ft) {
		if strings.Contains(d.text, "готово") {
			answer = append(answer, d)
		}
	}
	if len(answer) != 1 {
		t.Fatalf("the run's own words reached the chat %d times, want once: %s",
			len(answer), describeDeliveries(allDeliveries(ft)))
	}
	if strings.Contains(answer[0].text, agentQuestionPrompt) {
		t.Fatalf("the answer message carried the words of the question, so the reader cannot tell an answer from a question: %q", answer[0].text)
	}
	if answer[0].menu {
		t.Fatalf("the answer travelled on the question's controls: %s", describeDeliveries(answer))
	}
	// The outcome lines this interface owns are the last thing a run says; a question is not one of them.
	for _, code := range []tui.Code{tui.RunClosedWithoutAnswer, tui.RunClosedCallNotExecuted, tui.RunInterrupted} {
		for _, d := range allDeliveries(ft) {
			if strings.Contains(d.text, tui.Sentence(code)) || strings.Contains(d.text, tui.ToTelegram(tui.Sentence(code))) {
				t.Fatalf("the run closed with the outcome line %q while its question is a different thing the reader is asked: %q", code, d.text)
			}
		}
	}
}

// TestAQuestionTheCentreStillHoldsOpenKeepsItsControlsWhileItsRunCloses is the scenario "A question
// arrives while its run is closing", read together with "A run holds the question it ended with": the
// centre already refuses to ask such a run for words it never wrote (`Session.holdForClosingAsk` turns the
// ask away while `dialogLedger().OpenCount(conv) > 0`), and the reader is standing in front of the controls
// right now. The interface must say the same thing with its hands: take nothing off that message, and send
// no line saying the run wrote no answer - the reader owes the question an answer, not the run an apology.
//
// What stays untouched is the other half, measured on 2026-11-02: eight taps on controls whose dialog the
// centre had already closed. That shape is the next test, and the re-ask rule (row 4.4 of
// stale-question-controls-and-late-callback-answers, pinned here by the harness answering nothing) still
// asks the unanswered question again at the start of the next run.
func TestAQuestionTheCentreStillHoldsOpenKeepsItsControlsWhileItsRunCloses(t *testing.T) {
	// The harness holds the question with no kind spelled out on purpose: the interface reaches the question
	// through the centre's event - a handle, a prompt, options - and never asks what kind of dialog the
	// asking side built, because that kind is the asking side's own concept (design D2).
	h := &agentQuestionHarness{open: []manager.OpenDialog{{Token: "11", Prompt: agentQuestionPrompt}}}
	b, ft := agentQuestionBridge(t, h)

	askAgentQuestion(b)
	goOnAfterAsking(b, "", string(contract.RunEndingWithoutAnswerWords))

	if len(ft.editedTexts) != 0 {
		t.Fatalf("the controls of a question the centre still holds were taken away when its run closed: %v; the reader is answering that question right now", ft.editedTexts)
	}
	for _, m := range ft.editedTextMarkup {
		t.Fatalf("a question the centre holds open was edited with markup %#v, want no edit at all", m)
	}
	for _, d := range allDeliveries(ft) {
		for _, code := range []tui.Code{tui.RunClosedWithoutAnswer, tui.QuestionClosed} {
			if strings.Contains(d.text, tui.Sentence(code)) || strings.Contains(d.text, tui.ToTelegram(tui.Sentence(code))) {
				t.Fatalf("the interface said %q while the question of that run is still open: %q", code, d.text)
			}
		}
	}
}

// TestTheControlsOfAQuestionTheCentreClosedComeOffWhenTheRunCloses is the shape the interface may not
// forget: a run ending with a question the centre no longer holds - the dialog closed, so the wait is
// resolved and nothing behind the control can answer - leaves the controls dead. This is the measured
// failure of 2026-11-02 (eight taps on controls of a question refused as conversation_closed), and it is
// what the centre's own account of the question decides, not the run's ending by itself.
//
// The no-answer line is pinned here as well: with no question open, a run that carried none still gets the
// line written for it. The suppression above is about an open question, not a blanket silence.
func TestTheControlsOfAQuestionTheCentreClosedComeOffWhenTheRunCloses(t *testing.T) {
	h := &agentQuestionHarness{open: nil}
	b, ft := agentQuestionBridge(t, h)

	askAgentQuestion(b)
	goOnAfterAsking(b, "", string(contract.RunEndingWithoutAnswerWords))

	if len(ft.editedTexts) != 1 {
		t.Fatalf("the dead controls were removed %d times, want exactly once: %v", len(ft.editedTexts), ft.editedTexts)
	}
	if !strings.Contains(ft.editedTexts[0], tui.Sentence(tui.QuestionClosed)) {
		t.Fatalf("the closed question was left without the reason it is closed: %q", ft.editedTexts[0])
	}
	if !strings.Contains(ft.editedTexts[0], agentQuestionPrompt) {
		t.Fatalf("the words the reader was asked were erased: %q", ft.editedTexts[0])
	}
	rows, ok := ft.editedTextMarkup[0]["inline_keyboard"].([][]map[string]any)
	if !ok || len(rows) != 0 {
		t.Fatalf("controls of a question nothing waits behind were left standing: %#v", ft.editedTextMarkup[0])
	}
	if got, want := oneClosingLine(t, ft), sentenceAsDelivered(tui.RunClosedWithoutAnswer); got != want {
		t.Errorf("the run closed with no answer and no open question, and the line was %q, want %q", got, want)
	}
}

// TestARefusalTapOnAnAgentQuestionIsCarriedAsTheReadersOwnRefusal: the reader's refusal travels as a
// refusal, on the handle the centre issued, and no option is picked in its place. The asking side decides
// what a refusal means for the run - this interface names the act and carries the mark of it on the message
// the reader tapped, so the refusal is never read as a dropped tap.
func TestARefusalTapOnAnAgentQuestionIsCarriedAsTheReadersOwnRefusal(t *testing.T) {
	const prompt = "Как назвать выбор?"
	cb := tappedCallback(t, -1)
	chat := strconv.FormatInt(cb.Message.Chat.ID, 10)
	h := &agentQuestionHarness{open: []manager.OpenDialog{{Token: "7", Prompt: prompt}}}
	b, ft := agentQuestionBridge(t, h)

	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.QuestionAsked,
		Conversation: contract.ConversationID(chat),
		AnswerToken:  "7",
		Text:         prompt,
		Options:      []string{"контролами", "текстом"},
	})
	if err := b.HandleDialogCallback(context.Background(), cb); err != nil {
		t.Fatalf("the tap path failed: %v", err)
	}

	if len(h.refused) != 1 || h.refused[0] != "7" {
		t.Fatalf("the refusal did not reach the centre as a refusal of its own handle: %v", h.refused)
	}
	if len(h.answered) != 0 {
		t.Fatalf("a refusal was answered with an invented option: %v", h.answered)
	}
	if len(ft.editedTexts) != 1 {
		t.Fatalf("the refusal left %d edits on the question message, want the one mark of it: %v", len(ft.editedTexts), ft.editedTexts)
	}
	if !strings.Contains(ft.editedTexts[0], tui.Sentence(tui.QuestionRefusalTaken)) {
		t.Fatalf("the reader's refusal was not marked as taken on the message it was made on: %q", ft.editedTexts[0])
	}
	if !strings.Contains(ft.editedTexts[0], prompt) {
		t.Fatalf("the words of the refused question were erased: %q", ft.editedTexts[0])
	}
	rows, ok := ft.editedTextMarkup[0]["inline_keyboard"].([][]map[string]any)
	if !ok || len(rows) != 0 {
		t.Fatalf("controls were left standing under a refusal that closed the question: %#v", ft.editedTextMarkup[0])
	}
}

// TestTheBridgeReadsNoAgentDialogFacadeName is the seam this row must not cross, made executable at the
// package that owns the interface side. The kernel names the four dialogs of its extension-UI sub-protocol
// (`select`, `confirm`, `input`, `editor` on `extension_ui_request`), and the question tool a reader
// installs today is named by its package. All of that belongs to the mapping in `internal/agent/pi`; the
// bridge learns about a question from the centre's own event - a kind, a handle, a prompt, options - and
// from nothing else.
//
// The rendering package keeps its own copy of this guard (`TestARenderingDecisionReadsNoAgentProtocolShape`
// in internal/ui/telegram/rendering_boundary_test.go, whose banned list row 7.3 widened). This one covers
// the half that guard cannot see: this package's own sources.
func TestTheBridgeReadsNoAgentDialogFacadeName(t *testing.T) {
	banned := []string{
		"extension_ui_request",
		"ask_user_question",
		"AskUserQuestion",
		"rpiv-ask-user-question",
		"select",
		"confirm",
		"input",
		"editor",
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("the package's own sources cannot be read: %v", err)
	}
	checked := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		checked++
		data, err := os.ReadFile(filepath.Join(".", name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "//") {
				continue
			}
			for _, word := range banned {
				if strings.Contains(trimmed, "\""+word+"\"") {
					t.Fatalf("%s:%d names a kernel dialog facade or a package tool name (%s): the bridge reads a question from the centre's own event, not from the record that produced it\n  %s",
						name, i+1, word, trimmed)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatalf("no source file of this package was scanned, so nothing was measured")
	}
}
