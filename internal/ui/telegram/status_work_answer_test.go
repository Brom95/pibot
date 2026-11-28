// /status names the work as well as the run. A chat whose project holds an open change reads back the change's
// name, how far its tasks have come, and what its goal says - and when the goal is blocked, the reason and
// whose hands the thing it waits on is in, because that is the difference between "the agent is slow" and "the
// agent is waiting on you". A project with nothing open keeps the answer the reader knows today, line for line.
//
// Every new sentence of that answer is the wording table's, and the test that checks them is the same test that
// looks for those sentences written out in the renderer's own source: a sentence living in the renderer is a
// sentence another interface cannot word differently and a reader cannot have translated.
package telegram

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
)

// statusAnswerFor asks the bridge the reader's question and answers the text it sent back.
func statusAnswerFor(t *testing.T, work *stubWork, state string) string {
	t.Helper()
	ft := &fakeTransport{}
	h := &stubAgent{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, h)
	if h.statusLine == nil {
		h.statusLine = &fakeStatusLine{enabled: true, state: state}
	} else {
		h.statusLine.state = state
	}
	b.work = seamWork{ports: work}
	update := telegram.TelegramUpdate{
		UpdateID: 1,
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 7,
			Text: "/status",
		},
	}
	b.handleUpdate(context.Background(), &update)
	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.sentTexts) == 0 {
		t.Fatalf("/status sent nothing to the chat")
	}
	// The bridge answers as Markdown, so a kebab change name and a percentage arrive escaped: the backslashes
	// are the transport's punctuation, and the words the reader reads are what this file pins.
	return strings.ReplaceAll(ft.sentTexts[len(ft.sentTexts)-1], "\\", "")
}

// The shape the spec gives for a project with nothing open stays exactly as it is: "⏳ running · /a/b".
func TestTheStatusAnswerForAProjectWithNothingOpenIsTheShapeTheReaderKnows(t *testing.T) {
	got := statusAnswerFor(t, &stubWork{answer: manager.WorkAnswer{None: true}}, "running")
	if !strings.HasPrefix(got, "⏳ running") {
		t.Errorf("/status no longer begins with the state line the spec names: %q", got)
	}
	if strings.Contains(got, "work") || strings.Contains(got, "Goal") || strings.Contains(got, "tasks") {
		t.Errorf("a project with no open change was answered a sentence about work: %q", got)
	}
	if strings.Contains(got, "\n") {
		t.Errorf("the answer for a quiet project grew a line: %q", got)
	}
}

// 12 closed tasks of 40: the answer carries the name, the figure with its share, and the goal state.
func TestTheStatusAnswerNamesTheChangeItsTasksAndItsGoal(t *testing.T) {
	work := &stubWork{answer: manager.WorkAnswer{Change: manager.WorkChange{
		Name: "agent-works-until-the-change-closes", Closed: 12, Total: 40, Open: 28, Share: 30,
		HasChecklist: true, GoalState: "active", Holder: "01a1bbbb-0000",
	}, HeldHere: true}}
	got := statusAnswerFor(t, work, "running")
	if !strings.HasPrefix(got, "⏳ running") {
		t.Errorf("the state line moved out of the first place: %q", got)
	}
	if !strings.Contains(got, "agent-works-until-the-change-closes") {
		t.Errorf("the answer does not name the change the work stands on: %q", got)
	}
	if !strings.Contains(got, "12") || !strings.Contains(got, "40") || !strings.Contains(got, "30") {
		t.Errorf("the answer does not carry 12 tasks of 40 and their share 30: %q", got)
	}
	if !strings.Contains(strings.ToLower(got), "goal") || !strings.Contains(strings.ToLower(got), "active") {
		t.Errorf("the answer does not say what the goal says: %q", got)
	}
	// The figure says what it counts, in a line that already carries counts of other kinds.
	if !strings.Contains(got, "task") {
		t.Errorf("the figure in %q does not say it counts tasks", got)
	}
}

