package pi

import (
	"os"
	"path/filepath"
	"testing"
)

// Row 14.5 of layered-module-architecture. These three tests lived in the centre package and reached the
// adapter's parse helper through a bound name, which is one more way a centre can treat an agent's own
// reading as its own machinery. A helper is tested where it is declared: the binding in
// internal/pi/protocol_bindings.go is gone, and this is the same three assertions with the same names.

func TestParseSessionInfo(t *testing.T) {
	path, id, err := ParseSessionInfo(&RpcResponse{Success: true, Data: map[string]any{
		"sessionFile": "/home/user/.pi/agent/sessions/--a/s.jsonl",
		"sessionId":   "sess-1",
	}})
	if err != nil {
		t.Fatalf("ParseSessionInfo: %v", err)
	}
	if path != "/home/user/.pi/agent/sessions/--a/s.jsonl" {
		t.Fatalf("sessionPath = %q", path)
	}
	if id != "sess-1" {
		t.Fatalf("sessionID = %q", id)
	}
}

func TestParseSessionInfoFailsOnUnsuccessfulGetState(t *testing.T) {
	_, _, err := ParseSessionInfo(&RpcResponse{Success: false, Error: "no session"})
	if err == nil {
		t.Fatal("expected error for unsuccessful get_state")
	}
}

func TestParseSessionInfoEmptyData(t *testing.T) {
	path, id, err := ParseSessionInfo(&RpcResponse{Success: true})
	if err != nil {
		t.Fatalf("ParseSessionInfo: %v", err)
	}
	if path != "" || id != "" {
		t.Fatalf("expected empty path/id, got %q %q", path, id)
	}
}

// TestDefaultStoreDirSitsBesideTheStateFile is the location rule row 14.5 moved out of the centre: the
// directory this agent keeps its records in is stated by this agent, from the application state file the
// wiring gives it. The two answers are the configured case and the case where nothing was configured.
func TestDefaultStoreDirSitsBesideTheStateFile(t *testing.T) {
	got := DefaultStoreDir("/home/user/.pi/agent/pibot-state.json")
	if got != "/home/user/.pi/agent/sessions" {
		t.Fatalf("DefaultStoreDir = %q, want the sessions directory beside the state file", got)
	}
	if got := DefaultStoreDir(""); got != "" && got != filepath.Join(homeDir(t), ".pi", "agent", "sessions") {
		t.Fatalf("DefaultStoreDir(\"\") = %q, want the location beside the default state file, or nothing when no home is readable", got)
	}
}

func homeDir(t *testing.T) string {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("no readable home directory: %v", err)
	}
	return home
}
