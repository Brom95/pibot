package manager

// The centre's side of steering a reader's text into a run that is already going (rows 2.2 and 2.3 of
// reader-text-steers-the-run). The reading these tests state was taken from a live pi 1.5.0 process in row
// 1.1 on 2026-11-07 and is quoted there: a steer the kernel queues answers {"disposition": "queued"} in a
// millisecond and the text becomes model-visible at the boundary of the agent's own turn; a steer an input
// handler consumed answers {"disposition": "handled"} and never reaches a model; and a steer written to an
// idle session is queued rather than refused, which is why nothing here steers a session that is not running.
//
// The agent is a function, not a process: each test states the answer the agent gives, because the answer is
// the fact the centre acts on. No test sits through the 30-minute wait a prompt response can cost, and none
// waits on the steer bound either - the one test that needs it armed short states the bound in milliseconds.

import (
	"context"
	"github.com/brom/pibot/internal/agent"
	"testing"
)

// steerRecorder stands in for the session's agent and answers every steer frame with the answer the test
// names. It records the frames, so a test can say what was asked as well as what was decided.
// steerRecorder stands in for the session's agent and answers every send with the answer the test
// names. It records what the centre asked for, so a test can say as well what was put in front of the
// agent - a text, its purpose, the patience it was waited for with - as what was decided about it.
func steerRecorder(answer *sendAnswer, err error) (*[]agent.Prompt, func(context.Context, *Session, agent.Prompt) (*sendAnswer, error)) {
	frames := &[]agent.Prompt{}
	return frames, func(_ context.Context, _ *Session, prompt agent.Prompt) (*sendAnswer, error) {
		*frames = append(*frames, prompt)
		return answer, err
	}
}

// TestAReadersTextReachesTheRunThatIsAlreadyGoing is the promise of the change. A run is going, the reader
// sends more text, and that text goes to the run: the bridge writes one steer frame carrying the same
// agent-facing message a prompt would have carried, and on the kernel's "queued" answer the chat's park stays
// empty. The park is the fallback, not the destination - which is the whole reason a measured 22-minute run
// stopped holding a reader's sentence behind itself.
func TestAReadersTextReachesTheRunThatIsAlreadyGoing(t *testing.T) {
	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(51), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background(), draftID: "1"}
	s.live = true
	m.sessions[convOf(51)] = s

	answer := &sendAnswer{Success: true, Disposition: agent.DispositionQueued}
	frames, send := steerRecorder(answer, nil)
	m.sendSteerFn = send

	const text = "hold off on the report, show the diff first"
	if err := m.SendPrompt(context.Background(), 51, "/tmp", text, nil, nil); err != nil {
		t.Fatalf("the steered text returned an error: %v", err)
	}

	if len(*frames) != 1 {
		t.Fatalf("the running chat received %d steer frames, want exactly one", len(*frames))
	}
	frame := (*frames)[0]
	// What the centre decides is why a text is sent: a run in flight takes text that joins it
	// (agent.PurposeJoinsRun), and which command pi reads that as is the adapter's own measurement
	// (TestEveryReasonForATextChoosesTheFramePiReadsItIn, internal/agent/pi/live_test.go:400).
	if frame.Purpose != agent.PurposeJoinsRun {
		t.Fatalf("the running chat was handed a text of purpose %q; a run in flight takes text that joins it, and only that", frame.Purpose)
	}
	if frame.Text != text {
		t.Fatalf("the steered text arrived as %q, want the reader's own words", frame.Text)
	}
	s.mu.Lock()
	waiting := s.queue.Len()
	status := s.Status
	arrival := s.promptArrival
	s.mu.Unlock()
	if waiting != 0 {
		t.Fatalf("the text joined a run and also stands in the park (%d parked): a reader whose words are inside the run must not be told to wait for it", waiting)
	}
	if status != "running" {
		t.Fatalf("steering a run left the chat %q: steering is not the end of a run and takes no mark back", status)
	}
	if arrival != ArrivalJoined {
		t.Fatalf("the session answers %v about the reader's last text, want ArrivalJoined", arrival)
	}
	if got := m.LastPromptArrival(51); got != ArrivalJoined {
		t.Fatalf("the centre answers %v for the chat, want ArrivalJoined: the interface words this fact, so it has to be able to ask it", got)
	}
}

