// Row 2.1 of work-resumes-on-the-readers-word: a message the reader writes, in a conversation whose project holds
// an active goal and open rows, carries the row that is next - its number, its Verify line whole, and the files and
// notes the work record attaches to it - in front of his own words.
//
// What is measured today: only the boundary between runs carries a row. A session the reader wakes with a sentence
// starts from his sentence alone, and spends its first turns re-reading the project to find out what it was doing -
// the cost the reader named on 2026-11-16, when he asked why the goal does not pin the agent back to the work.
package manager

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestAReadersMessageCarriesTheRowThatIsNext(t *testing.T) {
	const dir = "/tmp/pibot-reader-carry-project"
	m := NewManager("", nil, "", 2)
	m.SetWorkSource(&fakeWorkSource{byDir: map[string][]WorkChange{
		dir: {{
			Name: "alpha-change", Closed: 1, Open: 3, Total: 4, Share: 25, HasChecklist: true,
			GoalState: "active", GoalReason: "the reader asked for the loop",
			Holder: "01a1bbbb-0000", HolderKind: "session",
			Next: &WorkRow{
				ID:     "1.2",
				Title:  "1.2 Bind the port the reader chose",
				Verify: "the fixture names the row and the count it must print, and prints nothing else.",
				Files:  []string{"internal/manager/manager.go", "internal/manager/chatwork.go"},
				Notes:  []string{"one carry per run, or the session reads the same row twice"},
			},
		}},
	}})
	m.bindings.Ensure(88).BindDir(dir)
	m.bindings.Ensure(88).BindSession("/home/me/.pi/agent/sessions/01a1bbbb-0000.jsonl")

	a := newFakeAgent(m, convOf(88))
	s := &Session{ConvID: convOf(88), Dir: dir, Status: "idle", Manager: m, ctx: context.Background(), draftID: "1"}
	m.sessions[convOf(88)] = s
	s.live = true

	sent := make(chan error, 1)
	go func() {
		sent <- m.SendPrompt(context.Background(), 88, dir, "fix the port binding", nil, nil)
	}()

	var texts []string
	for i := 0; i < 200; i++ {
		for _, p := range a.sent() {
			texts = append(texts, p.Text)
		}
		if len(texts) >= 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	s.feedHarnessEvent(runEndEvent("The binding is fixed."))
	if err := <-sent; err != nil {
		t.Fatalf("the reader's message came back with an error: %v", err)
	}
	if len(texts) != 1 {
		t.Fatalf("the reader's message reached the agent as %d prompts, want 1: %q", len(texts), texts)
	}
	got := texts[0]

	// The row, whole: the number, the title, the Verify line as the checklist writes it, the attached files and
	// the attached notes. A carry that names only the number hands the session a task it cannot start without
	// reading the checklist again, which is the cost the row exists to remove.
	for _, want := range []string{
		"row 1.2",
		"Bind the port the reader chose",
		"Verify: the fixture names the row and the count it must print, and prints nothing else.",
		"internal/manager/chatwork.go",
		"one carry per run, or the session reads the same row twice",
		"3 open",
		"alpha-change",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the prompt the run received does not carry %q; the run received:\n%s", want, got)
		}
	}

	// His own words are still his own, and they are not buried: the carry stands in front of them, and the
	// sentence he typed is the last thing the agent reads.
	if !strings.HasSuffix(strings.TrimSpace(got), "fix the port binding") {
		t.Errorf("the reader's words should end the prompt the agent receives, got:\n%s", got)
	}

	// The trap this row names: the carry must not arrive twice in one run, because the boundary between runs
	// already carries a row and a session told the same row twice reads it as two tasks.
	if n := strings.Count(got, "row 1.2"); n != 1 {
		t.Errorf("one carry per run: the prompt names row 1.2 %d times, got:\n%s", n, got)
	}
}

