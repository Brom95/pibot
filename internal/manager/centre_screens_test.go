package manager

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/ui"
)

// TestTheCentreAnswersEveryNamedViewForABoundConversation is the screens ask answered from state: for a
// conversation bound to a registered project, in a centre handed the doors, every view in the vocabulary
// comes back available, with no barrier.
//
// Fails when: a view is missing from the answer, a view is excluded without a reason, or an available
// view carries a barrier anyway.
func TestTheCentreAnswersEveryNamedViewForABoundConversation(t *testing.T) {
	bindings := NewBindings()
	bindings.Ensure(42).Dir = "/srv/project"
	projects := NewProjectRegistry()
	projects.Add("/srv/project")
	centre := NewCentre(bindings, mustDetailStore(t), &recordingReporter{})
	centre.state = NewStateStore(filepath.Join(t.TempDir(), "pibot-state.json"))
	centre.doors = Doors{Catalog: &fakeCatalog{}, Projects: projects}

	views, err := centre.Screens(context.Background(), contract.ConversationIDFromInt64(42))
	if err != nil {
		t.Fatalf("Screens refused a conversation this centre holds state for: %v", err)
	}
	if len(views) != len(ScreenIDs()) {
		t.Fatalf("Screens answered %d views, want the %d the centre names: %+v", len(views), len(ScreenIDs()), views)
	}
	for _, view := range views {
		if !view.Available {
			t.Errorf("view %q is closed to a bound conversation in a fully handed centre: barrier=%q", view.ID, view.Barrier)
		}
		if view.Barrier != "" {
			t.Errorf("view %q is available but carries a barrier %q, which is how an answer starts lying about why", view.ID, view.Barrier)
		}
	}
	var _ ui.View = views[0]
}

// TestTheCentreExcludesTheViewsAnUnboundConversationCannotBeShownAndNamesTheStateItLacks is the half the
// answer exists for: an unbound conversation is not offered the session view, and the answer says which
// missing state closes it, so the interface can word a reason and the reader learns what would change it.
//
// Fails when: an exclusion arrives without a barrier, or an unbound conversation is answered the session
// view as if it had a project.
func TestTheCentreExcludesTheViewsAnUnboundConversationCannotBeShownAndNamesTheStateItLacks(t *testing.T) {
	centre := NewCentre(NewBindings(), mustDetailStore(t), &recordingReporter{})
	centre.state = NewStateStore(filepath.Join(t.TempDir(), "pibot-state.json"))
	projects := NewProjectRegistry()
	projects.Add("/srv/project")
	centre.doors = Doors{Catalog: &fakeCatalog{}, Projects: projects}

	views, err := centre.Screens(context.Background(), contract.ConversationIDFromInt64(999))
	if err != nil {
		t.Fatalf("Screens refused an unbound conversation instead of answering what is closed: %v", err)
	}
	byID := map[string]ui.View{}
	for _, view := range views {
		byID[view.ID] = view
	}
	sessions, ok := byID["sessions"]
	if !ok {
		t.Fatal("the answer does not name the sessions view at all")
	}
	if sessions.Available {
		t.Error("the sessions view is offered to a conversation bound to no project")
	}
	if sessions.Barrier != "conversation-not-bound-to-a-project" {
		t.Errorf("the sessions exclusion says %q, want the state that closes it", sessions.Barrier)
	}
	if start := byID["start"]; !start.Available {
		t.Errorf("the start view is closed to an unbound conversation (barrier %q), which is not something this centre's state says", start.Barrier)
	}
}

// TestTheScreensAnswerNamesTheDoorWhenItIsTheCentreThatLacksTheState keeps the exclusion honest about
// whose absence it is: a centre raised without the catalogue door closes the session view for every
// conversation, and says so, rather than answering an empty listing as if the project had no sessions.
//
// Fails when: a missing door is reported as a property of the conversation, or the view is answered
// available anyway.
func TestTheScreensAnswerNamesTheDoorWhenItIsTheCentreThatLacksTheState(t *testing.T) {
	bindings := NewBindings()
	bindings.Ensure(42).Dir = "/srv/project"
	centre := NewCentre(bindings, mustDetailStore(t), &recordingReporter{})

	views, err := centre.Screens(context.Background(), contract.ConversationIDFromInt64(42))
	if err != nil {
		t.Fatalf("Screens refused: %v", err)
	}
	var sessions, projects ui.View
	for _, view := range views {
		switch view.ID {
		case "sessions":
			sessions = view
		case "projects":
			projects = view
		}
	}
	if sessions.Available || sessions.Barrier != "no-catalogue-door" {
		t.Errorf("the sessions view for a centre with no catalogue door = %+v, want it closed naming the door", sessions)
	}
	if projects.Available || projects.Barrier != "no-project-registry-door" {
		t.Errorf("the projects view for a centre with no registry door = %+v, want it closed naming the door", projects)
	}
}

// TestTheScreensRefusalIsForAnIdentityTheCentreCannotRead states the one case where the ask does refuse:
// the caller handed an identity with no chat behind it, which is a bug upstream rather than a conversation
// with nothing on offer.
func TestTheScreensRefusalIsForAnIdentityTheCentreCannotRead(t *testing.T) {
	centre := NewCentre(NewBindings(), mustDetailStore(t), &recordingReporter{})
	views, err := centre.Screens(context.Background(), contract.ConversationID("not-a-chat"))
	if err == nil {
		t.Fatalf("Screens answered %d views for an identity carrying no chat", len(views))
	}
	if !strings.Contains(err.Error(), "Screens") {
		t.Errorf("the refusal %q does not name the ask", err.Error())
	}
}

// TestTheScreenVocabularyIsOrderedAndWithoutDuplicates holds the two properties the cross-check with the
// interface's own inventory depends on: a stable list, and no name twice.
func TestTheScreenVocabularyIsOrderedAndWithoutDuplicates(t *testing.T) {
	ids := ScreenIDs()
	if len(ids) == 0 {
		t.Fatal("the centre names no views, so its Screens answer is empty and the ask is answered by nothing")
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			t.Errorf("%q is named twice in the vocabulary, so an answer would carry the same view twice", id)
		}
		if id == "" || id != strings.TrimSpace(id) {
			t.Errorf("%q is not a usable identity", id)
		}
		seen[id] = true
	}
}

// The catalogue door reuses fakeCatalog from centre_sessions_test.go; ProjectRegistry is a concrete type
// in this package, so the tests above build one directly.
