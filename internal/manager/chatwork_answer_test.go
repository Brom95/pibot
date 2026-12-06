// The centre answers, for one chat, what the project that chat is bound to says about the change its work
// stands on: the change's name, how far its task rows have come, what its goal says, and whether the session
// this chat is on is the one holding the change. The reading of the planning directory is a port the wiring
// fills - these tests hand a fake reader, because the point of the row is the answer the centre gives over a
// reader, not the reader itself (which internal/openspec tests on its own).
//
// What the centre refuses to do is part of the answer too: it does not choose between two open changes when
// nothing names one, it does not describe a change held by a session other than this chat's as this chat's
// work, and it invents no sentence at all for a project that holds no open change. The figures are read when
// the question is asked: a row closed since the last ask has to show in the next status line, and a cached
// figure would be a figure the reader was told twice.
package manager

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// fakeWorkSource is a planning reader whose answers a test writes down, and whose calls it counts.
type fakeWorkSource struct {
	byDir   map[string][]WorkChange
	err     error
	asked   []string
	calls   int
	mutator func(ask int) // lets a test change what the next ask sees
}

func (f *fakeWorkSource) OpenWork(dir string) ([]WorkChange, error) {
	f.calls++
	f.asked = append(f.asked, dir)
	if f.mutator != nil {
		f.mutator(f.calls)
	}
	if f.err != nil {
		return nil, f.err
	}
	return f.byDir[dir], nil
}

// workTestCentre raises a centre over a Manager that holds a chat bound to a project and on a session of its
// own, and hands it the fake reader. This is the shape the composition root raises the centre in
// (NewCentreFor), minus the run record: the work ask reads the bindings the centre already shares with the
// Manager it was raised over.
func workTestCentre(t *testing.T, chatID int64, dir string, session string, src WorkSource) *Centre {
	t.Helper()
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(t.TempDir() + "/pibot-state.json")
	m.SetDetailStore(mustDetailStore(t))
	if err := m.SetRegistered(chatID, dir); err != nil {
		t.Fatalf("SetRegistered: %v", err)
	}
	if session != "" {
		m.bindings.Ensure(chatID).BindSession(session)
	}
	if src != nil {
		m.SetWorkSource(src)
	}
	return NewCentreFor(m, nil)
}

func TestTheCentreAnswersTheChangeTheChatWorkStandsOn(t *testing.T) {
	const (
		chatID  int64  = 7001
		dir     string = "/srv/app"
		session        = "/srv/app/2026-11-16T09-00-00-000Z_01a1bbbb-0000.jsonl"
	)
	src := &fakeWorkSource{byDir: map[string][]WorkChange{dir: {{
		Name: "agent-works-until-the-change-closes", Closed: 12, Open: 28, Total: 40, Share: 30,
		HasChecklist: true, GoalState: "active", Holder: "01a1bbbb-0000",
	}}}}
	centre := workTestCentre(t, chatID, dir, session, src)
	got, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err != nil {
		t.Fatalf("ChatWork refused: %v", err)
	}
	if got.None {
		t.Fatalf("the project holds an open change and the centre answered that there is none")
	}
	if got.Several {
		t.Errorf("the project holds one open change and the centre answered that it holds several")
	}
	if got.Change.Name != "agent-works-until-the-change-closes" {
		t.Errorf("the answer names %q as the change the work stands on", got.Change.Name)
	}
	if got.Change.Closed != 12 || got.Change.Total != 40 || got.Change.Share != 30 {
		t.Errorf("the answer carries %d closed of %d (%d%%), the checklist says 12 of 40 (30%%)", got.Change.Closed, got.Change.Total, got.Change.Share)
	}
	if !got.HeldHere {
		t.Errorf("the change's record names the session this chat is on as the one holding it, and the centre did not answer that this chat holds it (holder %q, chat session %q)", got.Change.Holder, session)
	}
	if src.calls == 0 {
		t.Errorf("the centre answered without asking the planning reader anything")
	}
	if len(src.asked) == 1 && src.asked[0] != dir {
		t.Errorf("the centre asked the reader about %q; this chat is bound to %q", src.asked[0], dir)
	}
}

