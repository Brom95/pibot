package pi

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
)

// captureWriter is the stdin a test attaches: it keeps what the adapter would have handed the agent,
// so an answer is read out of the test rather than inferred from a mock that was never checked.
type captureWriter struct {
	mu    sync.Mutex
	lines []string
}

// The fake centre keeps its own record under a lock too: a release can arrive on the cut's goroutine
// while the test is reading.

func (w *captureWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.lines = append(w.lines, strings.TrimRight(string(p), "\n"))
	return len(p), nil
}

func (w *captureWriter) Close() error { return nil }

func (w *captureWriter) written() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]string{}, w.lines...)
}

// fakeHost records what it was asked and answers what it was told to answer, so a test can say which
// question reached the centre and what the adapter did with the answer it returned.
type fakeHost struct {
	mu       sync.Mutex
	asked    chan agent.Dialog
	declined chan agent.Dialog
	answer   agent.DialogAnswer
	// released records the questions the bridge told the centre to stop asking, in the order it said so.
	released []string
}

func (f *fakeHost) ReleaseDialog(dialogID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.released = append(f.released, dialogID)
}

func (f *fakeHost) Released() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string{}, f.released...)
}

func (f *fakeHost) AskDialog(_ context.Context, d agent.Dialog) agent.DialogAnswer {
	select {
	case f.asked <- d:
	default:
	}
	return f.answer
}

// TestTheAdapterCarriesAQuestionToTheCentre is row 1.1: a line saying the agent wants its reader to
// choose reaches the centre as a question with its identity, prompt, options and recommended choice.
// It fails while the adapter treats that line as just another event nobody acts on.
func TestTheAdapterCarriesAQuestionToTheCentre(t *testing.T) {
	line := `{"type":"extension_ui_request","id":"u-1","method":"select","title":"Which one?","options":["first","second"],"timeout":8000}`
	host := &fakeHost{asked: make(chan agent.Dialog, 4), answer: agent.DialogAnswer{Value: "second"}}
	buf := &captureWriter{}
	c := NewSilentClient()
	c.stdin = buf
	c.SetDialogHost(host)
	c.DeliverLine(line)

	var got agent.Dialog
	select {
	case got = <-host.asked:
	case <-time.After(2 * time.Second):
		t.Fatalf("the question never reached the centre; a dialog the agent asked for was treated as an event nobody acts on")
	}
	if got.ID != "u-1" {
		t.Fatalf("question carries id %q, and an answer has to go back to the question it belongs to", got.ID)
	}
	if got.Kind != agent.DialogChoice {
		t.Fatalf("kind %q, want a choice", got.Kind)
	}
	if got.Prompt != "Which one?" {
		t.Fatalf("prompt %q", got.Prompt)
	}
	if strings.Join(got.Options, ",") != "first,second" {
		t.Fatalf("options %v", got.Options)
	}
	if got.Timeout != 8*time.Second {
		t.Fatalf("timeout %v, want the asking side own 8s read out of the milliseconds it arrives in", got.Timeout)
	}
}

