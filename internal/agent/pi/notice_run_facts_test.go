package pi

import (
	"context"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// What a turn reached, and what one run consisted of, are read here and nowhere else in this tree.
//
// Until row 14.5 of layered-module-architecture the centre did that reading itself, out of
// `ev["messages"]` and `ev["assistantMessageEvent"]`, and the tests that pinned it sat in internal/pi.
// Decision 19 group 1 moves the reading to this package for the reason the row states: a centre that
// switches on an agent's own field names is reading one implementation through the port built to keep
// that vocabulary out. So the facts below are pinned where they are produced — and pinned *as facts*,
// against the values the centre acts on, not against a wire shape.
//
// None of this duplicates the launcher's own tests. TestOneHarnessSaysWhatItsRunDidInTheOrderItSaidIt
// holds the order a run arrives in; these hold what each notice says about the turn it speaks, which is
// what a centre needs in order to decide anything: whether to ask the agent for the words it did not
// write, whether to reset the budget for asking, and what the run's last reconstruction was.

// endedTurn raises one harness, opens a turn on it, closes that turn with the frame given, and hands
// back the Ending that reached the centre's door. The frame is written as pi spells it, because this is
// the one package allowed to know that spelling; the assertion is always on the core's value.
func endedTurn(t *testing.T, endFrame string) *agent.Ending {
	t.Helper()
	ctx := context.Background()
	l, got := raising()
	conv := contract.ConversationIDFromInt64(41)
	door := newNotices()
	if err := l.Raise(ctx, conv, "/project", door, nil); err != nil {
		t.Fatalf("the raise failed: %v", err)
	}
	pipe := (*got)[0].cli
	pipe.DeliverLine(`{"type":"agent_start"}`)
	pipe.DeliverLine(endFrame)

	arrived := door.waitFor(t, 2)
	if arrived[0].notice.Kind != agent.NoticeBegins {
		t.Fatalf("the turn opened with %q, want the beginning", arrived[0].notice.Kind)
	}
	last := arrived[len(arrived)-1].notice
	if last.Kind != agent.NoticeEnds {
		t.Fatalf("the turn closed with %q, want the ending", last.Kind)
	}
	if last.Ending == nil {
		t.Fatal("the ending notice carried no ending: a centre cannot decide anything about a turn it cannot read")
	}
	return last.Ending
}

// assistant is one assistant message of pi's own record shape, with the text and the thinking it carries
// and the reason it stopped — the three facts the ending is measured from.
func assistant(stopReason, thinking, text string) string {
	var parts []string
	if thinking != "" {
		parts = append(parts, `{"type":"thinking","thinking":`+jsonString(thinking)+`}`)
	}
	if text != "" {
		parts = append(parts, `{"type":"text","text":`+jsonString(text)+`}`)
	}
	return `{"role":"assistant","stopReason":` + jsonString(stopReason) + `,"content":[` + joinFrames(parts) + `]}`
}

// joinFrames puts the protocol's own separator between the pieces of one fixture.
func joinFrames(parts []string) string {
	joined := ""
	for i, part := range parts {
		if i > 0 {
			joined += ","
		}
		joined += part
	}
	return joined
}

// jsonString quotes a Go string as a JSON string. Every fixture here is written as a raw protocol line,
// and a fixture that had to escape its own markup by hand would be a fixture nobody can read.
func jsonString(s string) string {
	out := `"`
	for _, r := range s {
		switch r {
		case '"':
			out += `\"`
		case '\\':
			out += `\\`
		case '\n':
			out += `\n`
		case '\t':
			out += `\t`
		default:
			out += string(r)
		}
	}
	return out + `"`
}

// TestATurnThatLeftItsReaderWithoutAReportIsNamedAsThat is the ending row 12.6 asks about, carried as the
// value the centre acts on. The ask itself lives in this package (the words spoken to pi are this side's),
// but the *decision to ask* is the centre's, and it is made from Ending.Reached — which is why the name has
// to be the contract's own ending name and not a private one: three layers read that name, and internal/agent
// says so in its own words.
func TestATurnThatLeftItsReaderWithoutAReportIsNamedAsThat(t *testing.T) {
	ending := endedTurn(t, `{"type":"agent_end","messages":[`+assistant("end_turn", "looking at the tree", "")+`]}`)
	if ending.Reached != contract.RunEndingWithoutAnswerWords {
		t.Errorf("Reached = %q, want %q: this is the ending the closing ask exists for", ending.Reached, contract.RunEndingWithoutAnswerWords)
	}
	if ending.Answer != "" {
		t.Errorf("Answer = %q: a turn that wrote no words must not be reported as having written some", ending.Answer)
	}
	if ending.Thinking != "looking at the tree" {
		t.Errorf("Thinking = %q: a run whose reasoning never streamed arrives here, and the centre recovers it from nothing else", ending.Thinking)
	}
	if ending.Stop != "end_turn" {
		t.Errorf("Stop = %q: the agent's own word for why it stopped travels for the journal and for a reader's question", ending.Stop)
	}
	if ending.Failure != "" {
		t.Errorf("Failure = %q: a turn that stopped cleanly reported no failure", ending.Failure)
	}
	if ending.WroteAnswerWords {
		t.Error("WroteAnswerWords = true for a turn that wrote no words at all")
	}
}

// TestATurnThatWroteItsRequestAsTextIsNamedByTheCallItWasNotGiven holds the 2026-11-05 pair of endings
// (08:08:20 and 08:14:39) that the Master reported as the bridge disagreeing with the agent about whether a
// run had finished. The two endings differ in one thing: what the turn ended on. The centre has to be able
// to name the tool it never ran, and the only way it can is if this side carries the words the turn stopped
// on rather than the words it wrote along the way.
func TestATurnThatWroteItsRequestAsTextIsNamedByTheCallItWasNotGiven(t *testing.T) {
	const markup = "<tool_call>\n<function=read>\n<parameter=path>\n/path/to/SKILL.md\n</parameter>\n</function>\n</tool_call>"
	ending := endedTurn(t, `{"type":"agent_end","messages":[`+assistant("stop", "", markup)+`]}`)
	if ending.Reached != contract.RunEndingCallNotExecuted {
		t.Errorf("Reached = %q, want %q", ending.Reached, contract.RunEndingCallNotExecuted)
	}
	if name := contract.CallAsTextToolName(ending.StoppedOn); name != "read" {
		t.Errorf("StoppedOn = %q: the ask and the journal line both name the tool through it, and it named %q", ending.StoppedOn, name)
	}
	if ending.WroteAnswerWords {
		t.Error("WroteAnswerWords = true: markup the harness never ran is not words the reader was given")
	}
}

// TestWhatATurnEndedOnIsNotWhatItWroteAlongTheWay pins the distinction that hid two live endings from both
// the closing ask and the cause the interface reads (openspec/changes/the-call-as-text-ending-is-named-and-asked,
// D1). A long run writes prose on its way to the ending; the ending is what it stopped on.
func TestWhatATurnEndedOnIsNotWhatItWroteAlongTheWay(t *testing.T) {
	const markup = "<tool_call>\n<function=tools__bash>\n<parameter=command>\nls\n</parameter>\n</function>\n</tool_call>"
	ending := endedTurn(t, `{"type":"agent_end","messages":[`+
		assistant("", "", "I will check the tree first.")+`, `+assistant("stop", "", markup)+`]}`)
	if ending.Reached != contract.RunEndingCallNotExecuted {
		t.Errorf("Reached = %q: the earlier prose must not hide what the turn stopped on", ending.Reached)
	}
	if ending.StoppedOn != markup {
		t.Errorf("StoppedOn = %q, want only the words the turn ended with", ending.StoppedOn)
	}
	if ending.Answer == ending.StoppedOn {
		t.Error("Answer == StoppedOn: the whole of what a run wrote is not the last thing it wrote, and the two are asked about for different decisions")
	}
	if ending.Answer == "" {
		t.Error("Answer is empty: the run did write words, and the centre finalises the run from them")
	}
}

// TestATurnThatWroteAnAnswerCarriesThoseWordsAndAsksForNothing is the ordinary case, and it is the case
// that must stay quiet: a run that answered is not asked to answer again, and its budget for being asked is
// refilled. The refill is made from Ending.WroteAnswerWords, because raw text that turns out to be markup
// must not spend a budget it never earned (row 12.13).
func TestATurnThatWroteAnAnswerCarriesThoseWordsAndAsksForNothing(t *testing.T) {
	ending := endedTurn(t, `{"type":"agent_end","messages":[`+assistant("end_turn", "", "Everything is done.")+`]}`)
	if ending.Reached != "" {
		t.Errorf("Reached = %q: a turn that wrote its answer is not an ending anyone owes an ask for", ending.Reached)
	}
	if ending.Answer != "Everything is done." {
		t.Errorf("Answer = %q", ending.Answer)
	}
	if !ending.WroteAnswerWords {
		t.Error("WroteAnswerWords = false: this run wrote an answer")
	}
}

// TestATurnThatReportedAFailureReachesTheCentreAsAFailureNotAnAnswer keeps the two apart on purpose: a
// failure ends a run as an error event, and the interface words it differently from an answer. Measured on
// this machine 2026-11-09: pi reports an aborted run with its own sentence in the error field.
func TestATurnThatReportedAFailureReachesTheCentreAsAFailureNotAnAnswer(t *testing.T) {
	ctx := context.Background()
	l, got := raising()
	conv := contract.ConversationIDFromInt64(42)
	door := newNotices()
	if err := l.Raise(ctx, conv, "/project", door, nil); err != nil {
		t.Fatalf("the raise failed: %v", err)
	}
	(*got)[0].cli.DeliverLine(`{"type":"agent_start"}`)
	(*got)[0].cli.DeliverLine(`{"type":"agent_end","messages":[{"role":"assistant","stopReason":"error","errorMessage":"the model failed","content":[]}]}`)

	arrived := door.waitFor(t, 2)
	notice := arrived[len(arrived)-1].notice
	if notice.Kind != agent.NoticeEnds || notice.Ending == nil {
		t.Fatalf("the run closed with %q", notice.Kind)
	}
	if notice.Ending.Failure != "the model failed" {
		t.Errorf("Failure = %q: the agent's own words about a failed run travel, or the reader is told only that something went wrong", notice.Ending.Failure)
	}
	if notice.Ending.Reached != "" {
		t.Errorf("Reached = %q: a failed run is not an ending owed an ask for words", notice.Ending.Reached)
	}
}

// TestANewTurnStartsANewReconstructionOfWhatTheAgentWrote is the fact the centre is about to depend on
// completely. Today each side holds a reconstruction: the adapter's reader holds one, and the centre holds a
// second one of its own (s.runStream) whose four questions it asks at the end of every run. When the centre's
// copy goes, this package's is the only one — so a marker belonging to a block the new turn never opened must
// not complete a block from the turn before it, and the text of a new run must not carry the old one's pieces.
func TestANewTurnStartsANewReconstructionOfWhatTheAgentWrote(t *testing.T) {
	ctx := context.Background()
	l, got := raising()
	conv := contract.ConversationIDFromInt64(43)
	door := newNotices()
	if err := l.Raise(ctx, conv, "/project", door, nil); err != nil {
		t.Fatalf("the raise failed: %v", err)
	}
	pipe := (*got)[0].cli

	// The first turn: one reasoning block, closed and delivered.
	pipe.DeliverLine(`{"type":"agent_start"}`)
	pipe.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"thinking_delta","contentIndex":0,"delta":"the first turn"}}`)
	pipe.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"thinking_end","contentIndex":0}}`)
	first := door.waitFor(t, 3)
	if first[1].notice.Kind != agent.NoticeThoughtGrows || first[1].notice.Block.Text != "the first turn" {
		t.Fatalf("the first turn's growth arrived as %+v: the open thought travels while it is being written", first[1].notice)
	}
	if first[2].notice.Kind != agent.NoticeWords || first[2].notice.Block.Text != "the first turn" {
		t.Fatalf("the first turn produced %+v", first[2].notice)
	}

	// The second turn opens, and a stray end marker for a block this turn never wrote arrives. It completes
	// nothing: a centre shown another run's reasoning inside this one would be shown text its agent never
	// wrote during this run.
	pipe.DeliverLine(`{"type":"agent_start"}`)
	pipe.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"thinking_end","contentIndex":0}}`)
	second := door.waitFor(t, 4)
	if got := kindsOf(second[3:]); len(got) != 1 || got[0] != agent.NoticeBegins {
		t.Fatalf("after the second turn began the notices were %v: a marker for a block this turn never opened completes nothing", got)
	}

	// And the answer the second turn writes is its own, with nothing of the first run in it.
	pipe.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","contentIndex":1,"delta":"the second turn"}}`)
	pipe.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"text_end","contentIndex":1}}`)
	words := door.waitFor(t, 5)
	last := words[4].notice
	if last.Kind != agent.NoticeWords || last.Block.Kind != contract.BlockAnswer || last.Block.Text != "the second turn" {
		t.Fatalf("the second turn's answer arrived as %+v", last)
	}
}

// TestWordsThatArrivedBeforeAnyTurnAnnouncedItselfAreNotAttributedToAnotherRun states the guard inside the
// reader rather than letting it be an accident: folding a piece of text into a reconstruction of nothing would
// attribute one turn's words to the turn that arrives after it.
func TestWordsThatArrivedBeforeAnyTurnAnnouncedItselfAreNotAttributedToAnotherRun(t *testing.T) {
	ctx := context.Background()
	l, got := raising()
	conv := contract.ConversationIDFromInt64(44)
	door := newNotices()
	if err := l.Raise(ctx, conv, "/project", door, nil); err != nil {
		t.Fatalf("the raise failed: %v", err)
	}
	pipe := (*got)[0].cli
	// A marker with no turn standing behind it. Nothing may have been delivered when the raise's own
	// readiness read answered, so the door is still empty.
	pipe.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"thinking_delta","contentIndex":0,"delta":"orphan"}}`)
	pipe.DeliverLine(`{"type":"message_update","assistantMessageEvent":{"type":"thinking_end","contentIndex":0}}`)
	if arrived := door.arrived(); len(arrived) != 0 {
		t.Fatalf("words that arrived before any turn began reached the door as %v", kindsOf(arrived))
	}
}

