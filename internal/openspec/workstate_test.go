// The reading a project's planning state gets when a reader asks what its work stands on: the open changes,
// each one's row counts and share, the state of its goal, and the row that is next. The fixture tree is the
// shape this repository's own changes have - a checklist whose Verify lines wrap, a record written beside it by
// the extension, and one change that has no record at all.
package openspec_test

import (
	"os"
	"path/filepath"
	"testing"

	openspec "github.com/brom/pibot/internal/openspec"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	changes := filepath.Join(root, "openspec", "changes")

	// A change with every row closed: the counts say so, and nothing is next.
	write(t, filepath.Join(changes, "done-change", "tasks.md"), `# Tasks

## 1. A group

- [x] 1.1 A closed row
  - Verify: the closed row's own measurement.
  Measured 2026-11-15: 4 of 4.
- [x] 1.2 Another closed row
  - Verify: a test that ran.
`)

	// A change whose Verify line wraps over three lines, with a record beside it naming a blocked row and an
	// active goal held by a session.
	write(t, filepath.Join(changes, "open-change", "tasks.md"), `# Tasks

## 1. A group

- [x] 1.1 A closed row
  - Verify: the closed row's own measurement.
- [ ] 1.2 An open row with a wrapped criterion
  - Verify: the fixture names the row and
    the count it must print,
    and prints nothing else.
- [ ] 1.3 Another open row
  - Verify: a test that cannot pass without the work.

## 2. Another group

- [ ] 2.1 A row that waits on the transport
  - Verify: the transport answers, and the answer is quoted.
`)
	write(t, filepath.Join(changes, "open-change", "work.json"), `{"goal":{"state":"active","reason":"the reader asked for the loop","at":"2026-11-15","holder":"session-7"},"tasks":{"1.3":{"files":["internal/openspec/workstate.go"],"notes":["the parser stops at a blank line"]},"2.1":{"block":{"reason":"the transport is not merged","whose":"another change"}}}}`)

	// A change with open rows and no record at all: the checklist answers alone, and the goal is not invented.
	write(t, filepath.Join(changes, "recordless-change", "tasks.md"), `# Tasks

- [ ] 1.1 A row with no record beside it
  - Verify: a test named in the row itself.
`)

	// An archived change is not open work, and a directory with no checklist is not a change either.
	write(t, filepath.Join(changes, "archive", "2026-11-01-old-change", "tasks.md"), `# Tasks

- [ ] 1.1 A row left open in an archived change
  - Verify: nothing, because this change is archived.
`)
	write(t, filepath.Join(changes, "proposal-only-change", "proposal.md"), `# Proposal

Why: nothing but a proposal.
`)
	return root
}

func TestOpenChangesAreTheOnesUnderChangesExcludingArchive(t *testing.T) {
	got, err := openspec.ReadProject(fixture(t))
	if err != nil {
		t.Fatalf("ReadProject: %v", err)
	}
	names := map[string]bool{}
	for _, c := range got.Changes {
		names[c.Name] = true
	}
	// A change that holds a proposal and no checklist is open work the reader is told about: the standing
	// requirement in openspec/specs/message-footer-statusline/spec.md says such a change "contributes only its
	// name", and row 1.1 of the-status-line-names-a-change-that-holds-no-checklist is the reading living up to
	// it. An archived change is not open work.
	for _, want := range []string{"done-change", "open-change", "recordless-change", "proposal-only-change"} {
		if !names[want] {
			t.Errorf("change %q is missing from the open changes: %v", want, names)
		}
	}
	for _, never := range []string{"2026-11-01-old-change", "archive"} {
		if names[never] {
			t.Errorf("%q is not open work and must not be answered as if it were: %v", never, names)
		}
	}
}

func TestCountsAndShareComeFromTheChecklistItself(t *testing.T) {
	got, err := openspec.ReadProject(fixture(t))
	if err != nil {
		t.Fatalf("ReadProject: %v", err)
	}
	byName := map[string]openspec.Change{}
	for _, c := range got.Changes {
		byName[c.Name] = c
	}
	open := byName["open-change"]
	if open.Total != 4 || open.Closed != 1 || open.Open != 3 {
		t.Errorf("open-change counts: want 1 closed of 4, got %d closed, %d open, %d total", open.Closed, open.Open, open.Total)
	}
	if open.Share != 25 {
		t.Errorf("open-change share: want 25, got %d", open.Share)
	}
	done := byName["done-change"]
	if done.Total != 2 || done.Closed != 2 || done.Open != 0 || done.Share != 100 {
		t.Errorf("done-change counts: want 2 of 2 closed at 100, got %+v", done)
	}
	if _, hasNext := done.NextOpenRow(); hasNext {
		t.Errorf("a change with every row closed has no next open row to hand")
	}
	// A change of no rows at all answers 0 of 0, and no share invented out of a division by nothing.
	empty := openspec.Change{Name: "empty", Total: 0}
	if _, hasNext := empty.NextOpenRow(); hasNext {
		t.Errorf("an empty change has no next row")
	}
}

