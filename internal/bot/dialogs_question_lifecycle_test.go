package bot

import (
	"context"
	"reflect"
	"sync"
	"testing"

	tui "github.com/brom/pibot/internal/ui/telegram"
)

import "github.com/brom/pibot/internal/manager"

// The live multiSelect of 2026-11-14 05:56-05:59 laid nine questions in front of the reader for one
// question he was toggling, although rows 3.1-3.3 were green in the tests. The journal says why: the
// bridge hands the answer to the asking side first and takes its own record of the closed question down
// afterwards, and the asking side asks the next step of the same question the moment it is released. That
// next question found the shape it wanted still claimed by the question just closed, was refused its
// redraw, and went to a message of its own. A typed answer was worse: nothing took its record down at all,
// and its controls stayed live on a message no run waits behind.
//
// These tests stand on a centre that behaves like the real ledger: answering a question releases the
// asking side, and the asking side's next question is drawn from inside that release. Re-entrant rather
// than concurrent, which is the whole point - the ordering inside the bridge is what breaks, and a goroutine
// would make the failure a coin toss instead of a fact the next run can re-measure.

// lifecycleHarness is the centre of these tests: it holds the questions a chat can answer, drops them as the
// reader answers them, and lets the released asking side ask its next question the way it really does - on
// the run's own goroutine, while this bridge is still working the answer it was just given.
type lifecycleHarness struct {
	allPorts
	held     []manager.OpenDialog
	onAnswer func() // the asking side, released, asking its next question right now
	wg       sync.WaitGroup
}

func (h *lifecycleHarness) releaseAskingSide() {
	if h.onAnswer == nil {
		return
	}
	h.wg.Add(1)
	go func() {
		defer h.wg.Done()
		h.onAnswer()
	}()
}

func (h *lifecycleHarness) OpenAnswerableQuestions(int64) []manager.OpenDialog { return h.held }
func (h *lifecycleHarness) OpenAnswerableQuestionCount(int64) int              { return len(h.held) }

func (h *lifecycleHarness) drop(token string) {
	kept := h.held[:0]
	for _, one := range h.held {
		if one.Token != token {
			kept = append(kept, one)
		}
	}
	h.held = kept
}

func (h *lifecycleHarness) AnswerDialogIndex(_ int64, token string, _ int) bool {
	h.drop(token)
	h.releaseAskingSide()
	return true
}

func (h *lifecycleHarness) RefuseDialog(_ int64, token string) bool {
	h.drop(token)
	return true
}

// AnswerSoleQuestion closes the one question the chat holds, and the asking side asks again from inside the
// answer, exactly as it does over a pipe.
func (h *lifecycleHarness) AnswerSoleQuestion(_ int64, _ string) (manager.OpenDialog, bool) {
	if len(h.held) != 1 {
		return manager.OpenDialog{}, false
	}
	sole := h.held[0]
	h.held = h.held[1:]
	h.releaseAskingSide()
	return sole, true
}

func lifecycleBot(t *testing.T) (*Bot, *redrawTransport, *lifecycleHarness) {
	t.Helper()
	h := &lifecycleHarness{}
	ft := &redrawTransport{fakeTransport: &fakeTransport{}, failEdit: map[int64]error{}}
	b := &Bot{tg: ft}
	wireAllPorts(b, h)
	return b, ft, h
}

// keyboardIsOff says whether a delivery carries no control at all: the words of a question may stay on its
// message, but a question nobody waits behind must not go on offering buttons.
func keyboardIsOff(markup map[string]any) bool {
	if markup == nil {
		return true
	}
	return reflect.DeepEqual(markup, tui.ClearInlineKeyboard())
}

// Row 4.1, the shape the live run broke: a tap closes one step and the next step of the same question is
// asked from inside that answer. The whole exchange stays on one message.
func TestTheNextStepOfAToggledQuestionIsDrawnOnItsMessageAlthoughTheAskingSideAsksAtOnce(t *testing.T) {
	b, ft, h := lifecycleBot(t)
	ctx := context.Background()
	first := []string{"\u2610 in the change", "\u2610 in the rules", "\u2713 Done - send these"}
	second := []string{"\u2611 in the change", "\u2610 in the rules", "\u2713 Done - send these"}
	h.held = []manager.OpenDialog{{Token: "186", Prompt: "Where should this live?"}}

	b.renderQuestion(ctx, 42, "186", "Where should this live?", first, "")
	if len(ft.sent) != 1 {
		t.Fatalf("the first step did not reach the chat as a message of its own: %v", ft.ids())
	}
	id, text := ft.sent[0].id, ft.sent[0].text

	// The asking side is released by the answer and asks the next step right there, before this bridge has
	// had a turn to tidy its own memory.
	h.onAnswer = func() {
		b.renderQuestion(ctx, 42, "187", "Where should this live?", second, "")
	}
	if err := b.HandleDialogCallback(ctx, redrawTap("186", 0, id, text)); err != nil {
		t.Fatalf("the tap failed: %v", err)
	}
	h.wg.Wait()

	if got := ft.ids(); len(got) != 1 {
		t.Fatalf("one toggled question put %d messages in the chat (%v), want one: the asking side asked its next step from inside the answer", len(got), got)
	}
	if len(ft.edited) < 2 {
		t.Fatalf("the exchange wrote %d edits, want the mark of the tap and then the redraw of the next step: %v", len(ft.edited), ft.edited)
	}
	if !keyboardIsOff(ft.edited[0].markup) {
		t.Fatalf("the word of the tap did not come first on the question message: %v", ft.edited[0].markup)
	}
	last := ft.edited[len(ft.edited)-1]
	if last.id != id {
		t.Fatalf("the next step rewrote message %d, want the message the question is already on (%d)", last.id, id)
	}
	if last.markup == nil || last.markup["inline_keyboard"] == nil {
		t.Fatalf("the redraw left the reader a question with no controls: %v", last.markup)
	}
}