// TestTheCarrySurvivesARunWhoseProcessDied is row 2.2 of work-resumes-on-the-readers-word: the carry does not
// belong to the run that ended at its boundary. It belongs to the conversation, and it has to be there when the
// previous run was ended by the death of its process - the shape the live journal of pibot.service wrote twice on
// 2026-11-16, at 20:39:08 and at 20:50:44: `onProcessExit ... detached=false status="running"`, a run gone with no
// boundary event of its own. The message written after such a death opens a run on a host that never saw the work,
// and if it arrives carrying only the reader's sentence, that run starts from nothing.
func TestTheCarrySurvivesARunWhoseProcessDied(t *testing.T) {
	const dir = "/tmp/pibot-reader-carry-dead-project"
	m := NewManager("", nil, "", 2)
	m.SetWorkSource(&fakeWorkSource{byDir: map[string][]WorkChange{
		dir: {{
			Name: "alpha-change", Closed: 1, Open: 3, Total: 4, Share: 25, HasChecklist: true,
			GoalState: "active", GoalReason: "the reader asked for the loop",
			Holder: "01a1bbbb-0000", HolderKind: "session",
			Next: &WorkRow{
				ID:     "1.2",
				Title:  "1.2 Bind the port the reader chose",
				Verify: "the fixture names the row and the count it must print, and prints nothing else.",
				Files:  []string{"internal/manager/manager.go"},
				Notes:  []string{"the dead host shape: onProcessExit with the run in flight, no boundary event"},
			},
		}},
	}})
	m.bindings.Ensure(89).BindDir(dir)
	m.bindings.Ensure(89).BindSession("/home/me/.pi/agent/sessions/01a1bbbb-0000.jsonl")

	a := newFakeAgent(m, convOf(89))
	s := &Session{ConvID: convOf(89), Dir: dir, Status: "idle", Manager: m, ctx: context.Background(), draftID: "5"}
	m.sessions[convOf(89)] = s
	s.live = true

	first := make(chan error, 1)
	go func() {
		first <- m.SendPrompt(context.Background(), 89, dir, "start the port work", nil, nil)
	}()
	if n := waitForPrompts(a, 1); n < 1 {
		t.Fatalf("the reader's first message never reached the agent: %d prompts sent", n)
	}
	// The run is in flight when its process dies. Nothing about this is a boundary: no answer came, no settle
	// event came, the process went away.
	m.onProcessExit(s)
	if err := <-first; err != nil {
		t.Logf("the first send reported an error after the death, which the centre's own end-of-run path may answer: %v", err)
	}

	second := make(chan error, 1)
	go func() {
		second <- m.SendPrompt(context.Background(), 89, dir, "and use the port I chose", nil, nil)
	}()
	if n := waitForPrompts(a, 2); n < 2 {
		m.mu.Lock()
		held := m.sessions[convOf(89)] != nil
		m.mu.Unlock()
		t.Fatalf("the message written after the death of the previous run's process reached the agent as %d prompt(s) in all, want 2 (a session bound to the chat: %v)", n, held)
	}
	if err := <-second; err != nil {
		t.Fatalf("the reader's message after the death came back with an error: %v", err)
	}

	texts := a.sent()
	got := texts[len(texts)-1].Text
	for _, want := range []string{
		"row 1.2",
		"Verify: the fixture names the row and the count it must print, and prints nothing else.",
		"internal/manager/manager.go",
		"the dead host shape: onProcessExit with the run in flight, no boundary event",
		"3 open",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the run the dead host raised does not carry %q; it received:\n%s", want, got)
		}
	}
	if !strings.HasSuffix(strings.TrimSpace(got), "and use the port I chose") {
		t.Errorf("the reader's own words should end the prompt, got:\n%s", got)
	}
	if n := strings.Count(got, "row 1.2"); n != 1 {
		t.Errorf("one carry per run: the prompt after the death names row 1.2 %d times, got:\n%s", n, got)
	}
}

// waitForPrompts waits for the fake agent to have taken at least n prompts, and answers how many it took.
func waitForPrompts(a *fakeAgent, n int) int {
	for i := 0; i < 200; i++ {
		if got := len(a.sent()); got >= n {
			return got
		}
		time.Sleep(5 * time.Millisecond)
	}
	return len(a.sent())
}