// TestASteerTheKernelDidNotQueueStandsInThePark is the fallback the park was always meant to be, and the
// hazard row 1.1 measured. The send succeeded and the answer says so; a handler of the agent's own kernel
// consumed the text, and no model will read it. An implementation that trusted `success` would report the
// reader's words as joined to a run that will never read them - the same shape as the bug the
// handled-prompt change closed on 2026-11-06, one command boundary away from the fix.
func TestASteerTheKernelDidNotQueueStandsInThePark(t *testing.T) {
	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(52), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background(), draftID: "1"}
	s.live = true
	m.sessions[convOf(52)] = s

	answer := &sendAnswer{Success: true, Disposition: agent.DispositionConsumed}
	frames, send := steerRecorder(answer, nil)
	m.sendSteerFn = send

	if err := m.SendPrompt(context.Background(), 52, "/tmp", "change the plan", nil, nil); err != nil {
		t.Fatalf("the parked text returned an error: %v", err)
	}
	if len(*frames) != 1 {
		t.Fatalf("the text was not even offered to the run (frames: %d), want one attempt before the park", len(*frames))
	}
	s.mu.Lock()
	waiting := s.queue.Len()
	arrival := s.promptArrival
	s.mu.Unlock()
	if waiting != 1 {
		t.Fatalf("a text the kernel consumed instead of queuing stands %d deep in the park, want 1: the reader's words may be swallowed by an extension, they may not vanish", waiting)
	}
	if arrival != ArrivalWaiting {
		t.Fatalf("the session answers %v, want ArrivalWaiting: an accepted send is not a delivery", arrival)
	}
}

// TestASteerThatNeverAnswersParksTheTextAndLeavesTheClientAlone states what a bound is for. The frame went
// out and nothing answered it, and this wait happens while the session lock is held - so the bound is the
// wall between one unanswered frame and a chat that answers nobody for half an hour. The bound is stated in
// milliseconds for that reason, and the park takes the text as soon as it fires.
//
// The client is left alone on purpose. A prompt whose send was released by a client that answers no more is
// evidence about that client (Manager.sendPrompt); a steer frame that went unanswered says nothing of the
// kind, because the run this centre was steering into may be streaming its answer right now.
func TestASteerThatNeverAnswersParksTheTextAndLeavesTheClientAlone(t *testing.T) {
	m := NewManager("", nil, "", 2)
	m.setSteerWait(Milliseconds(20))
	s := &Session{ConvID: convOf(53), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background(), draftID: "1"}
	s.live = true
	m.sessions[convOf(53)] = s

	if err := m.SendPrompt(context.Background(), 53, "/tmp", "silence because the agent is quiet", nil, nil); err != nil {
		t.Fatalf("the parked text returned an error: %v", err)
	}
	s.mu.Lock()
	waiting := s.queue.Len()
	arrival := s.promptArrival
	stillSame := s.live
	s.mu.Unlock()
	if waiting != 1 {
		t.Fatalf("a steer that never answered left %d parked prompts, want 1", waiting)
	}
	if arrival != ArrivalWaiting {
		t.Fatalf("the session answers %v, want ArrivalWaiting", arrival)
	}
	if !stillSame {
		t.Fatal("a steer that went unanswered replaced the client: a frame that is not answered is not evidence about a process that is working")
	}
}