// Row 4.2 at the unit level: a typed answer ends the question it answers, so the same wording coming back
// from another run is a different question - it gets its own message, and the message of the question he
// answered keeps its words and loses its controls. What may not happen is the answered message being
// rewritten again, or the closed question going on claiming its shape in the bridge's memory.
func TestAQuestionAnsweredByTypedWordsEndsOnItsMessageAndLeavesTheNextRunItsOwn(t *testing.T) {
	b, ft, h := lifecycleBot(t)
	ctx := context.Background()
	shape := []string{"\u2610 in the change", "\u2610 in the rules", "\u2713 Done - send these"}
	h.held = []manager.OpenDialog{{Token: "188", Prompt: "Where should this live?"}}

	b.renderQuestion(ctx, 42, "188", "Where should this live?", shape, "")
	id := ft.sent[0].id

	if !b.takeTextQuestionAnswer(ctx, 42, "in the change", false) {
		t.Fatalf("the typed words were not taken as the answer to the open question")
	}
	h.wg.Wait()
	stripped := false
	for _, e := range ft.edited {
		if e.id == id && keyboardIsOff(e.markup) {
			stripped = true
		}
	}
	if !stripped {
		t.Fatalf("the question he answered by typed words kept its controls on message %d: %v", id, ft.edited)
	}

	// The same wording, from another run. It is a different question and stands on a message of its own.
	h.held = []manager.OpenDialog{{Token: "189", Prompt: "Where should this live?"}}
	b.renderQuestion(ctx, 42, "189", "Where should this live?", shape, "")
	if len(ft.edited) != 1 {
		t.Fatalf("the answered message was rewritten %d times after his typed answer, want the controls taken off once: %v", len(ft.edited), ft.edited)
	}
	var asked []redrawShot
	for _, s := range ft.sent {
		if s.markup != nil && s.markup["inline_keyboard"] != nil {
			asked = append(asked, s)
		}
	}
	if len(asked) != 2 {
		t.Fatalf("%d messages carry the controls of this question (%v), want the one he answered and the one now open",
			len(asked), ft.ids())
	}
	if asked[1].id == id {
		t.Fatalf("the second run's question was drawn on the message the first one ended on: %d", id)
	}
}

// The requirement "controls of a question that can no longer be answered are taken away" says the controls
// come off when the dialog behind them closes. A typed answer closes it, so the controls come off then -
// the live run of 2026-11-14 left them standing and the reader tapped a question that was already answered.
func TestAQuestionAnsweredByTypedWordsLosesItsControls(t *testing.T) {
	b, ft, h := lifecycleBot(t)
	ctx := context.Background()
	options := []string{"\u2610 in the change", "\u2610 in the rules", "\u2713 Done - send these"}
	h.held = []manager.OpenDialog{{Token: "190", Prompt: "Where should this live?"}}

	b.renderQuestion(ctx, 42, "190", "Where should this live?", options, "")
	id := ft.sent[0].id
	if !b.takeTextQuestionAnswer(ctx, 42, "in the change", false) {
		t.Fatalf("the typed words were not taken as the answer to the open question")
	}

	stripped := false
	for _, e := range ft.edited {
		if e.id == id && keyboardIsOff(e.markup) {
			stripped = true
		}
	}
	if !stripped {
		t.Fatalf("a question answered by typed words kept its controls: message %d was edited %v", id, ft.edited)
	}
	if len(ft.edited) != 1 {
		t.Fatalf("the message of the answered question was rewritten %d times, want once: %v", len(ft.edited), ft.edited)
	}
	if ft.edited[0].text != ft.sent[0].text {
		t.Fatalf("the words of the answered question did not stay readable on its message: %q", ft.edited[0].text)
	}
}

// Row 2.7: the wait that ran out. The centre closed the question when the bound expired; the bridge learns
// that the next time it draws a question in that chat, and by then the dead question's controls must come
// off - otherwise they go on inviting taps, and the message they ride on goes on swallowing his words.
func TestAQuestionTheCentreNoLongerHoldsLosesItsControlsWhenTheNextQuestionIsDrawn(t *testing.T) {
	b, ft, h := lifecycleBot(t)
	ctx := context.Background()
	dead := []string{"\u2610 keep it open", "\u2610 answer now"}
	h.held = []manager.OpenDialog{{Token: "185", Prompt: "How long should the question stay open?"}}
	b.renderQuestion(ctx, 42, "185", "How long should the question stay open?", dead, "")
	deadID := ft.sent[0].id

	// The ask tool gave up: the wait ended, the ledger closed the question, and no answer ever came.
	h.held = nil

	b.renderQuestion(ctx, 42, "191", "What now?", []string{"\u2610 fix it now", "\u2610 leave it"}, "")
	if len(ft.sent) != 2 {
		t.Fatalf("the new question did not reach the chat as a message of its own: %v", ft.ids())
	}
	stripped := false
	for _, e := range ft.edited {
		if e.id == deadID && keyboardIsOff(e.markup) {
			stripped = true
		}
	}
	if !stripped {
		t.Fatalf("the controls of question 185, which the centre closed when its wait ran out, are still on message %d: %v", deadID, ft.edited)
	}
	if h.OpenAnswerableQuestionCount(42) != 0 {
		t.Fatalf("a question the bridge stripped is still answerable in the centre's account")
	}
}
