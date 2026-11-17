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