// TestACommandOfTheReaderIsNeverHandedToSteering keeps a command out of the steering queue.
// docs/rpc-commands.md:48 draws the line for the agent's sake: "Skill commands and prompt templates are
// expanded. Extension commands are not allowed (use prompt instead)". This centre cannot tell a command the
// reader installed as an extension from one pi expands itself, so it keeps to the side of the line that is
// always allowed: plain text steers, a text that starts with "/" travels as it always did.
func TestACommandOfTheReaderIsNeverHandedToSteering(t *testing.T) {
	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(54), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background(), draftID: "1"}
	s.live = true
	m.sessions[convOf(54)] = s

	frames, send := steerRecorder(&sendAnswer{Success: true, Disposition: agent.DispositionQueued}, nil)
	m.sendSteerFn = send

	if err := m.SendPrompt(context.Background(), 54, "/tmp", "/search-config mcp", nil, nil); err != nil {
		t.Fatalf("the parked command returned an error: %v", err)
	}
	if len(*frames) != 0 {
		t.Fatalf("a slash command was handed to steering (%d frames): pi does not allow extension commands there, and this centre cannot tell which ones they are", len(*frames))
	}
	s.mu.Lock()
	waiting := s.queue.Len()
	s.mu.Unlock()
	if waiting != 1 {
		t.Fatalf("the command stands %d deep in the park, want 1: it must reach the agent as a prompt of its own when the run ends", waiting)
	}
}

// TestAChatWithNoRunGoingStillStartsItsRun is the other half of row 2.3's Verify: the idle path is
// untouched. Row 1.1 explains why this matters more than it looks: pi answers a steer written to an idle
// session with "queued" and no error, and nothing starts a turn for it - the text would sit in a steering
// queue until some later run picked it up, which is a lost message under a better name.
func TestAChatWithNoRunGoingStillStartsItsRun(t *testing.T) {
	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(55), Dir: "/tmp", Status: "idle", Manager: m, ctx: context.Background(), draftID: "1"}
	s.live = true
	m.sessions[convOf(55)] = s

	steerFrames, steer := steerRecorder(nil, nil)
	m.sendSteerFn = steer
	var promptFrames []agent.Prompt
	m.sendPromptFn = func(_ context.Context, _ *Session, prompt agent.Prompt) (*sendAnswer, error) {
		promptFrames = append(promptFrames, prompt)
		return &sendAnswer{Success: true, Disposition: agent.DispositionStarted}, nil
	}

	if err := m.SendPrompt(context.Background(), 55, "/tmp", "put the report together", nil, nil); err != nil {
		t.Fatalf("the prompt returned an error: %v", err)
	}
	if len(*steerFrames) != 0 {
		t.Fatalf("an idle chat was steered (%d frames): a queue nobody started a run over never delivers the text", len(*steerFrames))
	}
	if len(promptFrames) != 1 || promptFrames[0].Purpose != agent.PurposeReader {
		t.Fatalf("the idle chat did not start its own run: %#v", promptFrames)
	}
	s.mu.Lock()
	status := s.Status
	arrival := s.promptArrival
	s.mu.Unlock()
	if status != "running" {
		t.Fatalf("a run the reader started left the chat %q", status)
	}
	if arrival != ArrivalNone {
		t.Fatalf("a message that starts its own run answers %v, want ArrivalNone: it neither joined a run in flight nor waits for one, and the footer has nothing to say about it", arrival)
	}
}

// TestARunEndingLetsGoOfTheClaimThatTheTextJoined closes the fact. The reader's text joined a run; the run
// ended. From that moment the chat has nothing in flight, and an interface that keeps showing "joined the
// run" would be showing a wait that finished - a footer claiming something the reader already read.
func TestARunEndingLetsGoOfTheClaimThatTheTextJoined(t *testing.T) {
	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(56), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background(), draftID: "1"}
	s.live = true
	m.sessions[convOf(56)] = s
	s.mu.Lock()
	s.promptArrival = ArrivalJoined
	s.mu.Unlock()

	s.feedHarnessEvent(runEndEvent("Done."))

	if got := m.LastPromptArrival(56); got != ArrivalNone {
		t.Fatalf("the chat answers %v about its reader's last text after its run ended, want ArrivalNone", got)
	}
}