// Two open changes and nothing that names which one the work stands on: the centre says there are two, and
// does not pick. A chosen-by-guess change in a status line is a claim about work that is not happening.
func TestTwoOpenChangesWithNothingNamingOneAreAnsweredAsTwo(t *testing.T) {
	const (
		chatID  int64  = 7002
		dir     string = "/srv/app"
		session        = "/srv/app/2026-11-16T09-00-00-000Z_01a1cccc-0000.jsonl"
	)
	src := &fakeWorkSource{byDir: map[string][]WorkChange{dir: {
		{Name: "alpha-work", Closed: 1, Total: 4, Share: 25, HasChecklist: true},
		{Name: "beta-work", Closed: 3, Total: 9, Share: 33, HasChecklist: true},
	}}}
	centre := workTestCentre(t, chatID, dir, session, src)
	got, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err != nil {
		t.Fatalf("ChatWork refused: %v", err)
	}
	if !got.Several {
		t.Errorf("the project holds two open changes with no goal naming either; the answer picked %q", got.Change.Name)
	}
	if got.Change.Name != "" {
		t.Errorf("the answer chose %q out of two open changes that nothing distinguishes", got.Change.Name)
	}
	joined := strings.Join(got.Names, ",")
	for _, name := range []string{"alpha-work", "beta-work"} {
		if !strings.Contains(joined, name) {
			t.Errorf("the answer about two open changes does not carry %q: %q", name, joined)
		}
	}
}

// The goal of a change names which change the work stands on even when the project holds several.
func TestTheActiveGoalOfOneChangePutsItForwardFromAmongSeveral(t *testing.T) {
	const (
		chatID  int64  = 7003
		dir     string = "/srv/app"
		session        = "/srv/app/2026-11-16T09-00-00-000Z_01a1dddd-0000.jsonl"
	)
	src := &fakeWorkSource{byDir: map[string][]WorkChange{dir: {
		{Name: "alpha-work", Closed: 1, Total: 4, Share: 25, HasChecklist: true},
		{Name: "beta-work", Closed: 3, Total: 9, Share: 33, HasChecklist: true, GoalState: "active", Holder: "01a1dddd-0000"},
	}}}
	centre := workTestCentre(t, chatID, dir, session, src)
	got, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err != nil {
		t.Fatalf("ChatWork refused: %v", err)
	}
	if got.Several {
		t.Errorf("one change carries the active goal and the centre still answered that nothing names one: %v", got.Names)
	}
	if got.Change.Name != "beta-work" {
		t.Errorf("the change with the active goal is beta-work; the answer names %q", got.Change.Name)
	}
}

// A change held by another session is that session's work, not this chat's: the centre answers who holds it
// instead of presenting its counts as this chat's progress.
func TestAChangeHeldByAnotherSessionIsAnsweredAsHeldElsewhere(t *testing.T) {
	const (
		chatID  int64  = 7004
		dir     string = "/srv/app"
		session        = "/srv/app/2026-11-16T09-00-00-000Z_01a1eeee-0000.jsonl"
	)
	src := &fakeWorkSource{byDir: map[string][]WorkChange{dir: {{
		Name: "gamma-work", Closed: 5, Total: 10, Share: 50, HasChecklist: true,
		GoalState: "active", GoalReason: "waits on the reader's answer about the port", GoalHands: []string{"the reader"},
		Holder: "01a1ffff-9999", HolderKind: "session",
	}}}}
	centre := workTestCentre(t, chatID, dir, session, src)
	got, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err != nil {
		t.Fatalf("ChatWork refused: %v", err)
	}
	if got.HeldHere {
		t.Errorf("the record names another session as the holder and the centre answered that this chat holds it")
	}
	if !got.HeldElsewhere {
		t.Errorf("the change is held by %q and this chat is on %q; the answer does not say it is held elsewhere", got.Change.Holder, session)
	}
	if got.Change.Holder != "01a1ffff-9999" {
		t.Errorf("the answer does not carry the holder the record names: %q", got.Change.Holder)
	}
	if got.Change.GoalReason == "" || len(got.Change.GoalHands) == 0 {
		t.Errorf("a blocked or held change is answered without its reason or whose hands the thing it waits on is in: reason %q, hands %v", got.Change.GoalReason, got.Change.GoalHands)
	}
}

