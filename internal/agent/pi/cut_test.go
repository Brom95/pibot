package pi

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
)

// parkedHost is the centre that asks and does not answer: the reader has not tapped yet, and the
// question stays open. That is the state the run parks in — `ask-the-master` is the commonest way
// this bridge reaches it — and it is the state pi's `abort` cannot interrupt (research.md of
// emergency-stop-for-runs, case E: 93 s of silence after the cut frame, `isStreaming: true`).
type parkedHost struct {
	mu       sync.Mutex
	asked    chan agent.Dialog
	hold     chan struct{}
	released []string
}

func (h *parkedHost) AskDialog(_ context.Context, d agent.Dialog) agent.DialogAnswer {
	select {
	case h.asked <- d:
	default:
	}
	<-h.hold // the reader never taps
	return agent.DialogAnswer{Refused: true, Reason: "the test releases the question"}
}

func (h *parkedHost) DeclineUnsupported(_ context.Context, _ agent.Dialog) {}

// ReleaseDialog is recorded rather than ignored: a parked question the cut releases is the exact case
// the reader hit on 2026-11-14, and the test wants to see whether the centre was told at all.
func (h *parkedHost) ReleaseDialog(dialogID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.released = append(h.released, dialogID)
}

// framesOf reads every record the adapter handed the agent, oldest first, decoding each one.
func framesOf(t *testing.T, buf *captureWriter) []map[string]any {
	t.Helper()
	raw := buf.written()
	frames := make([]map[string]any, 0, len(raw))
	for _, line := range raw {
		var frame map[string]any
		if err := json.Unmarshal([]byte(line), &frame); err != nil {
			t.Fatalf("the adapter wrote something that is not one JSON record: %q: %v", line, err)
		}
		frames = append(frames, frame)
	}
	return frames
}

// waitForFrames waits until the adapter has handed the agent at least n records. A test that
// counts frames cannot race the goroutine that writes them, so it asks for the count rather than
// sleeping.
func waitForFrames(t *testing.T, buf *captureWriter, n int) []map[string]any {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if len(buf.written()) >= n {
			return framesOf(t, buf)
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("the adapter wrote %d record(s) in 2s, want at least %d", len(buf.written()), n)
	return nil
}

// parkedClient is a client whose agent is parked in a question the reader has not answered: the
// question reached the centre, and nothing has been written back to the agent yet.
func parkedClient(t *testing.T) (*Client, *captureWriter, *parkedHost) {
	t.Helper()
	buf := &captureWriter{}
	host := &parkedHost{asked: make(chan agent.Dialog, 4), hold: make(chan struct{})}
	c := NewSilentClient()
	c.stdin = buf
	c.SetDialogHost(host)
	c.DeliverLine(`{"type":"extension_ui_request","id":"q-1","method":"select","title":"Which one?","options":["a","b"]}`)
	select {
	case <-host.asked:
	case <-time.After(2 * time.Second):
		t.Fatalf("the question never reached the centre")
	}
	if got := buf.written(); len(got) != 0 {
		t.Fatalf("a parked question was answered before anyone cut it: %v", got)
	}
	return c, buf, host
}

// The order the cut writes its frames in is not decoration: measured on pi 1.5.0 (research.md,
// case F), a cancellation written while the `abort` is already outstanding settles the run in
// 6 ms; written on its own (case G) it is not a cut at all — the model reads it as the reader
// having answered, writes a turn with no text, and settles `aborted: false`, which is an ending
// that owes the reader a report. These tests hold that order.

// TestACutAnswersTheQuestionTheRunIsParkedIn is row 12.10's mechanism: the cut carries the id of
// the request the run waits on, `abort` first and the cancellation right after it.
func TestACutAnswersTheQuestionTheRunIsParkedIn(t *testing.T) {
	c, buf, host := parkedClient(t)
	defer close(host.hold)

	done := make(chan error, 1)
	go func() { done <- c.Cut(context.Background(), "the reader stopped the run", Milliseconds(2000), false) }()

	frames := waitForFrames(t, buf, 2)
	if frames[0]["type"] != "abort" {
		t.Fatalf("the cut did not start with the abort frame the agent has to be sitting under: %v", frames[0])
	}
	abortID, _ := frames[0]["id"].(string)
	if abortID == "" {
		t.Fatalf("the abort frame carries no id to answer it with: %v", frames[0])
	}
	if frames[1]["type"] != "extension_ui_response" || frames[1]["id"] != "q-1" || frames[1]["cancelled"] != true {
		t.Fatalf("the cut did not answer the dialog the run is parked on: %v", frames[1])
	}
	// pi answers `abort` only once the session is idle (docs/rpc-commands.md:94-105), so the cut
	// that lands is acknowledged by that response.
	c.DeliverLine(`{"id":"` + abortID + `","type":"response","command":"abort","success":true}`)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Cut on a parked question: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("the cut never came back after the agent acknowledged it")
	}
}