// TestAStandingToolCallIsCarriedNamedAndItsResultPairedOntoThatCall carries the half of the tool fact the
// centre shows a reader: the words the open line carried, kept identical when the finished block replaces it,
// so a draft does not churn under a reader mid-run (openspec/changes/show-tool-calls-whole-while-they-run).
func TestAStandingToolCallIsCarriedNamedAndItsResultPairedOntoThatCall(t *testing.T) {
	ctx := context.Background()
	l, got := raising()
	conv := contract.ConversationIDFromInt64(45)
	door := newNotices()
	if err := l.Raise(ctx, conv, "/project", door, nil); err != nil {
		t.Fatalf("the raise failed: %v", err)
	}
	pipe := (*got)[0].cli
	pipe.DeliverLine(`{"type":"agent_start"}`)
	pipe.DeliverLine(`{"type":"tool_execution_start","toolCallId":"call-7","toolName":"bash","args":{"command":"ls -la"}}`)
	pipe.DeliverLine(`{"type":"tool_execution_end","toolCallId":"call-7","toolName":"bash","result":{"content":[{"type":"text","text":"file one"}]}}`)

	arrived := door.waitFor(t, 3)
	open, closed := arrived[1].notice, arrived[2].notice
	if open.Kind != agent.NoticeToolBegins || open.Block == nil {
		t.Fatalf("the open call arrived as %+v", open)
	}
	if open.Block.CallRef != "call-7" || open.Block.ToolName != "bash" {
		t.Errorf("the open call carries %q / %q, want the identity this agent gave the call and the tool it named", open.Block.CallRef, open.Block.ToolName)
	}
	if open.Block.Text == "" || open.Block.Text == "bash" {
		t.Errorf("the open call carries %q: a reader reads an action, not a bare tool name (row 12.3)", open.Block.Text)
	}
	if closed.Kind != agent.NoticeToolEnds || closed.Block == nil {
		t.Fatalf("the finished call arrived as %+v", closed)
	}
	if closed.Block.CallRef != "call-7" || !closed.Block.ResultKnown {
		t.Errorf("the finished call carries %q / result known=%v", closed.Block.CallRef, closed.Block.ResultKnown)
	}
	if closed.Block.Text != open.Block.Text {
		t.Errorf("the finished block reworded the line the reader was already shown: %q over %q", closed.Block.Text, open.Block.Text)
	}
}