// A project that holds no open change gets no sentence: neither element appears, and no figure is invented for
// a checklist that does not exist.
func TestAProjectWithNoOpenChangeAnswersNothing(t *testing.T) {
	const (
		chatID  int64  = 7005
		dir     string = "/srv/quiet"
		session        = "/srv/quiet/2026-11-16T09-00-00-000Z_01a1aaaa-0000.jsonl"
	)
	src := &fakeWorkSource{byDir: map[string][]WorkChange{dir: nil}}
	centre := workTestCentre(t, chatID, dir, session, src)
	got, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err != nil {
		t.Fatalf("a project with no open change must not be an error: %v", err)
	}
	if !got.None {
		t.Errorf("the project holds no open change; the answer carries change %q and %d of %d rows", got.Change.Name, got.Change.Closed, got.Change.Total)
	}
	if got.Change.Name != "" || got.Several {
		t.Errorf("the answer invented a change: %q, several=%v", got.Change.Name, got.Several)
	}
}

// A chat bound to no project is the same kind of nothing: the centre does not ask a reader about an empty path,
// and it does not answer a change for it.
func TestAChatBoundToNoProjectAnswersNothingAndAsksNothing(t *testing.T) {
	const chatID int64 = 7006
	src := &fakeWorkSource{byDir: map[string][]WorkChange{}}
	centre := workTestCentre(t, chatID, "", "/srv/x/2026-11-16T09-00-00-000Z_01a1bbbb-0000.jsonl", src)
	got, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err != nil {
		t.Fatalf("ChatWork refused: %v", err)
	}
	if !got.None {
		t.Errorf("a chat with no project was answered a change: %q", got.Change.Name)
	}
	if src.calls != 0 {
		t.Errorf("the centre asked the planning reader %d times for a chat with no bound project: %v", src.calls, src.asked)
	}
}

// 8.2: the figures are read when the question is asked. A row closed between two asks moves the numbers in the
// second answer, and the answer of the first ask is not reused for the second.
func TestTheWorkFiguresAreReadAgainForEveryAskRatherThanRemembered(t *testing.T) {
	const (
		chatID  int64  = 7007
		dir     string = "/srv/moving"
		session        = "/srv/moving/2026-11-16T09-00-00-000Z_01a1gggg-0000.jsonl"
	)
	src := &fakeWorkSource{byDir: map[string][]WorkChange{dir: {{Name: "moving-work", Closed: 12, Total: 40, Share: 30, HasChecklist: true}}}}
	// The second ask sees what a run did to the checklist between the two asks: one row more closed.
	src.mutator = func(ask int) {
		if ask == 2 {
			src.byDir[dir] = []WorkChange{{Name: "moving-work", Closed: 13, Total: 40, Share: 33, HasChecklist: true}}
		}
	}
	centre := workTestCentre(t, chatID, dir, session, src)
	first, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err != nil {
		t.Fatalf("the first ChatWork refused: %v", err)
	}
	second, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err != nil {
		t.Fatalf("the second ChatWork refused: %v", err)
	}
	if first.Change.Closed != 12 {
		t.Errorf("the first ask answered %d closed rows, the reader's checklist said 12", first.Change.Closed)
	}
	if second.Change.Closed != 13 {
		t.Errorf("the second ask answered %d closed rows; a row closed between the asks and the answer stayed at the old figure: %d", second.Change.Closed, first.Change.Closed)
	}
	// The first answer's own numbers are nowhere in the second one: a figure kept from an earlier ask is a
	// figure the reader was told twice, and the only way to know nothing was kept is to look for the old number
	// in the new answer.
	figures := fmt.Sprintf("closed=%d total=%d share=%d open=%d", second.Change.Closed, second.Change.Total, second.Change.Share, second.Change.Open)
	for _, old := range []string{
		fmt.Sprintf("=%d", first.Change.Closed),
		fmt.Sprintf("=%d", first.Change.Share),
	} {
		if strings.Contains(figures, old) {
			t.Errorf("the second answer still carries a number from the first one (%q): %s", old, figures)
		}
	}
	if src.calls != 2 {
		t.Errorf("the centre asked the planning reader %d times over two asks; an answer read from a cache is a figure the reader was told twice", src.calls)
	}
}