// carryFixture builds a centre whose chat is bound to a project whose planning state a test writes down, with one
// live session and a fake agent that records every text the centre put in front of it. Both tests of row 2.3 ask
// the same question of it: what does a run receive when there is no row to offer, and does the centre begin a run
// the reader stopped?
func carryFixture(t *testing.T, chatID int64, dir string, change WorkChange) (*Manager, *fakeAgent, *Session) {
	t.Helper()
	m := NewManager("", nil, "", 2)
	m.SetWorkSource(&fakeWorkSource{byDir: map[string][]WorkChange{dir: {change}}})
	m.bindings.Ensure(chatID).BindDir(dir)
	m.bindings.Ensure(chatID).BindSession("/home/me/.pi/agent/sessions/01a1bbbb-0000.jsonl")
	a := newFakeAgent(m, convOf(chatID))
	s := &Session{ConvID: convOf(chatID), Dir: dir, Status: "idle", Manager: m, ctx: context.Background(), draftID: "7"}
	m.mu.Lock()
	m.sessions[convOf(chatID)] = s
	m.mu.Unlock()
	s.live = true
	return m, a, s
}

// sendReaderMessage hands the centre a sentence the reader wrote and waits for the fake agent to have taken
// wantPrompt prompts in all, answering every text it took in the order it took them.
func sendReaderMessage(t *testing.T, m *Manager, a *fakeAgent, chatID int64, dir, text string, wantPrompts int) []string {
	t.Helper()
	res := make(chan error, 1)
	go func() {
		res <- m.SendPrompt(context.Background(), chatID, dir, text, nil, nil)
	}()
	if n := waitForPrompts(a, wantPrompts); n < wantPrompts {
		t.Fatalf("the reader's message reached the agent as %d prompt(s) in all, want %d", n, wantPrompts)
	}
	if err := <-res; err != nil {
		t.Fatalf("the reader's message came back with an error: %v", err)
	}
	texts := make([]string, 0, len(a.sent()))
	for _, p := range a.sent() {
		texts = append(texts, p.Text)
	}
	return texts
}

