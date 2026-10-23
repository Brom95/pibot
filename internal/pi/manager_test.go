package pi

import (
	"context"
	"testing"
)

func TestStateWithoutSessionIsIdle(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	st, err := m.State(context.Background(), 4242)
	if err != nil {
		t.Fatalf("State without session returned error: %v", err)
	}
	if st != "idle" {
		t.Fatalf("State without session = %q, want idle", st)
	}
}

func TestAbortWithoutSessionIsNoop(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	if err := m.Abort(context.Background(), 4242); err != nil {
		t.Fatalf("Abort without session returned error: %v", err)
	}
}

func TestCompactWithoutSessionIsNoop(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	if err := m.Compact(context.Background(), 4242, "Compact context"); err != nil {
		t.Fatalf("Compact without session returned error: %v", err)
	}
}

func TestCloseAllClearsSessions(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.CloseAll(context.Background())
	st, err := m.State(context.Background(), 4242)
	if err != nil {
		t.Fatalf("State after CloseAll returned error: %v", err)
	}
	if st != "idle" {
		t.Fatalf("State after CloseAll = %q, want idle", st)
	}
}
