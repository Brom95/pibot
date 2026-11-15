package pi

import (
	"testing"

	"github.com/brom/pibot/internal/manager"
)

// detailStoreWith builds a detail store the way the centre's own API does — open an
// in-memory store, set the two streams — rather than assembling the store's
// internals from the outside. The internals moved to internal/manager with the
// policy (task 5.1), and a test that reaches into another package's fields would be
// a second copy of the policy in the test tree.
func detailStoreWith(t *testing.T, thinking, toolAction manager.DetailLevel) *manager.DetailStore {
	t.Helper()
	ds, err := manager.LoadDetailStore("")
	if err != nil {
		t.Fatalf("open an in-memory detail store: %v", err)
	}
	ds.SetLevel(manager.StreamThinking, thinking)
	ds.SetLevel(manager.StreamToolAction, toolAction)
	if got := ds.Levels(); got.Thinking != thinking || got.ToolAction != toolAction {
		t.Fatalf("the store will not hold the levels a test asks for: %+v", got)
	}
	return ds
}