func TestNextOpenRowIsTheFirstOpenRowInTheFilesOrderAndCarriesItsOwnVerifyLine(t *testing.T) {
	got, err := openspec.ReadProject(fixture(t))
	if err != nil {
		t.Fatalf("ReadProject: %v", err)
	}
	var open openspec.Change
	for _, c := range got.Changes {
		if c.Name == "open-change" {
			open = c
		}
	}
	row, found := open.NextOpenRow()
	if !found {
		t.Fatalf("open-change holds open rows and answers none")
	}
	if row.ID != "1.2" {
		t.Errorf("next open row: want 1.2, got %q", row.ID)
	}
	if row.Title != "1.2 An open row with a wrapped criterion" {
		t.Errorf("next open row title: %q", row.Title)
	}
	// The criterion wraps over three lines in the file and arrives as one sentence: a reader who is told to
	// measure a thing cannot be handed half of it.
	want := "the fixture names the row and the count it must print, and prints nothing else."
	if row.Verify != want {
		t.Errorf("wrapped Verify line:\n want %q\n got  %q", want, row.Verify)
	}
}

func TestGoalStateAndHolderComeFromTheRecordAndNothingIsInventedForAChangeThatHasNone(t *testing.T) {
	got, err := openspec.ReadProject(fixture(t))
	if err != nil {
		t.Fatalf("ReadProject: %v", err)
	}
	byName := map[string]openspec.Change{}
	for _, c := range got.Changes {
		byName[c.Name] = c
	}
	open := byName["open-change"]
	if open.Goal.State != "active" {
		t.Errorf("goal state: want active, got %q", open.Goal.State)
	}
	if open.Goal.Reason != "the reader asked for the loop" {
		t.Errorf("goal reason: %q", open.Goal.Reason)
	}
	if open.Goal.Holder != "session-7" {
		t.Errorf("goal holder: %q", open.Goal.Holder)
	}
	if open.BlockedRows()["2.1"].Reason != "the transport is not merged" || open.BlockedRows()["2.1"].Whose != "another change" {
		t.Errorf("a row declared blocked must arrive with its reason and whose hands it is in: %+v", open.BlockedRows())
	}
	recordless := byName["recordless-change"]
	if recordless.Goal.State != "" {
		t.Errorf("a change with no record has no goal state, and none is invented: %q", recordless.Goal.State)
	}
	if len(recordless.BlockedRows()) != 0 {
		t.Errorf("a change with no record has no blocked rows: %+v", recordless.BlockedRows())
	}
	if recordless.Total != 1 || recordless.Closed != 0 {
		t.Errorf("recordless-change counts: %+v", recordless)
	}
}

// The record is written by the extension, so a broken one is a thing the reader has to be told about rather
// than a thing answered with an empty state that looks like a state.
func TestARecordThatIsNotReadSaysSoInsteadOfAnsweringAsIfItWereEmpty(t *testing.T) {
	root := fixture(t)
	write(t, filepath.Join(root, "openspec", "changes", "open-change", "work.json"), `{"goal": `)
	got, err := openspec.ReadProject(root)
	if err != nil {
		t.Fatalf("ReadProject: %v", err)
	}
	var open openspec.Change
	for _, c := range got.Changes {
		if c.Name == "open-change" {
			open = c
		}
	}
	if open.RecordError == "" {
		t.Fatalf("a record that is not JSON is reported, not read as no record: %+v", open)
	}
	if open.Total != 4 {
		t.Errorf("a broken record does not unmake the checklist: %+v", open)
	}
}

// A project with no OpenSpec root is an answer, not an error: the reader's status line is drawn in every chat,
// and a chat whose project holds no planning state must still be drawn.
func TestAProjectWithNoPlanningStateAnswersWithNoChanges(t *testing.T) {
	root := t.TempDir()
	got, err := openspec.ReadProject(root)
	if err != nil {
		t.Fatalf("ReadProject over a project with no openspec directory: %v", err)
	}
	if len(got.Changes) != 0 {
		t.Errorf("want no changes, got %+v", got.Changes)
	}
}