// waitForNotRunning answers the status the chat is left with after waiting up to tries checks that it is no
// longer marked running. An empty answer means the mark came down.
func waitForNotRunning(s *Session, tries int) string {
	for i := 0; i < tries; i++ {
		s.mu.Lock()
		status := s.Status
		s.mu.Unlock()
		if status != "running" {
			return ""
		}
		time.Sleep(5 * time.Millisecond)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Status
}

// TestAReadersMessageCarriesTheRowThatIsNextWithNothingOpenCarriesNothing is the first of the two further tests
// row 2.3 names: a conversation whose change holds no open row gets no carry at all. The fixture lets the seam
// still hand over a row for a change whose every row is closed, because that is the shape this guard exists for:
// the gate is the open rows, and a row that arrived by mistake must not become a task.
func TestAReadersMessageCarriesTheRowThatIsNextWithNothingOpenCarriesNothing(t *testing.T) {
	const dir = "/tmp/pibot-reader-carry-nothing-open"
	m, a, _ := carryFixture(t, 91, dir, WorkChange{
		Name: "alpha-change", Closed: 4, Open: 0, Total: 4, Share: 100, HasChecklist: true,
		GoalState: "active", GoalReason: "the reader asked for the loop",
		Holder: "01a1bbbb-0000", HolderKind: "session",
		Next: &WorkRow{ID: "4.1", Title: "4.1 A row the seam should not have offered", Verify: "a stale row", Files: []string{"old/file.go"}},
	})
	texts := sendReaderMessage(t, m, a, 91, dir, "the work is done, write the summary", 1)
	if got := texts[0]; got != "the work is done, write the summary" {
		t.Errorf("a change with every row closed carries the reader's message alone, and no row is offered; it received:\n%s", got)
	}

	// The same answer when the seam says plainly there is no open row: nil is a fact, not a gap to fill.
	m2, a2, _ := carryFixture(t, 92, dir+"-nil", WorkChange{
		Name: "alpha-change", Closed: 4, Open: 0, Total: 4, Share: 100, HasChecklist: true,
		GoalState: "active", GoalReason: "the reader asked for the loop",
		Holder: "01a1bbbb-0000", HolderKind: "session",
	})
	texts2 := sendReaderMessage(t, m2, a2, 92, dir+"-nil", "ship it", 1)
	if got := texts2[0]; got != "ship it" {
		t.Errorf("a seam that names no open row carries nothing; it received:\n%s", got)
	}
}

// TestAReadersMessageCarriesTheRowThatIsNextDoesNotReopenARunTheReaderStopped is the second further test row 2.3
// names, and it keeps the answer the existing requirement already writes - "WHEN the reader stops a run while rows
// are still open, THEN no further turn begins, and nothing re-opens the run the reader stopped" - asserted here so
// the new carry cannot widen into a restart. The stopped run stays stopped; only a sentence the reader wrote
// begins a run.
func TestAReadersMessageCarriesTheRowThatIsNextDoesNotReopenARunTheReaderStopped(t *testing.T) {
	const dir = "/tmp/pibot-reader-carry-stopped-run"
	m, a, s := carryFixture(t, 90, dir, WorkChange{
		Name: "alpha-change", Closed: 1, Open: 3, Total: 4, Share: 25, HasChecklist: true,
		GoalState: "active", GoalReason: "the reader asked for the loop",
		Holder: "01a1bbbb-0000", HolderKind: "session",
		Next: &WorkRow{ID: "1.2", Title: "1.2 Bind the port the reader chose", Verify: "the fixture names the row and the count it must print", Files: []string{"internal/manager/manager.go"}},
	})
	first := sendReaderMessage(t, m, a, 90, dir, "start the port work", 1)

	// The reader stops the run that his own message opened, and the agent answers the stop the way pi answers
	// it: an agent_end whose stopReason is "aborted", with no answer the reader was waiting for.
	if err := m.Abort(context.Background(), 90); err != nil {
		t.Fatalf("the reader's stop press failed: %v", err)
	}
	s.feedHarnessEvent(map[string]any{
		"type": "agent_end",
		"messages": []any{map[string]any{
			"role": "assistant", "stopReason": "aborted",
			"content": []any{map[string]any{"type": "text", "text": ""}},
		}},
	})
	if stuck := waitForNotRunning(s, 200); stuck != "" {
		t.Fatalf("the run the reader stopped kept the chat marked running: %q", stuck)
	}
	mu := m.sessions[convOf(90)]
	if mu == nil {
		t.Fatalf("the stop press left the chat with no session at all, so his next message has nowhere to go")
	}

	// Nothing re-opens that run: without a sentence from him, no further prompt leaves the centre.
	deadline := time.Now().Add(400 * time.Millisecond)
	for time.Now().Before(deadline) {
		if n := len(a.sent()); n > 1 {
			t.Fatalf("a further run began without a message from the reader: %d prompts sent, the stopped run's was %q", n, first[0])
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.mu.Lock()
	status := mu.Status
	mu.mu.Unlock()
	if status == "running" {
		t.Errorf("the run the reader stopped is still marked running, so it holds the chat: status %q", status)
	}

	// His next sentence opens a run of its own, and that run - not the one he stopped - is met with the row.
	texts := sendReaderMessage(t, m, a, 90, dir, "now the second half", 2)
	if got := texts[0]; got != "start the port work" && !strings.Contains(got, "start the port work") {
		t.Errorf("the stopped run's prompt was sent more than once: %q", texts[0])
	}
	got := texts[1]
	if !strings.Contains(got, "now the second half") || !strings.Contains(got, "row 1.2") {
		t.Errorf("the run his next message opened should carry the row that is next, and it received:\n%s", got)
	}
	if len(a.sent()) != 2 {
		t.Errorf("exactly two runs in all: the stopped one and the one his sentence opened, got %d prompts", len(a.sent()))
	}
}
