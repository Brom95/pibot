// The centre's screens answer says which views a conversation can be shown. The file listing of
// files-travel-between-the-chat-and-the-project is one of them, and the state that closes it is the state the
// bridge itself refuses on: a conversation bound to no project directory.
package manager

import (
	"context"
	"testing"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/ui"
)

// TestTheFileListingViewIsClosedToAConversationBoundToNoProject and open to one that is bound.
//
// Fails when: a conversation bound to nothing is offered a file listing it cannot be filled, or the exclusion
// names something other than the state that closes it, or a bound conversation is refused the view.
func TestTheFileListingViewIsClosedToAConversationBoundToNoProject(t *testing.T) {
	bindings := NewBindings()
	bindings.Ensure(42).Dir = "/srv/project"
	projects := NewProjectRegistry()
	projects.Add("/srv/project")
	centre := NewCentre(bindings, mustDetailStore(t), &recordingReporter{})
	centre.doors = Doors{Catalog: &fakeCatalog{}, Projects: projects}

	views, err := centre.Screens(context.Background(), contract.ConversationIDFromInt64(999))
	if err != nil {
		t.Fatalf("Screens refused an unbound conversation instead of answering what is closed: %v", err)
	}
	byID := map[string]ui.View{}
	for _, view := range views {
		byID[view.ID] = view
	}
	listing, ok := byID["file-listing"]
	if !ok {
		t.Fatal("the screens answer does not name the file listing view at all")
	}
	if listing.Available {
		t.Errorf("the file listing view is offered to a conversation bound to no project directory: the bridge would have to answer it with a listing of somewhere else, barrier=%q", listing.Barrier)
	}
	if listing.Barrier != "conversation-not-bound-to-a-project" {
		t.Errorf("the file listing exclusion says %q, want the state that closes it", listing.Barrier)
	}

	bound, err := centre.Screens(context.Background(), contract.ConversationIDFromInt64(42))
	if err != nil {
		t.Fatalf("Screens refused a bound conversation: %v", err)
	}
	for _, view := range bound {
		if view.ID != "file-listing" {
			continue
		}
		if !view.Available {
			t.Errorf("the file listing view is closed to a conversation bound to a registered project, barrier=%q", view.Barrier)
		}
	}
}