// A blocked goal is answered with its reason and the hands it names, and with the row that waits.
func TestABlockedGoalIsAnsweredWithItsReasonItsHandsAndTheRowThatWaits(t *testing.T) {
	work := &stubWork{answer: manager.WorkAnswer{Change: manager.WorkChange{
		Name: "waiting-on-an-answer", Closed: 4, Total: 20, Open: 16, Share: 20, HasChecklist: true,
		GoalState: "blocked", GoalReason: "the reader has not answered which port to bind",
		GoalHands: []string{"the reader"}, BlockedOnRow: "9.1", Holder: "01a1cccc-0000",
	}, HeldHere: true}}
	got := statusAnswerFor(t, work, "running")
	for _, want := range []string{"blocked", "which port to bind", "the reader", "9.1"} {
		if !strings.Contains(got, want) {
			t.Errorf("a blocked goal is answered without %q: %q", want, got)
		}
	}
}

// A change held by a session other than this chat's says so, and names the holder: the counts are that
// session's progress, not this chat's.
func TestAChangeHeldByAnotherSessionSaysSoAndNamesTheHolder(t *testing.T) {
	work := &stubWork{answer: manager.WorkAnswer{Change: manager.WorkChange{
		Name: "someone-elses-row", Closed: 5, Total: 10, Share: 50, HasChecklist: true,
		GoalState: "active", Holder: "01a1ffff-9999",
	}, HeldElsewhere: true}}
	got := statusAnswerFor(t, work, "running")
	if !strings.Contains(got, "01a1ffff-9999") {
		t.Errorf("the answer does not name the session the record names as the holder: %q", got)
	}
	if !strings.Contains(strings.ToLower(got), "another session") && !strings.Contains(strings.ToLower(got), "not this chat") {
		t.Errorf("the answer presents another session's change without saying it is held elsewhere: %q", got)
	}
}

// A change with no checklist answers its name and no figure: a share of nothing is not a fact.
func TestTheStatusAnswerForAChangeWithNoChecklistCarriesNoFigure(t *testing.T) {
	work := &stubWork{answer: manager.WorkAnswer{Change: manager.WorkChange{Name: "proposal-only", HasChecklist: false}}}
	got := statusAnswerFor(t, work, "running")
	if !strings.Contains(got, "proposal-only") {
		t.Errorf("the change was not named: %q", got)
	}
	if strings.Contains(got, "0 of 0") || strings.Contains(got, "0/0") || strings.Contains(got, "0%") {
		t.Errorf("a change with no checklist was answered a figure: %q", got)
	}
}

// Several open changes with nothing naming one are answered as several, with their names, and no choice made
// for the reader.
func TestSeveralOpenChangesAreAnsweredAsSeveralWithTheirNames(t *testing.T) {
	work := &stubWork{answer: manager.WorkAnswer{Several: true, Names: []string{"alpha-work", "beta-work"}}}
	got := statusAnswerFor(t, work, "running")
	for _, want := range []string{"alpha-work", "beta-work"} {
		if !strings.Contains(got, want) {
			t.Errorf("the answer about several open changes does not carry %q: %q", want, got)
		}
	}
}

// A planning read that failed is said as a failed read, not as a project with nothing open: the reader tells
// the two apart or is told a quiet project where a damaged one is.
func TestAFailedPlanningReadIsSaidAsAFailedRead(t *testing.T) {
	work := &stubWork{err: fmt.Errorf("tasks.md is not valid UTF-8 at byte 91")}
	got := statusAnswerFor(t, work, "running")
	if !strings.Contains(got, "91") && !strings.Contains(strings.ToLower(got), "could not") {
		t.Errorf("a failed planning read was answered as if the project were quiet: %q", got)
	}
}

