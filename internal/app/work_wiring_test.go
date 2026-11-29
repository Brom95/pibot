// The composition root is where the reader of a project's planning state enters the running daemon: the leaf
// package internal/openspec reads the files, the root maps that reading into the shape the centre and the
// bridge answer a chat's work from, and nothing below the root names a planning file. These two tests are what
// that row is measured by: the wired root read over this repository's own planning directory, and the wired
// root over a fixture whose work record names a session that is not the chat's.
package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/manager"
)

// repoRoot is the checkout these tests run in: its planning directory is the one the daemon is asked about,
// which is the same read the running bridge makes for a chat bound to this project.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("working directory: %v", err)
	}
	return filepath.Dir(filepath.Dir(wd)) // internal/app -> internal -> repository root
}

// wiredRootManager raises the root the way the daemon raises it, over a state document that already holds the
// chat: a chat bound to a project and on a session is what a restarted daemon reads back, and it is the shape
// the work answer is keyed by. The document is written before the root is raised so the read goes through the
// same store the running daemon writes.
func wiredRootManager(t *testing.T, chatID int64, projectDir, session string) *manager.Manager {
	t.Helper()
	return wiredRootManagerTwo(t, chatID, projectDir, session, 0, "", "")
}

// wiredRootManagerTwo writes a document for one chat, or for two when the second chat id is given: the second
// is the same project on a different session, which is the pair the holder comparison is measured with.
func wiredRootManagerTwo(t *testing.T, chatID int64, projectDir, session string, heldChatID int64, heldChatDir, heldChatSession string) *manager.Manager {
	t.Helper()
	dir := t.TempDir()
	stateFile := filepath.Join(dir, "pibot-state.json")
	doc := `{"chats":{"` + strconv.FormatInt(chatID, 10) + `":{"dir":` + strconv.Quote(projectDir) + `,"session":` + strconv.Quote(session) + `},"` + strconv.FormatInt(heldChatID, 10) + `":{"dir":` + strconv.Quote(heldChatDir) + `,"session":` + strconv.Quote(heldChatSession) + `}}}`
	if heldChatID == 0 {
		doc = `{"chats":{"` + strconv.FormatInt(chatID, 10) + `":{"dir":` + strconv.Quote(projectDir) + `,"session":` + strconv.Quote(session) + `}}}`
	}
	if err := os.WriteFile(stateFile, []byte(doc), 0o600); err != nil {
		t.Fatalf("write the state document: %v", err)
	}
	cfg := &config.Config{
		TelegramBotToken: "0000000000:TEST-ONLY-VALUE",
		PiCLIPath:        "/bin/false",
		WorkingDir:       dir,
		StateFile:        stateFile,
		MaxSessions:      2,
	}
	_, m, err := raiseInterfaceAndCentre(cfg)
	if err != nil {
		t.Fatalf("the root refused to raise the interface and the centre: %v", err)
	}
	if err := m.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	return m
}

