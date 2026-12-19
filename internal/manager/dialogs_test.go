package manager

import (
	"context"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"testing"
	"time"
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
func (h *recordingHub) FillLevel() int                     { return 0 }

// FlushDone returns a channel that is already closed: this double records publications on a
// channel and has no drain to wait for, so there is never a pending delivery to wait on.
func (h *recordingHub) FlushDone(ch chan contract.Event) <-chan struct{} {
	c := make(chan struct{})
	close(c)
	return c
}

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
	firstEvent := hub.next(t)
	go func() {
		second <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-2", Kind: agent.DialogChoice, Prompt: "Second?", Options: []string{"c", "d"}})
	}()
	// A chat is shown one question at a time: the centre holds the second question, it is not put in front
	// of the reader while the first one is still open.
	select {
	case late := <-hub.events:
		t.Fatalf("the second question was shown while the first one was still open: %q", late.Text)
	default:
	}
	if !ledger.Answer(conv, firstEvent.AnswerToken, "a") {
		t.Fatalf("the answer to the question the chat was shown was refused")
	}
	select {
	case got := <-first:
		if got.Value != "a" {
			t.Fatalf("the first question resolved as %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the first question stayed open after its own answer arrived")
	}
	event := hub.next(t)
	if event.Text != "Second?" || event.AnswerToken == "" {
		t.Fatalf("the question that took its turn in front of the chat arrived as %q on token %q", event.Text, event.AnswerToken)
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

	opened, ok := ledger.AnswerSoleQuestion(conv, "Lilith")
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
	showing := hub.next(t)
	if showing.Text != "First?" {
		t.Fatalf("the question the chat was shown in its own turn arrived as %q", showing.Text)
	}
	go func() {
		second <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-3", Kind: agent.DialogText, Prompt: "Second?"})
	}()
	waitOpenCount(t, ledger, conv, 2)
	select {
	case late := <-hub.events:
		t.Fatalf("the second question was shown while the first one was still open: %q", late.Text)
	default:
	}
	if got := ledger.OpenCount(conv); got != 2 {
		t.Fatalf("%d questions held open, want both held while only one is shown", got)
	}
	taken, ok := ledger.AnswerSoleQuestion(conv, "the words the reader typed")
	if !ok || taken.Prompt != "First?" {
		t.Fatalf("the typed message was not taken for the question the chat was shown: ok=%v taken=%+v", ok, taken)
	}
	late := hub.next(t)
	if late.Text != "Second?" {
		t.Fatalf("the question that took its turn in front of the chat arrived as %q", late.Text)
	}
	if _, ok := ledger.AnswerSoleQuestion(conv, "the words meant for the second"); !ok {
		t.Fatalf("the question shown in its own turn could not take the words written for it")
	}
	for i := 0; i < 2; i++ {
		select {
		case got := <-second:
			if got.Value == "" {
				t.Fatalf("a question resolved without the words written for it: %+v", got)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("a question was left waiting past the words written for it")
		}
	}
}

// TestAChatWithTwoOpenQuestionsKeepsTheOtherAnswerableAfterOneIsAnswered is row 2.1: the centre holds
// more than one question for one chat at a time, an answer belongs to one of them, and the questions that
// were not answered stay open and answerable. The test also closes the loop on a question that is no
// longer open: an answer for it is refused rather than applied to whatever the next question happens to
// be.
func TestAChatWithTwoOpenQuestionsKeepsTheOtherAnswerableAfterOneIsAnswered(t *testing.T) {
	hub := newRecordingHub()
	ledger := NewDialogLedger(hub)
	conv := contract.ConversationID("chat-9")
	first := make(chan agent.DialogAnswer, 1)
	second := make(chan agent.DialogAnswer, 1)
	go func() {
		first <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-9a", Kind: agent.DialogChoice, Prompt: "First?", Options: []string{"a", "b"}})
	}()
	firstEvent := hub.next(t)
	go func() {
		second <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "u-9b", Kind: agent.DialogText, Prompt: "Second?"})
	}()
	waitOpenCount(t, ledger, conv, 2)
	select {
	case late := <-hub.events:
		t.Fatalf("the second question was shown while the first one was still open: %q", late.Text)
	default:
	}
	if got := ledger.OpenCount(conv); got != 2 {
		t.Fatalf("%d questions held open for one chat, want both held while only one is shown: %q then the question waiting its turn", got, firstEvent.Text)
	}

	if !ledger.AnswerIndex(conv, firstEvent.AnswerToken, 1) {
		t.Fatalf("the centre refused its own handle for the first question")
	}
	select {
	case got := <-first:
		if got.Value != "b" || got.Refused {
			t.Fatalf("the first question resolved as %+v, want the option the position stood for", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the first question stayed open after its own answer arrived")
	}
	secondEvent := hub.next(t)
	if secondEvent.Text != "Second?" {
		t.Fatalf("the question that took the place of the answered one arrived as %q", secondEvent.Text)
	}
	if got := ledger.OpenCount(conv); got != 1 {
		t.Fatalf("%d questions left open, want the second one still open and answerable", got)
	}
	if !ledger.Answer(conv, secondEvent.AnswerToken, "the words the reader typed") {
		t.Fatalf("the second question was not answerable after an unrelated question was answered")
	}
	select {
	case got := <-second:
		if got.Value != "the words the reader typed" {
			t.Fatalf("the second question resolved as %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the second question never took the answer written for it")
	}

	if ledger.Answer(conv, firstEvent.AnswerToken, "a second answer") {
		t.Fatalf("an answer for a question that is no longer open was accepted")
	}
	if ledger.AnswerIndex(conv, firstEvent.AnswerToken, 0) {
		t.Fatalf("a position on a question that is no longer open was accepted")
	}
	if ledger.OpenCount(conv) != 0 {
		t.Fatalf("answering a closed question disturbed what the centre holds open: %d open", ledger.OpenCount(conv))
	}
}

// TestAClosedQuestionRefusesWithAReasonNamingWhatClosedIt is the other half of row 2.1: a refusal has to
// say which of the several different things that end a question without an answer actually happened - the
// reader refused, the conversation ended, or the wait on the reader ended - because the asking side reads
// one shape of refusal either way and has no way to tell them apart on its own.
func TestAClosedQuestionRefusesWithAReasonNamingWhatClosedIt(t *testing.T) {
	hub := newRecordingHub()
	ledger := NewDialogLedger(hub)
	conv := contract.ConversationID("chat-7")
	reader := make(chan agent.DialogAnswer, 1)
	closed := make(chan agent.DialogAnswer, 1)
	ended := make(chan agent.DialogAnswer, 1)
	go func() {
		reader <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "r-1", Kind: agent.DialogYesNo, Prompt: "Refuse me?"})
	}()
	refusalEvent := hub.next(t)
	go func() {
		closed <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "c-1", Kind: agent.DialogText, Prompt: "Close me?"})
	}()
	waitOpenCount(t, ledger, conv, 2)
	// Held rather than shown: this chat already holds a question in front of the reader, so the new one
	// waits its turn and is closed by the end of the conversation without ever reaching the chat.
	select {
	case late := <-hub.events:
		t.Fatalf("a second question was shown while the first one was still open: %q", late.Text)
	default:
	}
	endedConv := contract.ConversationID("chat-7-wait")
	endedCtx, cancelEnded := context.WithCancel(context.Background())
	go func() {
		ended <- ledger.Ask(endedCtx, endedConv, agent.Dialog{ID: "w-1", Kind: agent.DialogText, Prompt: "End my wait?"})
	}()
	hub.next(t)

	if !ledger.Refuse(conv, refusalEvent.AnswerToken) {
		t.Fatalf("the centre refused its own handle for a reader refusal")
	}
	ledger.CloseConversation(conv)
	cancelEnded()

	want := map[string]string{"reader": RefusalReaderRefused, "closed": RefusalConversationClosed, "ended": RefusalWaitEnded}
	for name, ch := range map[string]chan agent.DialogAnswer{"reader": reader, "closed": closed, "ended": ended} {
		var answer agent.DialogAnswer
		select {
		case answer = <-ch:
		case <-time.After(2 * time.Second):
			t.Fatalf("%q was left waiting past the end of its own question", name)
		}
		if !answer.Refused {
			t.Fatalf("%q resolved as %+v, want a refusal", name, answer)
		}
		if answer.Reason != want[name] {
			t.Fatalf("%q was refused with reason %q instead of %q", name, answer.Reason, want[name])
		}
		if answer.Value != "" {
			t.Fatalf("%q carried a value out of a refusal: %q", name, answer.Value)
		}
	}
	if got := ledger.OpenCount(conv); got != 0 {
		t.Fatalf("%d questions still open after every one of them was refused, want none", got)
	}
	if got := ledger.OpenCount(endedConv); got != 0 {
		t.Fatalf("%d questions still open in the conversation whose wait ended, want none", got)
	}
}