// A change whose record says the goal is blocked answers with the reason and whose hands the thing it waits on
// is in, because that is the difference between "the agent is slow" and "the agent is waiting on you".
func TestABlockedGoalIsAnsweredWithItsReasonAndTheHandsItWaitsOn(t *testing.T) {
	const (
		chatID  int64  = 7008
		dir     string = "/srv/blocked"
		session        = "/srv/blocked/2026-11-16T09-00-00-000Z_01a1hhhh-0000.jsonl"
	)
	src := &fakeWorkSource{byDir: map[string][]WorkChange{dir: {{
		Name: "waiting-work", Closed: 4, Total: 20, Share: 20, HasChecklist: true,
		GoalState: "blocked", GoalReason: "the reader has not answered which port to bind",
		GoalHands: []string{"the reader"}, BlockedOnRow: "9.1",
	}}}}
	centre := workTestCentre(t, chatID, dir, session, src)
	got, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err != nil {
		t.Fatalf("ChatWork refused: %v", err)
	}
	if got.Change.GoalState != "blocked" {
		t.Errorf("the goal state came back %q", got.Change.GoalState)
	}
	if !strings.Contains(got.Change.GoalReason, "which port to bind") {
		t.Errorf("the blocked answer dropped the reason: %q", got.Change.GoalReason)
	}
	if len(got.Change.GoalHands) != 1 || got.Change.GoalHands[0] != "the reader" {
		t.Errorf("the blocked answer does not say whose hands the thing it waits on is in: %v", got.Change.GoalHands)
	}
	if got.Change.BlockedOnRow != "9.1" {
		t.Errorf("the blocked answer does not carry the row it waits on: %q", got.Change.BlockedOnRow)
	}
}

// A checklist that is missing or empty answers the name of the change and no share at all: a zero over a zero
// is not 0% of something the reader can act on.
func TestAChangeWithNoChecklistAnswersItsNameAndNoShare(t *testing.T) {
	const (
		chatID  int64  = 7009
		dir     string = "/srv/nochecklist"
		session        = "/srv/nochecklist/2026-11-16T09-00-00-000Z_01a1iiii-0000.jsonl"
	)
	src := &fakeWorkSource{byDir: map[string][]WorkChange{dir: {{Name: "proposal-only-work", HasChecklist: false, Holder: "01a1iiii-0000"}}}}
	centre := workTestCentre(t, chatID, dir, session, src)
	got, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err != nil {
		t.Fatalf("ChatWork refused: %v", err)
	}
	if got.None || got.Change.Name != "proposal-only-work" {
		t.Fatalf("the change was not answered: none=%v name=%q", got.None, got.Change.Name)
	}
	if got.Change.HasChecklist || got.Change.Total != 0 {
		t.Errorf("a change with no checklist was answered a share of its rows: checklist=%v total=%d", got.Change.HasChecklist, got.Change.Total)
	}
}

// The reader the wiring never handed is a refusal with a reason in it, not a silent empty line: a status line
// that lost its change element should be diagnosable from the log.
func TestACentreWithNoPlanningReaderRefusesRatherThanAnsweringNothing(t *testing.T) {
	const (
		chatID  int64  = 7010
		dir     string = "/srv/unwired"
		session        = "/srv/unwired/2026-11-16T09-00-00-000Z_01a1jjjj-0000.jsonl"
	)
	centre := workTestCentre(t, chatID, dir, session, nil)
	_, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err == nil {
		t.Fatalf("a centre with no planning reader answered a work state anyway")
	}
	if !strings.Contains(err.Error(), "work source") {
		t.Errorf("the refusal does not say what is missing: %v", err)
	}
}

