package manager

import (
	"context"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// recordingHub keeps every event the centre publishes, so a test can say what reached the reader-facing
// side instead of trusting that a question went somewhere.
type recordingHub struct {
	events chan contract.Event
}

func newRecordingHub() *recordingHub { return &recordingHub{events: make(chan contract.Event, 16)} }

func (h *recordingHub) Publish(e contract.Event)           { h.events <- e }
func (h *recordingHub) Subscribe(ch chan contract.Event)   {}
func (h *recordingHub) Unsubscribe(ch chan contract.Event) {}

func (h *recordingHub) next(t *testing.T) contract.Event {
	t.Helper()
	select {
	case e := <-h.events:
		return e
	case <-time.After(2 * time.Second):
		t.Fatalf("no event reached the reader-facing side; a question the agent asked never left the centre")
	}
	return contract.Event{}
}

// TestAnAskedQuestionReachesTheChatAndAnAnswerResumesTheRun is row 2.1: the question the agent asked
// reaches the chat as one report naming its prompt, its options and the token an answer comes back on,
// and the answer is what releases the waiting ask. It fails while the centre holds no open questions,
// which is today: the record the agent emitted is read by nobody.
func TestAnAskedQuestionReachesTheChatAndAnAnswerResumesTheRun(t *testing.T) {
	hub := newRecordingHub()
	ledger := NewDialogLedger(hub)
	conv := contract.ConversationID("chat-1")
	asked := make(chan agent.DialogAnswer, 1)
	go func() {
		asked <- ledger.Ask(context.Background(), conv, agent.Dialog{
			ID: "u-1", Kind: agent.DialogChoice, Prompt: "Which one?", Options: []string{"first", "second"},
		})
	}()

	event := hub.next(t)
	if event.Kind != contract.QuestionAsked {
		t.Fatalf("the chat was sent a %q instead of a question the reader can answer", event.Kind)
	}
	if event.Conversation != conv {
		t.Fatalf("the question reached chat %q, and only the chat that was asked may answer it", event.Conversation)
	}
	if event.Text != "Which one?" {
		t.Fatalf("prompt %q", event.Text)
	}
	if len(event.Options) != 2 || event.Options[0] != "first" || event.Options[1] != "second" {
		t.Fatalf("options %v: a reader cannot choose from a list that was not carried", event.Options)
	}
	if event.AnswerToken == "" {
		t.Fatalf("no answer token: an answer has to arrive on a handle the centre issued, not on a guess")
	}

	if !ledger.Answer(conv, event.AnswerToken, "second") {
		t.Fatalf("the answer was refused by the centre that asked the question")
	}
	select {
	case got := <-asked:
		if got.Refused || got.Value != "second" {
			t.Fatalf("the waiting ask resolved as %+v, want the chosen option", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the answer did not release the waiting ask, so the run stayed paused")
	}
}

// TestAnAnswerAppliesToTheOneQuestionItBelongsTo is rows 2.3 and 2.4: two open questions in one chat,
// and an answer for one leaves the other open rather than answering whichever question the centre felt
// like. A handle nobody issued is refused with no side effect, because inventing an answer is the
// failure this ledger exists to make impossible. A refusal is an answer of its own, not an empty value.
func TestAnAnswerAppliesToTheOneQuestionItBelongsTo(t *testing.T) {
	hub := newRecordingHub()
	ledger := NewDialogLedger(hub)
	conv := contract.ConversationID("chat-1")
	first := make(chan agent.DialogAnswer, 1)
	second := make(chan agent.DialogAnswer, 1)
	go func() {
		first <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-1", Kind: agent.DialogChoice, Prompt: "First?", Options: []string{"a", "b"}})
	}()
	hub.next(t)
	go func() {
		second <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-2", Kind: agent.DialogChoice, Prompt: "Second?", Options: []string{"c", "d"}})
	}()
	event := hub.next(t)
	if event.Text != "Second?" || event.AnswerToken == "" {
		t.Fatalf("the second question was published as %q on token %q", event.Text, event.AnswerToken)
	}

	if ledger.Answer(conv, "no-such-handle", "a") {
		t.Fatalf("an answer for a handle the centre never issued was accepted")
	}
	select {
	case got := <-first:
		t.Fatalf("a handle nobody issued resolved the first question as %+v", got)
	default:
	}

	if !ledger.Answer(conv, event.AnswerToken, "d") {
		t.Fatalf("the answer to the second question was refused")
	}
	select {
	case got := <-second:
		if got.Value != "d" {
			t.Fatalf("the second question resolved as %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the second question stayed open after its own answer arrived")
	}
	select {
	case got := <-first:
		t.Fatalf("the first question was answered by an answer meant for the second: %+v", got)
	default:
	}
}

// TestARefusalContinuesTheAskingSideOwnPath is row 2.4: refusing a question resolves the waiting ask as
// a refusal, and the value that the asking side reads out of a refusal is theirs to define, not a value
// this daemon picks for them.
func TestARefusalContinuesTheAskingSideOwnPath(t *testing.T) {
	hub := newRecordingHub()
	ledger := NewDialogLedger(hub)
	conv := contract.ConversationID("chat-1")
	asked := make(chan agent.DialogAnswer, 1)
	go func() {
		asked <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-1", Kind: agent.DialogChoice, Prompt: "Still?", Options: []string{"a", "b"}})
	}()
	event := hub.next(t)
	if !ledger.Refuse(conv, event.AnswerToken) {
		t.Fatalf("a refusal was not accepted for a question that is open")
	}
	select {
	case got := <-asked:
		if !got.Refused {
			t.Fatalf("a refusal arrived as %+v, want a refusal the asking side can act on", got)
		}
		if got.Value != "" {
			t.Fatalf("a refusal carried the value %q, and choosing what a refusal means belongs to the asking side", got.Value)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the refusal did not release the waiting ask")
	}
	if ledger.Answer(conv, event.AnswerToken, "a") {
		t.Fatalf("a question that was already refused was answered a second time")
	}
}

// TestAQuestionClosesWhenItsConversationEnds is row 2.5: the ledger closes with the conversation, so a
// tap that arrives after the asking side stopped meaning the question answers nothing and changes
// nothing.
func TestAQuestionClosesWhenItsConversationEnds(t *testing.T) {
	hub := newRecordingHub()
	ledger := NewDialogLedger(hub)
	conv := contract.ConversationID("chat-1")
	asked := make(chan agent.DialogAnswer, 1)
	go func() {
		asked <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-1", Kind: agent.DialogChoice, Prompt: "Wait for me?", Options: []string{"a"}})
	}()
	event := hub.next(t)
	ledger.CloseConversation(conv)

	select {
	case got := <-asked:
		if !got.Refused {
			t.Fatalf("a closed question resolved as %+v, want a refusal the asking side can act on", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the question stayed open after the conversation it belongs to was closed")
	}
	if ledger.Answer(conv, event.AnswerToken, "a") {
		t.Fatalf("a tap that arrived after the question closed was accepted as an answer")
	}
}

// TestATappedChoiceResolvesWithTheOptionTheCentreHolds proves the tap path: the value that reaches the
// asking side is the option stored with the question, not a string an interface carried, and a position
// outside the offered list answers nothing.
func TestATappedChoiceResolvesWithTheOptionTheCentreHolds(t *testing.T) {
	hub := newRecordingHub()
	ledger := NewDialogLedger(hub)
	conv := contract.ConversationID("chat-1")
	asked := make(chan agent.DialogAnswer, 1)
	go func() {
		asked <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-1", Kind: agent.DialogChoice, Prompt: "Which one?", Options: []string{"first", "second"}, Recommended: "second"})
	}()
	event := hub.next(t)
	if event.Recommended != "second" {
		t.Fatalf("the suggested choice reached the reader-facing side as %q, so the reader is not shown what was suggested", event.Recommended)
	}

	if ledger.AnswerIndex(conv, event.AnswerToken, 7) {
		t.Fatalf("a position outside the offered list was accepted as an answer")
	}
	if ledger.AnswerIndex(conv, event.AnswerToken, -1) {
		t.Fatalf("a negative position was accepted as an answer")
	}
	if !ledger.AnswerIndex(conv, event.AnswerToken, 1) {
		t.Fatalf("a tap on the second offered option was refused")
	}
	select {
	case got := <-asked:
		if got.Refused || got.Value != "second" {
			t.Fatalf("the tap resolved as %+v, want the option stored with the question", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the tap did not release the waiting ask")
	}
}

// TestTheChatMessageAnswersTheOneOpenTextQuestion covers the rule row 3.3 states: while exactly one text
// question is open, the next message is its answer, and it is answered on the question it belongs to.
// With two text questions open the same message answers nothing - the daemon does not guess which
// question the reader meant, and a guess lands the answer on the wrong run.
func TestTheChatMessageAnswersTheOneOpenTextQuestion(t *testing.T) {
	hub := newRecordingHub()
	ledger := NewDialogLedger(hub)
	conv := contract.ConversationID("chat-1")
	asked := make(chan agent.DialogAnswer, 1)
	go func() {
		asked <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-1", Kind: agent.DialogText, Prompt: "Which name?"})
	}()
	hub.next(t)

	opened, ok := ledger.AnswerSoleTextQuestion(conv, "Lilith")
	if !ok || opened.Prompt != "Which name?" {
		t.Fatalf("the one open text question was not taken: ok=%v opened=%+v", ok, opened)
	}
	select {
	case got := <-asked:
		if got.Refused || got.Value != "Lilith" {
			t.Fatalf("the asking side received %+v, want the words the reader typed", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the waiting ask stayed open after the chat answered it")
	}

	second := make(chan agent.DialogAnswer, 2)
	go func() {
		second <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-2", Kind: agent.DialogText, Prompt: "First?"})
	}()
	go func() {
		second <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-3", Kind: agent.DialogText, Prompt: "Second?"})
	}()
	hub.next(t)
	hub.next(t)
	if _, ok := ledger.AnswerSoleTextQuestion(conv, "guessed"); ok {
		t.Fatalf("a message was guessed onto one of two open questions")
	}
	if got := len(ledger.OpenQuestions(conv)); got != 2 {
		t.Fatalf("%d questions left open after a refused guess, want both still open", got)
	}
}