// Row 1.1 of work-resumes-on-the-readers-word: the record beside the checklist says which hand set a goal state and
// when it was set, and a state that was cleared leaves its trail. The hand is not decoration: the reader's next
// message clears a state the agent set and leaves his own pause alone, so a record that cannot say which hand
// acted cannot be obeyed. The moment is not decoration either: a goal that has stood for hours is reported
// differently from one set a minute ago, and an age can only be read from a stamp that carries the time.
func TestAGoalStateCarriesTheHandThatSetIt(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "openspec", "changes", "alpha-change")
	write(t, filepath.Join(dir, "tasks.md"), `# Tasks

## 1. A group

- [ ] 1.1 An open row
  - Verify: a test that ran.
`)
	write(t, filepath.Join(dir, "work.json"), `{
  "goal": {
    "state": "blocked",
    "reason": "the transport is not merged",
    "at": "2026-11-17",
    "set_at": "2026-11-17T06:12:34Z",
    "set_by": "agent",
    "holder": "session-7",
    "history": [
      {
        "state": "paused",
        "reason": "the reader asked to stop",
        "at": "2026-11-16",
        "set_at": "2026-11-16T19:02:00Z",
        "set_by": "reader",
        "holder": "session-7"
      }
    ]
  },
  "tasks": {}
}`)
	// A record written before this change: a goal with no hand, no moment and no trail. Reading it must answer with
	// empty fields rather than inventing a hand or a time.
	write(t, filepath.Join(root, "openspec", "changes", "beta-change", "tasks.md"), `# Tasks

## 1. A group

- [ ] 1.1 An open row
  - Verify: a test that ran.
`)
	write(t, filepath.Join(root, "openspec", "changes", "beta-change", "work.json"), `{"goal":{"state":"active","reason":"working it","at":"2026-11-16","holder":"session-9"},"tasks":{}}`)

	got, err := openspec.ReadProject(root)
	if err != nil {
		t.Fatalf("ReadProject: %v", err)
	}
	byName := map[string]openspec.Change{}
	for _, c := range got.Changes {
		byName[c.Name] = c
	}
	alpha := byName["alpha-change"]
	if alpha.Goal.State != "blocked" {
		t.Fatalf("the goal state still arrives: %+v", alpha.Goal)
	}
	if alpha.Goal.SetBy != "agent" {
		t.Errorf("the hand that set the state: want agent, got %q", alpha.Goal.SetBy)
	}
	if alpha.Goal.SetAt != "2026-11-17T06:12:34Z" {
		t.Errorf("the moment the state was set: want 2026-11-17T06:12:34Z, got %q", alpha.Goal.SetAt)
	}
	trail := alpha.GoalTrail
	if len(trail) != 1 {
		t.Fatalf("the cleared state leaves one trail entry, got %d: %+v", len(trail), trail)
	}
	if trail[0].State != "paused" || trail[0].Reason != "the reader asked to stop" {
		t.Errorf("the trail names the state that was cleared with its reason: %+v", trail[0])
	}
	if trail[0].SetBy != "reader" || trail[0].SetAt != "2026-11-16T19:02:00Z" {
		t.Errorf("the trail names the hand and the moment of the cleared state: %+v", trail[0])
	}
	beta := byName["beta-change"]
	if beta.Goal.SetBy != "" || beta.Goal.SetAt != "" || len(beta.GoalTrail) != 0 {
		t.Errorf("a record written before the hand existed is read with empty fields, not invented ones: %+v trail=%+v", beta.Goal, beta.GoalTrail)
	}
}