// 9.2: every new sentence of that answer is the table's, and none of them sits in the renderer's source.
func TestTheStatusWorkSentencesAreInTheWordingTableAndNotInTheRenderer(t *testing.T) {
	// The codes the work answer is composed from, by their values: a code name is a Go identifier and the
	// point of the row is the wording, so the values are what is pinned here.
	wantCodes := []string{
		"status-work-change-line",
		"status-work-tasks-line",
		"status-work-no-checklist-line",
		"status-goal-line",
		"status-goal-hands-line",
		"status-goal-task-line",
		"status-holder-other-line",
		"status-holder-here-line",
		"status-work-several-line",
		"status-work-unreadable-line",
	}
	table, err := os.ReadFile("wording.go")
	if err != nil {
		t.Fatalf("read the wording table: %v", err)
	}
	text := string(table)
	declared := 0
	for _, code := range wantCodes {
		if !strings.Contains(text, `Code = "`+code+`"`) {
			t.Errorf("the wording table declares no code %q", code)
			continue
		}
		declared++
		// The code has a sentence: the table maps it to a non-empty string.
		sentence, ok := sentenceOfCode(text, code)
		if !ok {
			t.Errorf("code %q has no sentence entry in the table", code)
			continue
		}
		if strings.TrimSpace(sentence) == "" {
			t.Errorf("code %q maps to an empty sentence", code)
		}
	}
	if declared != len(wantCodes) {
		t.Errorf("only %d of %d work sentences have a code in the table", declared, len(wantCodes))
	}

	// And the same sentences are not written out in the place that composes the answer. The sentence bodies
	// are read out of the table, so a body cannot hide in the renderer while the code still exists.
	renderer, err := os.ReadFile("bot.go")
	if err != nil {
		t.Fatalf("read the renderer: %v", err)
	}
	body := sentencesOf(text, wantCodes)
	for _, s := range body {
		seed := strings.TrimSpace(s)
		if seed == "" {
			continue
		}
		// The first four words of a sentence are what would have to be typed by hand in a renderer.
		words := strings.Fields(seed)
		if len(words) > 4 {
			words = words[:4]
		}
		seed = strings.Join(words, " ")
		if strings.Contains(string(renderer), seed) {
			t.Errorf("the renderer writes the wording table's sentence %q in its own source - the answer must be composed by calling Sentence(code)", seed)
		}
	}
}

// sentenceOfCode reads the sentence a code maps to out of the table's own text: the declaration gives the
// constant the code is declared on ("Name Code = "value""), and the sentence table keys by that constant.
func sentenceOfCode(table, code string) (string, bool) {
	decl := `Code = "` + code + `"`
	at := strings.Index(table, decl)
	if at < 0 {
		return "", false
	}
	lineStart := strings.LastIndex(table[:at], "\n")
	name := strings.Fields(table[lineStart:at])[0]
	entry := name + ":"
	at = strings.Index(table, entry)
	if at < 0 {
		return "", false
	}
	rest := table[at+len(entry):]
	start := strings.Index(rest, `"`)
	if start < 0 {
		return "", false
	}
	rest = rest[start+1:]
	end := strings.Index(rest, `"`)
	if end < 0 {
		return "", false
	}
	return rest[:end], true
}

// sentencesOf reads the sentence each code maps to, in order.
func sentencesOf(table string, codes []string) []string {
	out := []string{}
	for _, code := range codes {
		if sentence, ok := sentenceOfCode(table, code); ok {
			out = append(out, sentence)
		}
	}
	return out
}

// TestTheStatusAnswerNamesTheStoreOfTheChangeItReports is the reader's question answered across stores: the
// change the work stands on is named together with the store it lives in, because this project keeps its
// OpenSpec roots in the units under its root.
func TestTheStatusAnswerNamesTheStoreOfTheChangeItReports(t *testing.T) {
	answer := statusAnswerFor(t, &stubWork{answer: manager.WorkAnswer{Change: manager.WorkChange{
		Name: "the-bridge-status-reads-every-openspec-store-of-its-project", Store: "pibot",
		Closed: 2, Total: 5, Share: 40, HasChecklist: true, GoalState: "active",
	}}}, "running")
	if !strings.Contains(answer, "pibot") {
		t.Errorf("the /status answer names the change but not the store it stands in: %q", answer)
	}
}