// TestAnUnacknowledgedCutIsAFactWithinItsOwnBound is row 12.2: a cut the agent never answers
// comes back as the named fact, inside the bound the sender stated and not inside the RPC ceiling.
func TestAnUnacknowledgedCutIsAFactWithinItsOwnBound(t *testing.T) {
	c, buf, host := parkedClient(t)
	defer close(host.hold)

	start := time.Now()
	err := c.Cut(context.Background(), "the reader stopped the run", Milliseconds(30), false)
	elapsed := time.Since(start)
	if !errors.Is(err, ErrCutUnacknowledged) {
		t.Fatalf("Cut against a silent agent = %v, want ErrCutUnacknowledged", err)
	}
	if !strings.Contains(err.Error(), "the reader stopped the run") {
		t.Fatalf("the fact does not carry what was being cut: %v", err)
	}
	if elapsed > time.Second {
		t.Fatalf("the cut took %v; its bound was 30ms, so the bound is not the one that ended it", elapsed)
	}
	// The frames went out even though nothing answered: the cut was asked, and the agent's
	// silence is the finding, not the absence of an attempt.
	frames := framesOf(t, buf)
	if len(frames) != 2 || frames[0]["type"] != "abort" || frames[1]["cancelled"] != true {
		t.Fatalf("the cut did not send both of its frames before its bound: %v", frames)
	}
}

// TestAReadIsStillBoundedAsAReadAndACutAsACut is row 12.2's other half: the cut got a bound of
// its own, and that must not have moved the class a read pi answers from its event loop belongs
// to. The two classes are named by their reasons, and a test holds both names without sitting
// through either bound.
func TestAReadIsStillBoundedAsAReadAndACutAsACut(t *testing.T) {
	c := NewSilentClient()
	// The caller's deadline stands in for the class bound: what a test can hold to is the reason
	// that comes back, and the reason says which class the send belongs to.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := c.Send(ctx, map[string]any{"type": "get_state"}); !errors.Is(err, ErrRPCTimeout) {
		t.Fatalf("a read against a silent client = %v, want ErrRPCTimeout: a read is still the class that reads", err)
	} else if errors.Is(err, ErrCutUnacknowledged) {
		t.Fatalf("a read came back as a cut: %v", err)
	}
}