// TestAGoalInterruptedNamesTheRowItLeftOpen is the Go half of row 7.1 of work-resumes-on-the-readers-word: the
// state an agent sets when he stops working in order to answer the reader in prose is a state the machine holds,
// and the row he left open travels in the record beside it. The Go reader sees both without new plumbing, because
// the reader's status line and the work answer are one field away from naming them (rows 4.1 and 7.4 of the same
// change), and a record the Go side cannot read is a state the reader is never told about.
func TestAGoalInterruptedNamesTheRowItLeftOpen(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "openspec", "changes", "alpha-change")
	write(t, filepath.Join(dir, "tasks.md"), `# Tasks

## 1. A group

- [x] 1.1 A closed row
  - Verify: a test that ran.
- [ ] 2.1 The row the agent stopped on
  - Verify: the reader's answer arrives.
`)
	write(t, filepath.Join(dir, "work.json"), `{"goal":{"state":"interrupted","reason":"the answer I owe the reader needs his choice","at":"2026-11-17","set_at":"2026-11-17T10:00:00Z","set_by":"agent","left_row":"2.1","holder":"session-7"},"tasks":{}}`)

	got, err := openspec.ReadProject(root)
	if err != nil {
		t.Fatalf("ReadProject: %v", err)
	}
	var alpha openspec.Change
	for _, c := range got.Changes {
		if c.Name == "alpha-change" {
			alpha = c
		}
	}
	if alpha.Name == "" {
		t.Fatalf("the change was not read at all: %+v", got.Changes)
	}
	if alpha.Goal.State != "interrupted" {
		t.Errorf("an interruption is a state the machine holds, got %q", alpha.Goal.State)
	}
	if alpha.Goal.Reason != "the answer I owe the reader needs his choice" {
		t.Errorf("the reason the agent named is read: %q", alpha.Goal.Reason)
	}
	if alpha.Goal.SetBy != "agent" {
		t.Errorf("the hand that interrupted itself is read: %q", alpha.Goal.SetBy)
	}
	if alpha.Goal.LeftRow != "2.1" {
		t.Errorf("the row the interruption left open travels in the record: %+v", alpha.Goal)
	}
	if row, ok := alpha.NextOpenRow(); !ok || row.ID != "2.1" {
		t.Errorf("and the same row is the one the checklist still holds open: %+v ok=%v", row, ok)
	}
}

// TestTheHeldChangeSurvivesTheDeathOfItsHost is the durable half of row 5.2 of work-resumes-on-the-readers-word.
// The extension remembers which change its session is working on, and a host process that dies takes that memory
// with it; what the next process rebuilds the work from is the record on disk. So the reader must answer, with no
// memory of its own, the holder the dead session left behind, the goal the record holds active with the hand and the
// moment that set it, and the row the checklist still holds open. If any of that lived in memory, the work would
// stop at the death and no restart would bring it back.
func TestTheHeldChangeSurvivesTheDeathOfItsHost(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "openspec", "changes", "held-change")
	write(t, filepath.Join(dir, "tasks.md"), `# Tasks

## 1. A group

- [x] 1.1 A closed row
  - Verify: a test that ran.
- [ ] 1.2 The row the work stands on
  - Verify: the further turn arrives.
`)
	write(t, filepath.Join(dir, "work.json"), `{"goal":{"state":"active","reason":"the reader asked for the loop","at":"2026-11-17","set_at":"2026-11-17T09:00:00Z","set_by":"agent","holder":"a-session-whose-host-died"},"tasks":{"1.2":{"files":["internal/manager/manager.go"]}}}`)

	// The first process reads it, then is gone. Nothing is carried between the two reads: each call opens the
	// directory again and answers from the bytes it finds.
	first, err := openspec.ReadProject(root)
	if err != nil {
		t.Fatalf("the first read: %v", err)
	}
	second, err := openspec.ReadProject(root)
	if err != nil {
		t.Fatalf("the read after the process died: %v", err)
	}
	if len(second.Changes) != 1 || second.Changes[0].Name != "held-change" {
		t.Fatalf("the change is still open after the host died: %+v", second.Changes)
	}
	got := second.Changes[0]
	if got.Goal.Holder != "a-session-whose-host-died" {
		t.Errorf("the holder the dead session left is still named: %+v", got.Goal)
	}
	if got.Goal.State != "active" || got.Goal.Reason != "the reader asked for the loop" {
		t.Errorf("the goal the record holds active is read with its reason: %+v", got.Goal)
	}
	if got.Goal.SetBy != "agent" || got.Goal.SetAt != "2026-11-17T09:00:00Z" {
		t.Errorf("and with the hand and the moment that set it: %+v", got.Goal)
	}
	if row, ok := got.NextOpenRow(); !ok || row.ID != "1.2" {
		t.Errorf("the row the work stands on comes out of the checklist: %+v ok=%v", row, ok)
	}
	// The two reads answer the same thing, which is the point: the reader keeps nothing between them, so the second
	// answer is rebuilt from the file and not remembered from before the death.
	if got.Goal != first.Changes[0].Goal {
		t.Errorf("the answer after the death is the answer before it, rebuilt from the file: %+v against %+v", got.Goal, first.Changes[0].Goal)
	}
}
