package pi

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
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

func TestPiSessionDirsReadsCwdFromStore(t *testing.T) {
	dir := t.TempDir()
	sessionsDir := filepath.Join(dir, "sessions")
	if err := os.MkdirAll(filepath.Join(sessionsDir, "--media-x-project"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	sessionFile := filepath.Join(sessionsDir, "--media-x-project", "2026-10-23.jsonl")
	if err := os.WriteFile(sessionFile, []byte("{\"type\":\"session\",\"id\":\"abc\",\"cwd\":\"/tmp/proj\"}\n"), 0o644); err != nil {
		t.Fatalf("write session: %v", err)
	}
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(dir, "pibot-state.json"))
	dirs, err := m.PiSessionDirs()
	if err != nil {
		t.Fatalf("PiSessionDirs: %v", err)
	}
	if _, ok := dirs["/tmp/proj"]; !ok {
		t.Fatalf("expected /tmp/proj in store dirs, got %v", dirs)
	}
}

func TestHasSession(t *testing.T) {
	dir := t.TempDir()
	sessionsDir := filepath.Join(dir, "sessions")
	if err := os.MkdirAll(filepath.Join(sessionsDir, "--a"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionsDir, "--a", "s.jsonl"), []byte("{\"cwd\":\"/tmp/has\"}\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(dir, "pibot-state.json"))
	has, err := m.HasSession("/tmp/has")
	if err != nil {
		t.Fatalf("HasSession: %v", err)
	}
	if !has {
		t.Fatal("expected HasSession(/tmp/has) = true")
	}
	has, _ = m.HasSession("/tmp/missing")
	if has {
		t.Fatal("expected HasSession(/tmp/missing) = false")
	}
}

func TestSessionKeyRoundTripAndLength(t *testing.T) {
	longPath := "/media/brom/storage/Projects/personal/very/long/project/path/that/exceeds/2026-10-23T16-35-59-046Z_01a1699e-85c5-7568-8f73-30d83d4ca607.jsonl"
	longDir := "/media/brom/storage/Projects/personal/very/long/project/path/that/exceeds"
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(t.TempDir(), "pibot-state.json"))

	key := m.SessionKey(longPath, longDir)
	// "session:" + key must fit Telegram's 64-byte callback_data limit even for
	// a very long session path and id.
	if len("session:"+key) > 64 {
		t.Fatalf("session callback_data exceeds 64 bytes: %q (%d bytes)", "session:"+key, len("session:"+key))
	}

	gotPath, gotDir, ok := m.SessionFromKey(key)
	if !ok {
		t.Fatalf("SessionFromKey(%q) not ok", key)
	}
	if gotPath != longPath {
		t.Fatalf("SessionFromKey path = %q, want %q", gotPath, longPath)
	}
	if gotDir != longDir {
		t.Fatalf("SessionFromKey dir = %q, want %q", gotDir, longDir)
	}

	// Same path reused: the key is stable across calls.
	if again := m.SessionKey(longPath, longDir); again != key {
		t.Fatalf("SessionKey reused path = %q, want %q", again, key)
	}

	// Unknown key reports not ok.
	if _, _, ok := m.SessionFromKey("s999"); ok {
		t.Fatal("SessionFromKey(unknown) should be not ok")
	}
}

func TestMergeCombinesStoreAndOverlay(t *testing.T) {
	dir := t.TempDir()
	sessionsDir := filepath.Join(dir, "sessions")
	if err := os.MkdirAll(filepath.Join(sessionsDir, "--a"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionsDir, "--a", "s.jsonl"), []byte("{\"cwd\":\"/tmp/store\"}\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(dir, "pibot-state.json"))
	if err := m.SetRegistered(1, "/tmp/registered"); err != nil {
		t.Fatalf("SetRegistered: %v", err)
	}
	if err := m.Merge(context.Background()); err != nil {
		t.Fatalf("Merge: %v", err)
	}
	dirs := m.ProjectDirs()
	want := map[string]bool{"/tmp/store": true, "/tmp/registered": true}
	for _, d := range dirs {
		if !want[d] {
			t.Fatalf("unexpected dir %q in %v", d, dirs)
		}
		delete(want, d)
	}
	if len(want) != 0 {
		t.Fatalf("missing merged dirs, want %v got %v", want, dirs)
	}
}

func TestSetRegisteredPersistsAndReloads(t *testing.T) {
	dir := t.TempDir()
	stateFile := filepath.Join(dir, "pibot-state.json")
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(stateFile)
	if err := m.SetRegistered(4242, "/tmp/persisted"); err != nil {
		t.Fatalf("SetRegistered: %v", err)
	}
	if got := m.LastDir(4242); got != "/tmp/persisted" {
		t.Fatalf("LastDir = %q, want /tmp/persisted", got)
	}
	// Reload from disk.
	m2 := NewManager("/bin/false", nil, "/tmp", 2)
	m2.SetStateFile(stateFile)
	if err := m2.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if got := m2.LastDir(4242); got != "/tmp/persisted" {
		t.Fatalf("reloaded LastDir = %q, want /tmp/persisted", got)
	}
}

func TestParseSessionInfo(t *testing.T) {
	path, id, err := parseSessionInfo(&RpcResponse{Success: true, Data: map[string]any{
		"sessionFile": "/home/user/.pi/agent/sessions/--a/s.jsonl",
		"sessionId":   "sess-1",
	}})
	if err != nil {
		t.Fatalf("parseSessionInfo: %v", err)
	}
	if path != "/home/user/.pi/agent/sessions/--a/s.jsonl" {
		t.Fatalf("sessionPath = %q", path)
	}
	if id != "sess-1" {
		t.Fatalf("sessionID = %q", id)
	}
}

func TestParseSessionInfoFailsOnUnsuccessfulGetState(t *testing.T) {
	_, _, err := parseSessionInfo(&RpcResponse{Success: false, Error: "no session"})
	if err == nil {
		t.Fatal("expected error for unsuccessful get_state")
	}
}

func TestParseSessionInfoEmptyData(t *testing.T) {
	path, id, err := parseSessionInfo(&RpcResponse{Success: true})
	if err != nil {
		t.Fatalf("parseSessionInfo: %v", err)
	}
	if path != "" || id != "" {
		t.Fatalf("expected empty path/id, got %q %q", path, id)
	}
}

// TestReattachDetachedNoDoubleUnlock guards the daemon crash where Reattach
// reused a detached session: the detached-reuse branch unlocked m.mu manually
// while the function also deferred an unlock, producing a fatal
// "unlock of unlocked mutex" that took down the whole process.
func TestReattachDetachedNoDoubleUnlock(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	chatID := int64(42)
	dir := "/tmp/proj"

	s := &Session{ChatID: chatID, Dir: dir, Status: "idle"}
	m.sessions[chatID] = s

	// Detach moves the session into the detached pool — exactly the state that
	// triggered the double-unlock in Reattach.
	if err := m.Detach(context.Background(), chatID); err != nil {
		t.Fatalf("Detach: %v", err)
	}
	if _, ok := m.detached[chatID]; !ok {
		t.Fatalf("expected session in detached pool")
	}

	// Reattach must reuse the detached session and return exactly once without
	// double-unlocking m.mu (the runtime treats that as a fatal error).
	got, err := m.Reattach(context.Background(), chatID, dir)
	if err != nil {
		t.Fatalf("Reattach: %v", err)
	}
	if got != s {
		t.Fatalf("Reattach returned %v, want the same detached session", got)
	}
}

// writeFixtureSession writes a .jsonl session with a fixed cwd and mtime.
func writeFixtureSession(t *testing.T, path, cwd string, age time.Duration) {
	t.Helper()
	content := fmt.Sprintf("{\"type\":\"session\",\"id\":%q,\"cwd\":%q}\n", filepath.Base(path), cwd)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write fixture %s: %v", path, err)
	}
	when := time.Now().Add(-age)
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatalf("chtimes %s: %v", path, err)
	}
}

func TestListSessionsMostRecentFirstAndActiveFlag(t *testing.T) {
	dir := t.TempDir()
	sessionsDir := filepath.Join(dir, "sessions")
	group := filepath.Join(sessionsDir, "--proj")
	if err := os.MkdirAll(group, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	projectDir := "/tmp/proj-list"
	writeFixtureSession(t, filepath.Join(group, "sess-old.jsonl"), projectDir, 2*time.Hour)
	writeFixtureSession(t, filepath.Join(group, "sess-mid.jsonl"), projectDir, time.Hour)
	writeFixtureSession(t, filepath.Join(group, "sess-new.jsonl"), projectDir, 0)

	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(dir, "pibot-state.json"))
	// sess-mid is attached to chat 1, so it is the active session.
	m.overlay = map[int64]*ChatState{1: {Dir: projectDir, Session: filepath.Join(group, "sess-mid.jsonl")}}

	entries, err := m.ListSessions(projectDir)
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("want 3 sessions, got %d: %v", len(entries), entries)
	}
	// Most-recent-first order.
	wantOrder := []string{"sess-new", "sess-mid", "sess-old"}
	for i, want := range wantOrder {
		if entries[i].ID != want {
			t.Fatalf("position %d = %q, want %q", i, entries[i].ID, want)
		}
	}
	// Only the attached session is flagged active.
	if !entries[1].Active {
		t.Fatalf("expected sess-mid (position 1) to be active")
	}
	if entries[0].Active || entries[2].Active {
		t.Fatalf("unexpected active flags: %v", entries)
	}
}

func TestListSessionsIgnoresOtherProjects(t *testing.T) {
	dir := t.TempDir()
	sessionsDir := filepath.Join(dir, "sessions")
	group := filepath.Join(sessionsDir, "--proj")
	if err := os.MkdirAll(group, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeFixtureSession(t, filepath.Join(group, "a.jsonl"), "/tmp/proj-a", 0)
	writeFixtureSession(t, filepath.Join(group, "b.jsonl"), "/tmp/proj-b", 0)

	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(dir, "pibot-state.json"))

	entries, err := m.ListSessions("/tmp/proj-a")
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(entries) != 1 || entries[0].ID != "a" {
		t.Fatalf("want only proj-a session a, got %v", entries)
	}
}

func TestDeleteCompletedSessions(t *testing.T) {
	dir := t.TempDir()
	sessionsDir := filepath.Join(dir, "sessions")
	group := filepath.Join(sessionsDir, "--proj")
	if err := os.MkdirAll(group, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	projectDir := "/tmp/proj-del"
	aPath := filepath.Join(group, "a.jsonl")
	bPath := filepath.Join(group, "b.jsonl")
	otherPath := filepath.Join(group, "other.jsonl")
	writeFixtureSession(t, aPath, projectDir, 0)
	writeFixtureSession(t, bPath, projectDir, 0)
	writeFixtureSession(t, otherPath, "/tmp/other-proj", 0)

	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(dir, "pibot-state.json"))
	// a is active (attached), b and other are completed.
	active := map[string]struct{}{aPath: {}}

	if err := m.DeleteCompletedSessions(projectDir, active); err != nil {
		t.Fatalf("DeleteCompletedSessions: %v", err)
	}
	if _, err := os.Stat(aPath); err != nil {
		t.Fatalf("active session a was deleted: %v", err)
	}
	if _, err := os.Stat(bPath); !os.IsNotExist(err) {
		t.Fatalf("completed session b should be removed, stat err = %v", err)
	}
	// Sessions of other projects are untouched.
	if _, err := os.Stat(otherPath); err != nil {
		t.Fatalf("other-project session was removed: %v", err)
	}
}

func TestExtractAssistantText(t *testing.T) {
	messages := []any{
		map[string]any{"role": "user", "content": []any{}},
		map[string]any{
			"role":       "assistant",
			"stopReason": "stop",
			"content": []any{
				map[string]any{"type": "text", "text": "Step 1."},
				map[string]any{"type": "text", "text": "Step 2."},
			},
		},
	}
	text, stopReason, errMsg := extractAssistantText(messages)
	if text != "Step 1.Step 2." {
		t.Fatalf("text = %q, want %q", text, "Step 1.Step 2.")
	}
	if stopReason != "stop" {
		t.Fatalf("stopReason = %q, want %q", stopReason, "stop")
	}
	if errMsg != "" {
		t.Fatalf("errMsg = %q, want empty", errMsg)
	}
}

type streamCall struct {
	draftID string
	tag     string
	text    string
}

// TestStreamLifecycleReuseDraftID drives a run through the manager event bus and
// asserts the stream seam: start emits a non-zero draft id, updates and finalise
// reuse that same id, and a tool action arrives as a preformatted block.
func TestStreamLifecycleReuseDraftID(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetDetailStore(&DetailStore{levels: DetailLevels{Thinking: DetailFull, ToolAction: DetailFull}})

	var (
		startDraftID string
		startCalled  bool
		updates      []streamCall
		finalDraftID string
		finalCalled  bool
	)
	m.SetStreamStartHandler(func(chatID int64, draftID, firstText string) {
		startCalled = true
		startDraftID = draftID
	})
	m.SetStreamUpdateHandler(func(chatID int64, draftID, tag, text string) {
		updates = append(updates, streamCall{draftID: draftID, tag: tag, text: text})
	})
	m.SetStreamFinaliseHandler(func(chatID int64, draftID, text, stopReason string) {
		finalCalled = true
		finalDraftID = draftID
	})

	s := &Session{Manager: m, ChatID: 42, ctx: context.Background()}

	// agent_start -> start with a non-zero draft id.
	s.handleEvent(map[string]any{"type": "agent_start"})
	if !startCalled || startDraftID == "" || startDraftID == "0" {
		t.Fatalf("start not called or empty draft id: called=%v id=%q", startCalled, startDraftID)
	}

	// tool_execution_start -> one preformatted update reusing the draft id.
	s.handleEvent(map[string]any{"type": "tool_execution_start", "toolName": "read", "args": []any{}})
	if len(updates) != 1 {
		t.Fatalf("expected 1 update, got %d", len(updates))
	}
	if updates[0].draftID != startDraftID || updates[0].tag != streamBlockPreformatted {
		t.Fatalf("update draft/tag = %q/%q, want %q/%q", updates[0].draftID, updates[0].tag, startDraftID, streamBlockPreformatted)
	}

	// agent_end -> finalise reusing the same draft id with the answer.
	s.handleEvent(map[string]any{
		"type": "agent_end",
		"messages": []any{
			map[string]any{
				"role":       "assistant",
				"stopReason": "stop",
				"content": []any{
					map[string]any{"type": "text", "text": "Final answer."},
				},
			},
		},
	})
	if !finalCalled {
		t.Fatalf("finalise not called")
	}
	if finalDraftID != startDraftID {
		t.Fatalf("finalise draft id = %q, want %q", finalDraftID, startDraftID)
	}
}
