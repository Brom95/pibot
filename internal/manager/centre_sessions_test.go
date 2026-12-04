package manager

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/ui"
)

// fakeCatalog is a session catalogue that answers a listing, and nothing else. The interface is
// embedded rather than spelled out because the ask under test is one method: a centre that asked for
// anything else through this door would hit the nil embedded value and fail loudly, which is the
// outcome a test wants over a fake that quietly answers everything.
type fakeCatalog struct {
	agent.SessionCatalog

	metas []agent.SessionMeta
	err   error
	dir   string
}

func (f *fakeCatalog) Sessions(_ context.Context, dir string) ([]agent.SessionMeta, error) {
	f.dir = dir
	if f.err != nil {
		return nil, f.err
	}
	return f.metas, nil
}

// TestSessionsOfABoundConversationCarryTheRecordsStateAndNoWording is row 5.2's session ask: the centre
// answers from the catalogue door and the conversation's own binding, and what reaches the seam is state
// - identity, which session the conversation is on, and the agent's own words carried unchanged.
//
// Fails when: a row's identity is dropped, the "on now" flag stops following the record's Current, the
// agent's spelling is rewritten or truncated on the way through, or the answer starts carrying wording
// that ui.SessionRow no longer has a field for.
func TestSessionsOfABoundConversationCarryTheRecordsStateAndNoWording(t *testing.T) {
	bindings := NewBindings()
	bindings.Ensure(42).Dir = "/srv/project"
	last := time.Date(2026, 11, 15, 9, 30, 0, 0, time.UTC)
	catalog := &fakeCatalog{metas: []agent.SessionMeta{
		{Ref: "/srv/project/a.jsonl", Name: "The name the agent gave", Current: true, FirstPrompt: "the reader's first exchange", LastActiveAt: last, Turns: 4, Waiting: 1},
		{Ref: "/srv/project/b.jsonl", Name: "", Current: false, FirstPrompt: "the second session", LastActiveAt: last.Add(-time.Hour)},
	}}
	centre := NewCentre(bindings, mustDetailStore(t), &recordingReporter{})
	centre.doors = Doors{Catalog: catalog}

	rows, err := centre.Sessions(context.Background(), contract.ConversationIDFromInt64(42))
	if err != nil {
		t.Fatalf("Sessions refused a bound conversation: %v", err)
	}
	if catalog.dir != "/srv/project" {
		t.Fatalf("the catalogue was asked for %q, want the directory the conversation is bound to", catalog.dir)
	}
	if len(rows) != 2 {
		t.Fatalf("Sessions answered %d rows, want the two records the catalogue listed: %+v", len(rows), rows)
	}
	if rows[0].Ref != "/srv/project/a.jsonl" || !rows[0].Active {
		t.Errorf("the first row = %+v, want the record's own identity and Active from its Current flag", rows[0])
	}
	if rows[1].Active {
		t.Errorf("the second row is Active, want the record's Current=false carried through: %+v", rows[1])
	}
	// The agent's own bytes survive the projection untouched - the spelling is the adapter's answer,
	// and a centre that tidied it would be an interface's wording wearing the agent's name.
	if rows[0].Name != "The name the agent gave" || rows[0].FirstPrompt != "the reader's first exchange" {
		t.Errorf("the agent's words came out rewritten: name=%q firstPrompt=%q", rows[0].Name, rows[0].FirstPrompt)
	}
	if !rows[0].LastActiveAt.Equal(last) || rows[0].Turns != 4 || rows[0].Waiting != 1 {
		t.Errorf("the record's own state did not travel: %+v", rows[0])
	}
	if rows[1].Name != "" {
		t.Errorf("an unnamed record came back with a name %q, want empty: an empty name is a fact about the record, not a gap to fill", rows[1].Name)
	}
	var _ ui.SessionRow = rows[0]
}

// TestACentreWithoutTheCatalogueDoorRefusesSessionsAndNamesTheDoor keeps the refusal honest after the
// ask became answerable: a centre raised without the door still refuses, and says which door it needs.
//
// Fails when: a centre with no catalogue answers with an empty list, or the refusal stops naming the door
// the caller has to hand.
func TestACentreWithoutTheCatalogueDoorRefusesSessionsAndNamesTheDoor(t *testing.T) {
	bindings := NewBindings()
	bindings.Ensure(42).Dir = "/srv/project"
	centre := NewCentre(bindings, mustDetailStore(t), &recordingReporter{})

	rows, err := centre.Sessions(context.Background(), contract.ConversationIDFromInt64(42))
	if err == nil {
		t.Fatalf("Sessions answered %d rows without a catalogue door, which is the empty menu this row exists to forbid", len(rows))
	}
	if rows != nil {
		t.Errorf("a refused ask also returned %d rows, want nil", len(rows))
	}
	text := err.Error()
	for _, want := range []string{"Sessions", "catalogue", "Doors.Catalog"} {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal %q does not name %q", text, want)
		}
	}
}

// TestSessionsOfAnUnboundConversationRefuseRatherThanAnswerWithAnEmptyList is the failure mode the
// change set out to stop, stated for the case where the answer would be technically true: a conversation
// the reader never pointed at a project has no sessions to list, and an empty list reaches the reader as
// "this project has none".
//
// Fails when: an unbound conversation is answered with zero rows and no error.
func TestSessionsOfAnUnboundConversationRefuseRatherThanAnswerWithAnEmptyList(t *testing.T) {
	catalog := &fakeCatalog{metas: []agent.SessionMeta{{Ref: "/srv/other/x.jsonl"}}}
	centre := NewCentre(NewBindings(), mustDetailStore(t), &recordingReporter{})
	centre.doors = Doors{Catalog: catalog}

	rows, err := centre.Sessions(context.Background(), contract.ConversationIDFromInt64(777))
	if err == nil {
		t.Fatalf("Sessions answered %d rows for a conversation bound to nothing", len(rows))
	}
	if catalog.dir != "" {
		t.Errorf("the catalogue was asked for %q although no conversation is bound to a directory", catalog.dir)
	}
}

// TestACentreHandedAFailingCatalogueReportsTheFailureRatherThanAnEmptyListing guards the third way an
// ask can go wrong: the door is handed, the door fails, and the answer comes back as an empty list the
// reader reads as an empty project.
//
// Fails when: a catalogue error is swallowed into an empty answer.
func TestACentreHandedAFailingCatalogueReportsTheFailureRatherThanAnEmptyListing(t *testing.T) {
	bindings := NewBindings()
	bindings.Ensure(42).Dir = "/srv/project"
	centre := NewCentre(bindings, mustDetailStore(t), &recordingReporter{})
	centre.doors = Doors{Catalog: &fakeCatalog{err: errors.New("the agent side did not answer")}}

	rows, err := centre.Sessions(context.Background(), contract.ConversationIDFromInt64(42))
	if err == nil {
		t.Fatalf("Sessions answered %d rows over a failing catalogue", len(rows))
	}
	if rows != nil {
		t.Errorf("a failing ask also returned %d rows, want nil", len(rows))
	}
	if !strings.Contains(err.Error(), "the agent side did not answer") {
		t.Errorf("the failure did not travel: %v", err)
	}
}