// TestAChatIsShownOneQuestionAtATime is the rule the Master gave on 2026-11-02: the reader is shown a
// single question at a time. The centre still holds every question the asking side asked - row 2.1 keeps
// that - but a second question is not put in front of the chat until the first one is answered, refused
// or closed. A chat holding two questions at once is a chat that has to work out which one its own next
// message will answer.
func TestAChatIsShownOneQuestionAtATime(t *testing.T) {
	hub := newRecordingHub()
	ledger := NewDialogLedger(hub)
	conv := contract.ConversationID("chat-queue")
	first := make(chan agent.DialogAnswer, 1)
	second := make(chan agent.DialogAnswer, 1)
	go func() {
		first <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "q-1", Kind: agent.DialogText, Prompt: "First question"})
	}()
	e1 := hub.next(t)
	go func() {
		second <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "q-2", Kind: agent.DialogText, Prompt: "Second question"})
	}()
	time.Sleep(300 * time.Millisecond)
	select {
	case late := <-hub.events:
		t.Fatalf("the second question was shown while the first one was still open: %q", late.Text)
	default:
	}
	if got := ledger.OpenCount(conv); got != 2 {
		t.Fatalf("%d questions held open, want both held while only one is shown", got)
	}

	if !ledger.Answer(conv, e1.AnswerToken, "the first answer") {
		t.Fatalf("the answer to the shown question was refused")
	}
	select {
	case got := <-first:
		if got.Value != "the first answer" {
			t.Fatalf("the first question resolved as %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the first question stayed open after its own answer")
	}
	e2 := hub.next(t)
	if e2.Text != "Second question" || e2.AnswerToken == "" {
		t.Fatalf("the question that took the place of the answered one arrived as %q on token %q", e2.Text, e2.AnswerToken)
	}
	if !ledger.Answer(conv, e2.AnswerToken, "the second answer") {
		t.Fatalf("the question that was shown second was not answerable")
	}
	select {
	case got := <-second:
		if got.Value != "the second answer" {
			t.Fatalf("the second question resolved as %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the second question never took the answer written for it")
	}
}

// TestATypedMessageAnswersTheQuestionTheChatWasShown: the words a chat typed belong to the question that
// chat was actually shown, not to whichever text question the centre happens to hold open.
func TestATypedMessageAnswersTheQuestionTheChatWasShown(t *testing.T) {
	hub := newRecordingHub()
	ledger := NewDialogLedger(hub)
	conv := contract.ConversationID("chat-typed")
	shown := make(chan agent.DialogAnswer, 1)
	hidden := make(chan agent.DialogAnswer, 1)
	go func() {
		shown <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "t-1", Kind: agent.DialogText, Prompt: "Shown question"})
	}()
	hub.next(t)
	go func() {
		hidden <- ledger.Ask(context.Background(), conv, agent.Dialog{ID: "t-2", Kind: agent.DialogText, Prompt: "Hidden question"})
	}()
	time.Sleep(300 * time.Millisecond)

	open, ok := ledger.AnswerSoleQuestion(conv, "the words the reader typed")
	if !ok {
		t.Fatalf("the centre refused to take the typed message for the one question the chat was shown")
	}
	if open.Prompt != "Shown question" {
		t.Fatalf("the typed message was taken for %q instead of the question the chat was shown", open.Prompt)
	}
	select {
	case got := <-shown:
		if got.Value != "the words the reader typed" {
			t.Fatalf("the shown question resolved as %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the shown question never took the typed answer")
	}
	select {
	case got := <-hidden:
		t.Fatalf("a question the chat was never shown was answered by a message meant for another: %+v", got)
	default:
	}
	if got := ledger.OpenCount(conv); got != 1 {
		t.Fatalf("%d questions still open, want the hidden one held for its own turn in front of the chat", got)
	}
}