// The reader's own failure is carried up in its words, never smoothed into "no open change": a status line that
// shows nothing because the planning directory could not be read is a different fact from a quiet project.
func TestAPlanningReaderThatFailsIsAnsweredAsTheReaderFailureItIs(t *testing.T) {
	const (
		chatID  int64  = 7011
		dir     string = "/srv/broken"
		session        = "/srv/broken/2026-11-16T09-00-00-000Z_01a1kkkk-0000.jsonl"
	)
	src := &fakeWorkSource{err: errors.New("tasks.md is not valid UTF-8 at byte 91")}
	centre := workTestCentre(t, chatID, dir, session, src)
	got, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err == nil {
		t.Fatalf("a failing reader was answered as if the project were quiet: %+v", got)
	}
	if !strings.Contains(err.Error(), "not valid UTF-8") {
		t.Errorf("the reader's own words are missing from the refusal: %v", err)
	}
	if !got.None {
		t.Errorf("a failed read was answered as if it had found a change: %+v", got.Change)
	}
}

// TestTheWorkAnswerNamesTheStoreItStandsIn is the reader's word of 2026-11-28 at the centre's door: a project
// that keeps its OpenSpec in the units under it has to say which unit a change stands in, because two stores
// can hold work the reader cannot otherwise tell apart.
func TestTheWorkAnswerNamesTheStoreItStandsIn(t *testing.T) {
	const (
		chatID int64  = 7011
		dir    string = "/srv/project"
	)
	src := &fakeWorkSource{byDir: map[string][]WorkChange{dir: {{
		Name: "the-bridge-status-reads-every-openspec-store-of-its-project", Store: "pibot",
		Closed: 1, Open: 4, Total: 5, Share: 20, HasChecklist: true, GoalState: "active",
	}}}}
	centre := workTestCentre(t, chatID, dir, "", src)
	got, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err != nil {
		t.Fatalf("ChatWork: %v", err)
	}
	if got.Change.Store != "pibot" {
		t.Errorf("the work answer names no store for the change it reports: store %q, want pibot", got.Change.Store)
	}
}

// TestTwoChangesAcrossStoresNameTheirStores is the answer that picks neither: the reader is handed both names,
// and each carries the store it belongs to.
func TestTwoChangesAcrossStoresNameTheirStores(t *testing.T) {
	const (
		chatID int64  = 7012
		dir    string = "/srv/project"
	)
	src := &fakeWorkSource{byDir: map[string][]WorkChange{dir: {
		{Name: "bench-change", Store: "pi-workbench", Closed: 0, Open: 2, Total: 2, Share: 0, HasChecklist: true},
		{Name: "bridge-change", Store: "pibot", Closed: 1, Open: 1, Total: 2, Share: 50, HasChecklist: true},
	}}}
	centre := workTestCentre(t, chatID, dir, "", src)
	got, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err != nil {
		t.Fatalf("ChatWork: %v", err)
	}
	if !got.Several {
		t.Fatalf("two changes with nothing naming one answered as one change: %+v", got)
	}
	joined := strings.Join(got.Names, ", ")
	if !strings.Contains(joined, "pi-workbench/bench-change") || !strings.Contains(joined, "pibot/bridge-change") {
		t.Errorf("the two changes are named without their stores: %q, want each name to carry the store it stands in", joined)
	}
}

// TestACarriedRowNamesItsStore is the same fact on the agent's side: the row put in front of a reader's own
// message is worked with tools that take a store, so the block that hands the row over names it.
func TestACarriedRowNamesItsStore(t *testing.T) {
	const (
		chatID int64  = 7013
		dir    string = "/srv/project"
	)
	src := &fakeWorkSource{byDir: map[string][]WorkChange{dir: {{
		Name: "the-bridge-status-reads-every-openspec-store-of-its-project", Store: "pibot",
		Closed: 2, Open: 3, Total: 5, Share: 40, HasChecklist: true, GoalState: "active",
		Next: &WorkRow{ID: "1.3", Title: "1.3 The answer names the store", Verify: "a test that names the store"},
	}}}}
	centre := workTestCentre(t, chatID, dir, "", src)
	got, err := centre.ChatWork(context.Background(), statuslineConv(chatID))
	if err != nil {
		t.Fatalf("ChatWork: %v", err)
	}
	carry := got.CarryText()
	if !strings.Contains(carry, "pibot") {
		t.Errorf("the block carried in front of the reader's message names no store, so the run cannot name it to a tool: %q", carry)
	}
}