// 8.3 over the wired root: the daemon answers the change this repository's own work stands on, with the counts
// its checklist holds. The counts are counted here by a scan of the file, not by asking the reader back what
// it read, so the wiring is measured against the file and not against itself.
func TestTheWiredRootAnswersThePlanningStateOfItsOwnRepository(t *testing.T) {
	root := repoRoot(t)
	changesDir := filepath.Join(root, "openspec", "changes")
	entries, err := os.ReadDir(changesDir)
	if err != nil {
		t.Fatalf("this repository has no planning directory at %s: %v", changesDir, err)
	}
	// The set this check counts is the set the root reads: every active change directory. A change carrying a
	// proposal and no rows is queued work and the root lists it as open business (machine rule: queued work is a
	// change), so filtering on tasks.md here made the check disagree with the thing it checks and answer one
	// change while the root answered several.
	var openChanges []string
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "archive" || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		openChanges = append(openChanges, e.Name())
	}
	if len(openChanges) == 0 {
		// Nothing to answer, and the answer is not an error: every change of this checkout has been archived,
		// which is how a change ends. A live check that fatals on a normal repository state cries wolf, so it
		// says what it skipped and why, and stays honest about the reading it did not get to do. The wiring
		// over a planning state is still covered by the fixture roots this file builds; this row of the check is
		// about the real repository, and the real repository has to hold a change for that to mean anything.
		t.Skip("this checkout holds no open change with a checklist, so the wired root has no real planning state to answer; the check runs again when the next change is open")
	}

	const chatID int64 = 90001
	chatSession := filepath.Join(root, "2026-11-16T00-00-00-000Z_01a1feed-0000.jsonl")
	m := wiredRootManager(t, chatID, root, chatSession)

	answer, err := m.WorkForChat(chatID)
	if err != nil {
		t.Fatalf("the wired root could not answer the work state: %v", err)
	}
	if answer.None {
		t.Fatalf("the root answered that this project holds no open change, and the checkout holds %v", openChanges)
	}
	if len(openChanges) > 1 {
		// More than one open change in one checkout is a normal state of this repository: the reader keeps a
		// change open while another is worked, and on 2026-11-16 he asked for a third to be opened while the
		// rendering change was still moving. What the root answers then depends on one fact of the work record,
		// and the assertion reads that fact instead of pinning the checkout's contents: a change whose record
		// says the goal is active is the change being carried on, and the root names it; with no active goal
		// recorded anywhere, the honest answer names every change and picks none. The single-change path, with
		// its counts measured against the file, is pinned by the fixture roots this file builds.
		activeGoal := ""
		for _, name := range openChanges {
			body, err := os.ReadFile(filepath.Join(changesDir, name, "work.json"))
			if err != nil {
				continue // no record written for that change yet: it holds no goal
			}
			var rec struct {
				Goal struct {
					State string `json:"state"`
				} `json:"goal"`
			}
			if err := json.Unmarshal(body, &rec); err != nil {
				t.Fatalf("the work record of %s cannot be read by the root's own shape: %v", name, err)
			}
			if rec.Goal.State == "active" {
				if activeGoal != "" {
					t.Fatalf("this checkout records an active goal for both %q and %q: one project carries one active goal", activeGoal, name)
				}
				activeGoal = name
			}
		}
		if activeGoal != "" {
			if answer.Several || answer.Change.Name != activeGoal {
				t.Fatalf("the record says %q is the change being carried on and the root answered %q (several=%v)", activeGoal, answer.Change.Name, answer.Several)
			}
			if answer.Change.GoalState != "active" {
				t.Fatalf("the root picked %q but did not carry its goal state: %+v", activeGoal, answer.Change)
			}
			return
		}
		if !answer.Several {
			t.Fatalf("the checkout holds %v and the root picked one anyway: %+v", openChanges, answer)
		}
		for _, name := range openChanges {
			if !strings.Contains(strings.Join(answer.Names, ","), name) {
				t.Errorf("the root's several answer does not list %q: %v", name, answer.Names)
			}
		}
		if answer.Change.Name != "" {
			t.Errorf("a project holding several open changes was answered one of them as the work it stands on: %q", answer.Change.Name)
		}
		return
	}
	if answer.Change.Name == "" {
		t.Fatalf("the root answered work without naming a change: %+v", answer)
	}
	if !strings.Contains(strings.Join(openChanges, ","), answer.Change.Name) {
		t.Errorf("the root named %q, which is not one of this repository's open changes %v", answer.Change.Name, openChanges)
	}

	// The counts, measured from the file the root's reader was supposed to read.
	body, err := os.ReadFile(filepath.Join(changesDir, answer.Change.Name, "tasks.md"))
	if err != nil {
		t.Fatalf("read the checklist of %s: %v", answer.Change.Name, err)
	}
	total, closed := 0, 0
	for _, line := range strings.Split(string(body), "\n") {
		trimmed := strings.TrimLeft(line, " \t")
		if !strings.HasPrefix(trimmed, "- [") || len(trimmed) < 5 {
			continue
		}
		total++
		// The shape this repository writes a row with: "- [x] 1.1 The row's own words." The marker sits at
		// index 3 of the trimmed line.
		if trimmed[3] != 'x' && trimmed[3] != 'X' {
			continue
		}
		if trimmed[3] == 'x' || trimmed[3] == 'X' {
			closed++
		}
	}
	if total == 0 {
		t.Fatalf("the scan found no rows in %s/tasks.md, which is not the shape this repository writes", answer.Change.Name)
	}
	if answer.Change.Total != total {
		t.Errorf("the root answered %d rows for %s, the file holds %d row lines", answer.Change.Total, answer.Change.Name, total)
	}
	if answer.Change.Closed != closed {
		t.Errorf("the root answered %d closed rows, the file holds %d ticked row lines (share answered %d%%)", answer.Change.Closed, closed, answer.Change.Share)
	}
	if answer.Change.Total > 0 && !answer.Change.HasChecklist {
		t.Errorf("a checklist of %d rows was answered as no checklist", answer.Change.Total)
	}
	if answer.Change.Share != closed*100/total {
		t.Errorf("the share reads %d%% where %d of %d rows closed is %d%%", answer.Change.Share, closed, total, closed*100/total)
	}
}