// TestTheAdapterReturnsTheReadersAnswerToTheQuestionItBelongsTo covers rows 1.3 and 1.4: the centre
// answer goes back on the same identity, and a refusal goes back as a refusal rather than as a value.
func TestTheAdapterReturnsTheReadersAnswerToTheQuestionItBelongsTo(t *testing.T) {
	cases := []struct {
		name   string
		answer agent.DialogAnswer
		want   string
	}{
		{name: "an answer", answer: agent.DialogAnswer{Value: "second"}, want: `"cancelled"`},
		{name: "a refusal", answer: agent.DialogAnswer{Refused: true}, want: `"cancelled":true`},
	}
	for _, tc := range cases {
		host := &fakeHost{asked: make(chan agent.Dialog, 4), answer: tc.answer}
		buf := &captureWriter{}
		c := NewSilentClient()
		c.stdin = buf
		c.SetDialogHost(host)
		c.DeliverLine(`{"type":"extension_ui_request","id":"u-1","method":"select","title":"Which one?","options":["first","second"]}`)
		select {
		case <-host.asked:
		case <-time.After(2 * time.Second):
			t.Fatalf("%s: the question never reached the centre", tc.name)
		}
		line := ""
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if got := buf.written(); len(got) > 0 {
				line = got[0]
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		if line == "" {
			t.Fatalf("%s: nothing was written back to the agent", tc.name)
		}
		var check map[string]any
		if err := json.Unmarshal([]byte(line), &check); err != nil {
			t.Fatalf("%s: what was written is not one JSON record: %v", tc.name, err)
		}
		if check["type"] != "extension_ui_response" || check["id"] != "u-1" {
			t.Fatalf("%s: the answer is not tied to the question it answers: %s", tc.name, line)
		}
		if tc.name == "an answer" && check["value"] != "second" {
			t.Fatalf("%s: the chosen option did not reach the agent: %s", tc.name, line)
		}
		if tc.name == "an answer" && check["cancelled"] != nil {
			t.Fatalf("%s: an answer must not look like a refusal: %s", tc.name, line)
		}
		if tc.name == "a refusal" && check["cancelled"] != true {
			t.Fatalf("%s: a refusal has to reach the agent as a refusal, not as an empty value: %s", tc.name, line)
		}
	}
}

// TestAnEditorRequestArrivesAsAQuestionTheReaderAnswersWithText: the asking side waits for a piece of
// text it will then work on, so the question belongs in front of the reader like any other text question,
// and the answer goes back as the value the asking side reads.
func TestAnEditorRequestArrivesAsAQuestionTheReaderAnswersWithText(t *testing.T) {
	host := &fakeHost{asked: make(chan agent.Dialog, 4), declined: make(chan agent.Dialog, 4),
		answer: agent.DialogAnswer{Value: "typed text"}}
	buf := &captureWriter{}
	c := NewSilentClient()
	c.stdin = buf
	c.SetDialogHost(host)
	c.DeliverLine(`{"type":"extension_ui_request","id":"ed-1","method":"editor","title":"Draft the reply","prefill":"start from this"}`)

	var got agent.Dialog
	select {
	case got = <-host.asked:
	case <-time.After(2 * time.Second):
		t.Fatalf("the editor request never reached the centre as a question the reader can answer")
	}
	if got.Kind != agent.DialogText || got.Prompt != "Draft the reply" {
		t.Fatalf("the editor request arrived as %+v, want a text question carrying the asking side title", got)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && len(buf.written()) == 0 {
		time.Sleep(20 * time.Millisecond)
	}
	written := buf.written()
	if len(written) != 1 || !strings.Contains(written[0], `"value":"typed text"`) || !strings.Contains(written[0], `"id":"ed-1"`) {
		t.Fatalf("the answer did not travel back as the value the asking side reads: %v", written)
	}
}

// DeclineUnsupported records a dialog the transport cannot carry, so a test can see whether the centre
// was told at all instead of assuming it was.
func (f *fakeHost) DeclineUnsupported(_ context.Context, d agent.Dialog) {
	select {
	case f.declined <- d:
	default:
	}
}

// TestADialogThisTransportCannotCarryIsNamedAndNeverAnswered is row 3.4: a dialog the asking side wants
// answered in its own interface is named to the centre and never answered here. Sending an answer for it
// would be inventing what the reader chose; keeping quiet would leave a chat staring at a run that never
// continues, with no word about why.
func TestADialogThisTransportCannotCarryIsNamedAndNeverAnswered(t *testing.T) {
	host := &fakeHost{asked: make(chan agent.Dialog, 4), declined: make(chan agent.Dialog, 4)}
	buf := &captureWriter{}
	c := NewSilentClient()
	c.stdin = buf
	c.SetDialogHost(host)
	c.DeliverLine(`{"type":"extension_ui_request","id":"e-1","method":"secretPanel","title":"pick a panel"}`)

	select {
	case got := <-host.declined:
		if got.ID != "e-1" {
			t.Fatalf("the centre was told about %q instead of the dialog it has to name", got.ID)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("a dialog nobody can answer from the chat was treated as a record nobody has to explain")
	}
	select {
	case asked := <-host.asked:
		t.Fatalf("a dialog this transport cannot carry was put to the centre as answerable: %+v", asked)
	default:
	}
	time.Sleep(200 * time.Millisecond)
	got := buf.written()
	if len(got) != 1 {
		t.Fatalf("the daemon wrote %v for a dialog it cannot carry, want one refusal and nothing else", got)
	}
	if !strings.Contains(got[0], `"cancelled":true`) || strings.Contains(got[0], `"value"`) {
		t.Fatalf("the daemon answered a dialog it cannot carry instead of refusing it: %v", got)
	}
}

// TestAFireAndForgetRecordIsNotTreatedAsAQuestion: a record that asks for no answer is neither put to the
// reader as a question nor named as unanswerable - a notice about nothing would teach the reader to
// distrust every notice.
func TestAFireAndForgetRecordIsNotTreatedAsAQuestion(t *testing.T) {
	host := &fakeHost{asked: make(chan agent.Dialog, 4), declined: make(chan agent.Dialog, 4)}
	buf := &captureWriter{}
	c := NewSilentClient()
	c.stdin = buf
	c.SetDialogHost(host)
	for _, method := range []string{"notify", "setStatus", "setWidget", "setTitle", "set_editor_text"} {
		c.DeliverLine(`{"type":"extension_ui_request","id":"n-1","method":"` + method + `","text":"shown","title":"shown"}`)
	}
	time.Sleep(200 * time.Millisecond)
	select {
	case asked := <-host.asked:
		t.Fatalf("a record that asks for no answer was put to the centre as a question: %+v", asked)
	default:
	}
	select {
	case d := <-host.declined:
		t.Fatalf("a record that asks for no answer was named as unanswerable: %+v", d)
	default:
	}
	if got := buf.written(); len(got) != 0 {
		t.Fatalf("the daemon wrote to the agent for a record that asked for nothing: %v", got)
	}
}

// TestAReleasedDialogStopsBeingAskedInTheCentre is the other half of row 2.7: the bridge is the one that
// releases a question its run no longer means - a run the reader stopped, a dialog this transport cannot
// carry - and the centre has to hear it in the same breath. Measured 2026-11-14, where only the asking
// side was released: the reader went on being asked, and his next message answered the dead question.
func TestAReleasedDialogStopsBeingAskedInTheCentre(t *testing.T) {
	host := &fakeHost{
		asked:  make(chan agent.Dialog, 4),
		answer: agent.DialogAnswer{Refused: true, Reason: "released"},
	}
	buf := &captureWriter{}
	c := NewSilentClient()
	c.stdin = buf
	c.SetDialogHost(host)
	c.DeliverLine(`{"type":"extension_ui_request","id":"u-9","method":"select","title":"Go on?","options":["yes","stop"]}`)

	select {
	case <-host.asked:
	case <-time.After(2 * time.Second):
		t.Fatalf("the question never reached the centre, so there is nothing here for a release to travel to")
	}

	c.cancelDialog("u-9")

	if got := host.Released(); len(got) != 1 || got[0] != "u-9" {
		t.Fatalf("the centre was told to stop asking %v; a release that stops at the bridge leaves the controls "+
			"live and the reader asked by a run that has moved on", got)
	}
}