// TestNoCancelGoesOutOnAPathThatIsNotCutting holds the other shape of the finding: a parked
// question is released only by a cut. A client being retired, or its process going away, must not
// write a cancellation on its own — measured (research.md, case G) that a lone cancellation is
// read by the model as an answer, and the run continues as a completed run that owes a report.
func TestNoCancelGoesOutOnAPathThatIsNotCutting(t *testing.T) {
	c, buf, host := parkedClient(t)

	c.Stop(context.Background())
	if got := buf.written(); len(got) != 0 {
		t.Fatalf("a retiring client wrote %d record(s) to a question it was not cutting: %v", len(got), got)
	}
	close(host.hold)
	// Even when the reader's answer arrives after the client was retired, the question was already
	// released by the client's end: writing an answer to a process that is gone would be a second
	// writer of a decision the cut already made.
	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		if got := buf.written(); len(got) > 0 {
			t.Fatalf("after the client ended, an answer to the parked question was written: %v", got)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestTheReadersLateAnswerIsNotWrittenAfterACut is the same rule seen from the reader's side: the
// tap that arrives after the cut must not answer a question pi already released as cancelled, or
// the agent reads a second answer to a question that ended.
func TestTheReadersLateAnswerIsNotWrittenAfterACut(t *testing.T) {
	c, buf, host := parkedClient(t)

	done := make(chan error, 1)
	go func() { done <- c.Cut(context.Background(), "the reader stopped the run", Milliseconds(2000), false) }()
	frames := waitForFrames(t, buf, 2)
	abortID, _ := frames[0]["id"].(string)
	c.DeliverLine(`{"id":"` + abortID + `","type":"response","command":"abort","success":true}`)
	if err := <-done; err != nil {
		t.Fatalf("Cut: %v", err)
	}

	// The reader taps a minute late. The answer goes nowhere.
	close(host.hold)
	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		if len(buf.written()) > 2 {
			t.Fatalf("the reader's late answer was written after the cut released the question: %v", buf.written())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestACutOfARunThatIsNotParkedSendsNoCancelAtAll keeps the mechanism honest the other way round:
// with no question outstanding, the cut is the abort frame alone, and nothing else goes out.
func TestACutOfARunThatIsNotParkedSendsNoCancelAtAll(t *testing.T) {
	buf := &captureWriter{}
	c := NewSilentClient()
	c.stdin = buf

	done := make(chan error, 1)
	go func() { done <- c.Cut(context.Background(), "the reader stopped the run", Milliseconds(2000), false) }()

	frames := waitForFrames(t, buf, 1)
	if frames[0]["type"] != "abort" {
		t.Fatalf("a cut of a run that is not parked sent something else first: %v", frames[0])
	}
	abortID, _ := frames[0]["id"].(string)
	c.DeliverLine(`{"id":"` + abortID + `","type":"response","command":"abort","success":true}`)
	if err := <-done; err != nil {
		t.Fatalf("Cut on a run with no dialog outstanding: %v", err)
	}
	if got := buf.written(); len(got) != 1 {
		t.Fatalf("a cut with no question outstanding wrote %d record(s), want the abort alone: %v", len(got), got)
	}
}

// TestADialogCarriedAndAnsweredByTheReaderNeverEntersTheCut is the accounting that lets the cut
// name the right id: a question the reader already answered is not outstanding, so a later cut
// does not answer it a second time.
func TestADialogCarriedAndAnsweredByTheReaderNeverEntersTheCut(t *testing.T) {
	buf := &captureWriter{}
	host := &fakeHost{asked: make(chan agent.Dialog, 4), answer: agent.DialogAnswer{Value: "a"}}
	c := NewSilentClient()
	c.stdin = buf
	c.SetDialogHost(host)
	c.DeliverLine(`{"type":"extension_ui_request","id":"q-9","method":"select","title":"Which one?","options":["a","b"]}`)
	select {
	case <-host.asked:
	case <-time.After(2 * time.Second):
		t.Fatalf("the question never reached the centre")
	}
	waitForFrames(t, buf, 1) // the reader's own answer went back

	done := make(chan error, 1)
	go func() { done <- c.Cut(context.Background(), "the reader stopped the run", Milliseconds(2000), false) }()
	frames := waitForFrames(t, buf, 2)
	if frames[1]["type"] != "abort" {
		t.Fatalf("the second frame is not the cut's abort: %v", frames[1])
	}
	if len(buf.written()) != 2 {
		t.Fatalf("a cut answered a question the reader had already answered: %v", buf.written())
	}
	abortID, _ := frames[1]["id"].(string)
	c.DeliverLine(`{"id":"` + abortID + `","type":"response","command":"abort","success":true}`)
	if err := <-done; err != nil {
		t.Fatalf("Cut: %v", err)
	}
}

// TestCutOfAStoppedClientIsTheNamedEnd keeps the retired-client rule true for the new path: a
// client being retired answers nothing, and a cut asked of it says so rather than parking a
// caller behind a frame no process will read.
func TestCutOfAStoppedClientIsTheNamedEnd(t *testing.T) {
	c := NewSilentClient()
	c.Stop(context.Background())
	if err := c.Cut(context.Background(), "the reader stopped the run", Milliseconds(30), false); !errors.Is(err, ErrStopped) {
		t.Fatalf("Cut on a retired client = %v, want ErrStopped", err)
	}
}

// TestAQuestionIsReleasedOnceHoweverManyHandsAskForTheCut is the shape a real chat reaches: the
// reader taps `/stop` twice, or taps it while the drain asks for the same cut. Each cancellation
// is a frame the agent reads, so a question is answered once however many hands asked for the
// cut - the second cut finds nothing outstanding to release.
func TestAQuestionIsReleasedOnceHoweverManyHandsAskForTheCut(t *testing.T) {
	c, buf, host := parkedClient(t)
	defer close(host.hold)

	first := make(chan error, 1)
	go func() { first <- c.Cut(context.Background(), "the reader stopped the run", Milliseconds(2000), false) }()
	frames := waitForFrames(t, buf, 2)
	var cancels int
	var abortID string
	for _, f := range frames {
		switch f["type"] {
		case "abort":
			abortID, _ = f["id"].(string)
		case "extension_ui_response":
			cancels++
		}
	}
	if cancels != 1 {
		t.Fatalf("%d cancellations for one parked question, want 1: %v", cancels, frames)
	}

	// The second hand asks while the first cut is still outstanding.
	second := make(chan error, 1)
	go func() {
		second <- c.Cut(context.Background(), "the drain ended the turn", Milliseconds(2000), false)
	}()
	late := waitForFrames(t, buf, 3)
	for _, f := range late[2:] {
		if f["type"] == "extension_ui_response" {
			t.Fatalf("the second cut answered a question the first cut had already released: %v", f)
		}
	}
	for _, f := range late {
		if f["type"] == "abort" {
			if id, _ := f["id"].(string); id != abortID {
				c.DeliverLine(`{"id":"` + id + `","type":"response","command":"abort","success":true}`)
			}
		}
	}
	c.DeliverLine(`{"id":"` + abortID + `","type":"response","command":"abort","success":true}`)
	for _, wait := range []chan error{first, second} {
		select {
		case err := <-wait:
			if err != nil {
				t.Fatalf("a Cut failed: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("a Cut never came back")
		}
	}
}