// waitOpenCount waits until the centre holds the wanted number of questions for one chat: a test that asks
// a question in its own goroutine must not read the book before the question was written into it.
func waitOpenCount(t *testing.T, l *DialogLedger, conv contract.ConversationID, want int) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if l.OpenCount(conv) == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("the centre holds %d questions for %q, want %d", l.OpenCount(conv), conv, want)
}

// TestABridgeReleaseClosesTheQuestionItReleased is row 2.7 of one-question-several-answers, and the row
// is written from a fact measured on 2026-11-14 rather than imagined: a run the reader stopped kept its
// question open in the centre, and the next thing he typed - "please, write it into the rules" - was taken
// as an answer to a question no run was waiting behind. Releasing the asking side has to close the
// question too, on the identity the question arrived on, and a tap arriving later must answer nothing.
func TestABridgeReleaseClosesTheQuestionItReleased(t *testing.T) {
	hub := newRecordingHub()
	ledger := NewDialogLedger(hub)
	conv := contract.ConversationID("chat-release")
	asked := make(chan agent.DialogAnswer, 1)
	go func() {
		asked <- ledger.Ask(context.Background(), conv, agent.Dialog{
			ID: "u-cut", Kind: agent.DialogChoice, Prompt: "Go on?", Options: []string{"yes", "stop"},
		})
	}()

	if event := hub.next(t); event.Kind != contract.QuestionAsked {
		t.Fatalf("the chat was sent a %q instead of the question it was asked", event.Kind)
	}

	if !ledger.ReleaseByID(conv, "u-cut", RefusalReleasedByBridge) {
		t.Fatalf("ReleaseByID turned away the question this chat holds under id \"u-cut\"; a release that " +
			"does not find the question it names leaves the reader asked by a run that has moved on")
	}

	select {
	case answer := <-asked:
		if !answer.Refused {
			t.Fatalf("the asking side was released with the value %q, and a released question has no value to invent", answer.Value)
		}
		if answer.Reason != RefusalReleasedByBridge {
			t.Fatalf("released with reason %q, want the reason that names a question the bridge let go of", answer.Reason)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the asking side is still parked after its release; the release reached pi and stopped at the bridge")
	}

	if got := ledger.OpenCount(conv); got != 0 {
		t.Fatalf("%d question still open after the release; a question left open here is a control left live, and "+
			"his next message becomes its answer", got)
	}
	if ledger.ReleaseByID(conv, "u-never-asked", RefusalReleasedByBridge) {
		t.Fatalf("a release for a question nobody holds claimed to close one")
	}
}