// 8.3's other half: a work record that names a session other than the one this chat is on is answered as held
// elsewhere, and the holder is named. The same wiring, a fixture, and a chat on a different session.
func TestTheWiredRootAnswersARecordNamingAnotherSessionAsHeldElsewhere(t *testing.T) {
	project := t.TempDir()
	changeDir := filepath.Join(project, "openspec", "changes", "waiting-on-someone-else")
	if err := os.MkdirAll(changeDir, 0o755); err != nil {
		t.Fatalf("the fixture project: %v", err)
	}
	tasks := "# Tasks\n\n- [x] 1.1 First row. Verify: the first thing measured.\n- [ ] 2.1 Second row. Verify: the second thing measured.\n"
	if err := os.WriteFile(filepath.Join(changeDir, "tasks.md"), []byte(tasks), 0o644); err != nil {
		t.Fatalf("write the checklist: %v", err)
	}
	record := `{"goal":{"state":"blocked","reason":"the row waits on an answer about which port to bind","holder":"01a1dead-0001"},"tasks":{"2.1":{"block":{"reason":"the reader has not answered which port to bind","whose":"the reader"}}}}`
	if err := os.WriteFile(filepath.Join(changeDir, "work.json"), []byte(record), 0o644); err != nil {
		t.Fatalf("write the work record: %v", err)
	}

	const chatID int64 = 90002
	otherSession := filepath.Join(project, "2026-11-16T00-00-00-000Z_01a1beef-0002.jsonl")
	// The pair the holder comparison needs: this chat on a session the record does not name, and a second chat
	// on the session it does. Both are in the document the root was raised over, as a real document holds every
	// chat the daemon has ever bound.
	const heldChat int64 = 90003
	holderSession := filepath.Join(project, "2026-11-16T00-00-00-000Z_01a1dead-0001.jsonl")
	m := wiredRootManagerTwo(t, chatID, project, otherSession, heldChat, project, holderSession)

	answer, err := m.WorkForChat(chatID)
	if err != nil {
		t.Fatalf("the wired root could not answer the work state: %v", err)
	}
	if answer.None || answer.Change.Name != "waiting-on-someone-else" {
		t.Fatalf("the fixture change was not answered: none=%v change=%q", answer.None, answer.Change.Name)
	}
	if answer.HeldHere {
		t.Errorf("the record names 01a1dead-0001 as the holder and this chat is on 01a1beef-0002; the answer claims this chat holds it")
	}
	if !answer.HeldElsewhere {
		t.Errorf("a change held by another session was not answered as held elsewhere: %+v", answer)
	}
	if answer.Change.Holder != "01a1dead-0001" {
		t.Errorf("the answer does not name the holder the record names: %q", answer.Change.Holder)
	}
	if answer.Change.GoalState != "blocked" {
		t.Errorf("the record says the goal is blocked and the answer says %q", answer.Change.GoalState)
	}
	if !strings.Contains(answer.Change.GoalReason, "which port to bind") {
		t.Errorf("the blocked reason the record wrote is missing from the answer: %q", answer.Change.GoalReason)
	}
	if len(answer.Change.GoalHands) == 0 || answer.Change.GoalHands[0] != "the reader" {
		t.Errorf("the answer does not say whose hands the thing it waits on is in: %v", answer.Change.GoalHands)
	}
	if answer.Change.BlockedOnRow != "2.1" {
		t.Errorf("the answer does not carry the row the record says waits: %q", answer.Change.BlockedOnRow)
	}
	if answer.Change.Closed != 1 || answer.Change.Total != 2 {
		t.Errorf("the fixture's counts came back %d of %d, want 1 of 2", answer.Change.Closed, answer.Change.Total)
	}
	if answer.Change.Share != 50 {
		t.Errorf("the share came back %d%%, want 50 (1 of 2)", answer.Change.Share)
	}
	// And the same fixture read by the second chat, on the session the record names, is answered as this
	// chat's own work: the comparison is between the record and this chat's session, and nothing else.
	// The same project read by a chat whose session is the one the record names.
	const otherChat int64 = 90003
	held, err := m.WorkForChat(otherChat)
	if err != nil {
		t.Fatalf("the second chat's work state: %v", err)
	}
	if !held.HeldHere || held.HeldElsewhere {
		t.Errorf("the chat whose session the record names was answered as not holding the change: %+v", held)
	}
	if got := strconv.Itoa(held.Change.Closed); got != "1" {
		t.Errorf("the second chat's counts came back %s of %d", got, held.Change.Total)
	}
}
