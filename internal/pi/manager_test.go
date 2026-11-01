package pi

import (
	"context"
	"fmt"
	"github.com/brom/pibot/internal/manager"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// TestStatsAndModelBindingsCarryOnlyWhatTheAgentReported pins the ceiling on what this centre
// may say about a conversation: the figures a reader is shown come out of the agent's own
// TokenStats and ModelRef values, unchanged. A zero stays the abstraction's meaning of "the
// agent did not report it", and an agent that named no model stays nameless instead of being
// given one here.
func TestStatsAndModelBindingsCarryOnlyWhatTheAgentReported(t *testing.T) {
	reported := agent.TokenStats{
		ContextUsed:    60000,
		ContextWindow:  200000,
		ContextPercent: 30,
		Input:          50000,
		Output:         10000,
		Total:          105000,
		Cost:           0.45,
	}
	if in, out, total := tokenTotalsOf(reported); in != 50000 || out != 10000 || total != 105000 {
		t.Errorf("tokenTotalsOf = %d/%d/%d, want the agent's totals carried across unchanged", in, out, total)
	}
	if used, window, percent := contextUsageOf(reported); used != 60000 || window != 200000 || percent != 30 {
		t.Errorf("contextUsageOf = %d/%d/%g, want the agent's estimate carried across unchanged", used, window, percent)
	}

	// The agent that has not measured yet: an unreported figure stays unreported, and no
	// percentage is computed here out of two numbers that happen to be present.
	unreported := agent.TokenStats{Input: 120, Output: 40}
	if used, window, percent := contextUsageOf(unreported); used != 0 || window != 0 || percent != 0 {
		t.Errorf("contextUsageOf = %d/%d/%g, want zeros meaning this agent reported nothing", used, window, percent)
	}

	if _, _, total := tokenTotalsOf(agent.TokenStats{Input: 7, Output: 3}); total != 0 {
		t.Errorf("tokenTotalsOf total = %d, want no total composed here from the agent's parts", total)
	}

	ref := agent.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4-20250514", Label: "Claude Sonnet 4"}
	if provider, id := modelIdentifiersOf(ref); provider != "anthropic" || id != "claude-sonnet-4-20250514" {
		t.Errorf("modelIdentifiersOf = %q/%q, want the identifiers the agent named", provider, id)
	}
	if provider, id := modelIdentifiersOf(agent.ModelRef{}); provider != "" || id != "" {
		t.Errorf("modelIdentifiersOf = %q/%q, want no model where the agent named none", provider, id)
	}
}

// TestAgentCommandsBindWhatTheAgentSaidAboutItsCommands keeps the seam honest about where a
// command's identity comes from: the centre re-cuts the agent's own values, it does not
// compose them out of a wire answer.
func TestAgentCommandsBindWhatTheAgentSaidAboutItsCommands(t *testing.T) {
	commands := agentCommandsFrom([]agent.CommandSpec{
		{Name: "deploy", Description: "Deploy the service", Kind: "extension"},
		{Name: "skill:code-review", Kind: "skill"},
		{Name: "unclassified"},
	})
	if len(commands) != 3 {
		t.Fatalf("agentCommandsFrom = %d commands, want one per spec the agent answered: %+v", len(commands), commands)
	}
	if commands[0].Name != "deploy" || commands[0].Description != "Deploy the service" || commands[0].Source != "extension" {
		t.Errorf("first command = %+v, want the agent's name, description and classification carried across", commands[0])
	}
	if commands[1].Description != "" {
		t.Errorf("second command = %+v, want a missing description carried as missing, not filled in", commands[1])
	}
	if commands[2].Source != "" {
		t.Errorf("third command = %+v, want no classification invented where the agent named none", commands[2])
	}
}
func TestSetAgentCommandsStoresForSelectedAgentKind(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 8)
	if err := m.SetAgentCommands(context.Background(), 42, []AgentCommand{{Name: "deploy", Description: "Deploy", Source: "extension"}}); err != nil {
		t.Fatalf("SetAgentCommands: %v", err)
	}
	cmds, err := m.AgentCommands(context.Background(), 42)
	if err != nil {
		t.Fatalf("AgentCommands: %v", err)
	}
	if len(cmds) != 1 || cmds[0].Name != "deploy" || cmds[0].Description != "Deploy" {
		t.Fatalf("expected cached agent commands, got %v", cmds)
	}
}

// TestAgentCommandLookupWithoutSessionDoesNotCacheEmptySet is the manager half of the
// frozen-menu failure Master hit. The first menu application after a restart asks for the
// agent's commands before any agent process exists for the chat; storing "no commands" as
// the cached answer for that agent kind is what kept the agent's commands out of the menu
// for the rest of the process's life.
func TestAgentCommandLookupWithoutSessionDoesNotCacheEmptySet(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 8)
	commands, err := m.AgentCommands(context.Background(), 42)
	if err != nil {
		t.Fatalf("AgentCommands: %v", err)
	}
	if len(commands) != 0 {
		t.Fatalf("expected no commands while the chat has no live agent process, got %v", commands)
	}
	m.agentCommandsMu.Lock()
	_, cached := m.agentCommands[AgentKindPi]
	m.agentCommandsMu.Unlock()
	if cached {
		t.Fatalf("AgentCommands cached an empty command set for agent kind %q: an answer given without a live agent process must not become the cached truth", AgentKindPi)
	}
}

func TestAgentCommandsResolvePerAgentKind(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 8)
	m.selectedAgentKind = "qwen"
	cmds, err := m.AgentCommands(context.Background(), 42)
	if err != nil {
		t.Fatalf("AgentCommands: %v", err)
	}
	if len(cmds) != 0 {
		t.Fatalf("expected no commands without a session, got %v", cmds)
	}
}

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

// TestSetStateFileEmptyBindsDefaultDetailStore verifies that an unset (empty)
// state file still binds the default detail-levels store so that changing a
// detail level from the start-screen settings menu actually applies.
func TestSetStateFileEmptyBindsDefaultDetailStore(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile("")
	m.SetDetailLevel(42, "thinking", DetailFull)
	if got := m.DetailLevels(42).Thinking; got != DetailFull {
		t.Fatalf("Thinking detail level = %q, want %q", got, DetailFull)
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

// TestLastQAEntries returns the last question/answer pairs of a session
// file, formatted as "Q: ...\nA: ...", in chronological order, up to the
// requested limit.
func TestLastQAEntries(t *testing.T) {
	dir := t.TempDir()
	sessionFile := filepath.Join(dir, "sess.jsonl")
	content := strings.Join([]string{
		`{"type":"message","message":{"role":"user","content":[{"type":"text","text":"hi"}]}}`,
		`{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"First answer."}]}}`,
		`{"type":"message","message":{"role":"user","content":[{"type":"text","text":"second question"}]}}`,
		`{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"Second answer."}]}}`,
		`{"type":"message","message":{"role":"user","content":[{"type":"text","text":"third question"}]}}`,
		`{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"Third answer."}]}}`,
		``,
	}, "\n")
	if err := os.WriteFile(sessionFile, []byte(content), 0o644); err != nil {
		t.Fatalf("write session: %v", err)
	}
	m := NewManager("/bin/false", nil, "/tmp", 2)
	got, err := m.LastQAEntries(sessionFile, 2)
	if err != nil {
		t.Fatalf("LastQAEntries: %v", err)
	}
	want := []string{
		"Q: second question\nA: Second answer.",
		"Q: third question\nA: Third answer.",
	}
	if len(got) != len(want) {
		t.Fatalf("LastQAEntries = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("LastQAEntries[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

// TestGetSessionAttachesPersistedSessionAfterRestart verifies that after a
// restart (empty in-memory session map) a chat with a persisted session in the
// overlay gets attached to that session instead of starting a fresh one.
func TestGetSessionAttachesPersistedSessionAfterRestart(t *testing.T) {
	m := NewManager("", nil, "", 2)
	m.overlay = map[int64]*ChatState{77: {Dir: "/tmp", Session: "/tmp/sess.jsonl"}}
	var switchedTo string
	m.switchSession = func(ctx context.Context, chatID int64, sessionPath string) error {
		switchedTo = sessionPath
		return nil
	}
	var startedDirs []string
	m.startClientFreshFn = func(ctx context.Context, dir string) (*Client, error) {
		startedDirs = append(startedDirs, dir)
		return newSilentClient(), nil
	}

	s, err := m.GetSession(context.Background(), 77, "/tmp")
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if s == nil {
		t.Fatal("GetSession: expected session, got nil")
	}
	if s.Dir != "/tmp" {
		t.Fatalf("GetSession dir = %q, want /tmp", s.Dir)
	}
	if _, ok := m.sessions[77]; !ok {
		t.Fatal("GetSession: expected session registered for chat 77")
	}
	if switchedTo != "/tmp/sess.jsonl" {
		t.Fatalf("expected persisted session /tmp/sess.jsonl, got %q", switchedTo)
	}
	if len(startedDirs) != 1 || startedDirs[0] != "/tmp" {
		t.Fatalf("expected single client start for dir /tmp, got %v", startedDirs)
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

// TestGetSessionReusesDetachedSession verifies that a prompt resumes a live
// detached process instead of spawning a fresh one.
func TestGetSessionReusesDetachedSession(t *testing.T) {
	m := NewManager("", nil, "", 2)
	ctx := context.Background()
	chatID, dir := int64(42), "/tmp/proj"
	s := &Session{ChatID: chatID, Dir: dir, Status: "idle", Manager: m, ctx: ctx}
	m.sessions[chatID] = s
	if err := m.Detach(ctx, chatID); err != nil {
		t.Fatalf("Detach: %v", err)
	}

	got, err := m.GetSession(ctx, chatID, dir)
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got != s {
		t.Fatalf("GetSession returned %v, want the detached session %v", got, s)
	}
	if _, ok := m.detached[chatID]; ok {
		t.Fatal("GetSession: detached session should have been promoted to active")
	}
}

// TestGetSessionSpawnsWhenNoDetachedSession verifies the fresh-chat path: with
// no detached process in play the manager spawns a new session.
func TestGetSessionSpawnsWhenNoDetachedSession(t *testing.T) {
	m := NewManager("", nil, "", 2)
	var startedDirs []string
	m.startClientFreshFn = func(ctx context.Context, dir string) (*Client, error) {
		startedDirs = append(startedDirs, dir)
		return newSilentClient(), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	got, err := m.GetSession(ctx, 77, "/tmp")
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got == nil {
		t.Fatal("GetSession: expected session, got nil")
	}
	if len(startedDirs) != 1 || startedDirs[0] != "/tmp" {
		t.Fatalf("expected one client start for /tmp, got %v", startedDirs)
	}
}

// TestGetSessionDeadDetachedFallsBackToSpawn verifies that a detached process
// which died is not reused: the death retires it and the next prompt spawns.
func TestGetSessionDeadDetachedFallsBackToSpawn(t *testing.T) {
	m := NewManager("", nil, "", 2)
	m.startClientFreshFn = func(ctx context.Context, dir string) (*Client, error) {
		return newSilentClient(), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	chatID, dir := int64(42), "/tmp/proj"
	s := &Session{ChatID: chatID, Dir: dir, Status: "idle", Manager: m, ctx: ctx}
	m.sessions[chatID] = s
	if err := m.Detach(ctx, chatID); err != nil {
		t.Fatalf("Detach: %v", err)
	}
	// Simulate the detached process dying while it was idle.
	m.onProcessExit(s)
	if _, ok := m.detached[chatID]; ok {
		t.Fatal("onProcessExit: dead detached session should be removed from the pool")
	}
	got, err := m.GetSession(ctx, chatID, dir)
	if err != nil {
		t.Fatalf("GetSession after death: %v", err)
	}
	if got == s {
		t.Fatal("GetSession: dead detached session must not be reused")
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

func TestSessionEntryByPath(t *testing.T) {
	dir := t.TempDir()
	sessionsDir := filepath.Join(dir, "sessions")
	group := filepath.Join(sessionsDir, "--proj")
	if err := os.MkdirAll(group, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	projectDir := "/tmp/proj-path"
	path := filepath.Join(group, "sess-test.jsonl")
	writeFixtureSession(t, path, projectDir, 0)

	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(dir, "pibot-state.json"))

	// Not active.
	entry, err := m.SessionEntryByPath(path)
	if err != nil {
		t.Fatalf("SessionEntryByPath: %v", err)
	}
	if entry == nil {
		t.Fatalf("expected non-nil entry")
	}
	if entry.ID != "sess-test" {
		t.Fatalf("expected id sess-test, got %q", entry.ID)
	}
	if entry.Active {
		t.Fatalf("expected inactive entry")
	}

	// Active.
	m.overlay = map[int64]*ChatState{1: {Dir: projectDir, Session: path}}
	entry2, err := m.SessionEntryByPath(path)
	if err != nil {
		t.Fatalf("SessionEntryByPath: %v", err)
	}
	if entry2 == nil || !entry2.Active {
		t.Fatalf("expected active entry")
	}

	// Missing path.
	missing, err := m.SessionEntryByPath(filepath.Join(group, "does-not-exist.jsonl"))
	if err != nil {
		t.Fatalf("SessionEntryByPath: %v", err)
	}
	if missing != nil {
		t.Fatalf("expected nil for missing path")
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

type streamCall struct {
	draftID string
	block   *contract.Block
}

// TestStreamLifecycleReuseDraftID drives a run through the manager event bus and
// asserts the stream seam: start emits a non-zero draft id, updates and finalise
// reuse that same id, and a tool action arrives as a preformatted block.
func TestStreamLifecycleReuseDraftID(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetDetailStore(&DetailStore{levels: DetailLevels{Thinking: DetailFull, ToolAction: DetailFull}})

	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{Manager: m, ChatID: 42, ctx: context.Background()}

	// agent_start -> run_start on the output bus with a non-zero draft id.
	s.handleEvent(map[string]any{"type": "agent_start"})
	var startEv contract.Event
	select {
	case startEv = <-out:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for run_start event")
	}
	if startEv.Kind != contract.RunStart || chatIDOf(startEv) != 42 || string(startEv.Run) == "" || string(startEv.Run) == "0" {
		t.Fatalf("run_start = %+v, want kind=%v chat=%d draft=%q", startEv, contract.RunStart, 42, string(startEv.Run))
	}
	startDraftID := string(startEv.Run)

	// tool_execution_start -> one preformatted tool block reusing the draft id.
	s.handleEvent(map[string]any{"type": "tool_execution_start", "toolName": "read", "args": []any{}})
	var updates []streamCall
	for i := 0; i < 1; i++ {
		var ev contract.Event
		select {
		case ev = <-out:
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for run_block event %d", i)
		}
		if ev.Kind != contract.RunBlock {
			t.Fatalf("expected run_block, got %v", ev.Kind)
		}
		updates = append(updates, streamCall{draftID: string(ev.Run), block: ev.Block})
	}
	if len(updates) != 1 {
		t.Fatalf("expected 1 update (preformatted tool block), got %d", len(updates))
	}
	if updates[0].draftID != startDraftID || updates[0].block.Kind != contract.BlockToolCall {
		t.Fatalf("tool update draft/kind = %q/%v, want %q/%v", updates[0].draftID, updates[0].block.Kind, startDraftID, contract.BlockToolCall)
	}

	// agent_end -> finalise reusing the same draft id with the answer (no answer
	// heading is emitted anymore).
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
	var endEv contract.Event
	select {
	case endEv = <-out:
		if endEv.Kind != contract.RunEnd || string(endEv.Run) != startDraftID {
			t.Fatalf("run_end = %+v, want kind=%v draft=%q", endEv, contract.RunEnd, startDraftID)
		}
		if endEv.Text != "Final answer." {
			t.Fatalf("run_end text = %q, want %q", endEv.Text, "Final answer.")
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for run_end event")
	}
}

// TestStreamInterleavesLiveBlocks drives reasoning, a tool action, and the
// answer through the live message_update stream and asserts they surface in
// arrival order (blockquote, preformatted, paragraph) and that the answer is
// NOT appended a second time on finalise (empty finalise text).
// TestStreamInterleavesLiveBlocks drives reasoning, a tool action, and the
// answer through the live message_update stream and asserts they surface in
// arrival order (blockquote, preformatted, paragraph) and that the answer is
// NOT appended a second time on finalise (empty finalise text).
func TestStreamInterleavesLiveBlocks(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetDetailStore(&DetailStore{levels: DetailLevels{Thinking: DetailFull, ToolAction: DetailFull}})

	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{Manager: m, ChatID: 42, ctx: context.Background()}

	s.handleEvent(map[string]any{"type": "agent_start"})
	var startEv contract.Event
	select {
	case startEv = <-out:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for run_start event")
	}
	if startEv.Kind != contract.RunStart || string(startEv.Run) == "" {
		t.Fatalf("run_start = %+v, want kind=%v draft=%q", startEv, contract.RunStart, string(startEv.Run))
	}
	var updates []streamCall

	// Reasoning streams live: a delta then its end marker.
	s.handleEvent(map[string]any{
		"type": "message_update",
		"assistantMessageEvent": map[string]any{
			"type":         "thinking_delta",
			"contentIndex": float64(0),
			"delta":        "Let me think this through.",
		},
	})
	s.handleEvent(map[string]any{
		"type": "message_update",
		"assistantMessageEvent": map[string]any{
			"type":         "thinking_end",
			"contentIndex": float64(0),
		},
	})

	// A tool action arrives between reasoning and the answer.
	s.handleEvent(map[string]any{"type": "tool_execution_start", "toolName": "grep", "args": []any{}})

	// The answer streams live: a delta then its end marker.
	s.handleEvent(map[string]any{
		"type": "message_update",
		"assistantMessageEvent": map[string]any{
			"type":         "text_delta",
			"contentIndex": float64(0),
			"delta":        "The answer is 42.",
		},
	})
	s.handleEvent(map[string]any{
		"type": "message_update",
		"assistantMessageEvent": map[string]any{
			"type":         "text_end",
			"contentIndex": float64(0),
		},
	})

	// The live stream delivered thinking, tool, and answer blocks in arrival
	// order; collect them before the final answer heading arrives.
	for i := 0; i < 3; i++ {
		var ev contract.Event
		select {
		case ev = <-out:
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for run_block event %d", i)
		}
		if ev.Kind != contract.RunBlock {
			t.Fatalf("expected run_block, got %v", ev.Kind)
		}
		updates = append(updates, streamCall{draftID: string(ev.Run), block: ev.Block})
	}

	// agent_end: the answer was already streamed live, so the final outcome must
	// still carry the streamed answer text for the delivery stage (the bridge
	// finalises from the draft answer when one exists, and from this text
	// otherwise, so the final answer is never dropped).
	s.handleEvent(map[string]any{
		"type": "agent_end",
		"messages": []any{
			map[string]any{
				"role":       "assistant",
				"stopReason": "stop",
				"content": []any{
					map[string]any{"type": "text", "text": "The answer is 42."},
				},
			},
		},
	})
	var endEv contract.Event
	select {
	case endEv = <-out:
		if endEv.Kind != contract.RunEnd {
			t.Fatalf("expected run_end, got %v", endEv.Kind)
		}
		if endEv.Text != "The answer is 42." {
			t.Fatalf("run_end text = %q, want the streamed answer %q", endEv.Text, "The answer is 42.")
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for run_end event")
	}
	if len(updates) != 3 {
		t.Fatalf("expected 3 live updates, got %d: %+v", len(updates), updates)
	}
	if updates[0].block.Kind != contract.BlockThinking || updates[1].block.Kind != contract.BlockToolCall || updates[2].block.Kind != contract.BlockAnswer {
		t.Fatalf("unexpected update kinds: %+v", updates)
	}
}

// TestRunEndCarriesFinalAnswerTextWhenStreamedLive guards the final-answer
// delivery break: when the answer was streamed live through text_delta/text_end,
// the run-end outcome must still carry the streamed answer text so the delivery
// stage finalises and sends the final answer instead of dropping the run because
// the finalise text came up empty.
func TestRunEndCarriesFinalAnswerTextWhenStreamedLive(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetDetailStore(&DetailStore{levels: DetailLevels{Thinking: DetailFull, ToolAction: DetailFull}})

	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{Manager: m, ChatID: 42, ctx: context.Background()}

	s.handleEvent(map[string]any{"type": "agent_start"})
	select {
	case <-out:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for run_start event")
	}

	s.handleEvent(map[string]any{
		"type": "message_update",
		"assistantMessageEvent": map[string]any{
			"type":         "text_delta",
			"contentIndex": float64(0),
			"delta":        "The answer is 42.",
		},
	})
	s.handleEvent(map[string]any{
		"type": "message_update",
		"assistantMessageEvent": map[string]any{
			"type":         "text_end",
			"contentIndex": float64(0),
		},
	})

	s.handleEvent(map[string]any{
		"type": "agent_end",
		"messages": []any{
			map[string]any{
				"role":       "assistant",
				"stopReason": "stop",
				"content": []any{
					map[string]any{"type": "text", "text": "The answer is 42."},
				},
			},
		},
	})

	// The streamed answer flushes as a run_block, then agent_end surfaces the
	// terminal run_end outcome (no answer heading anymore).
	var endEv contract.Event
	select {
	case endEv = <-out:
		if endEv.Kind != contract.RunBlock {
			t.Fatalf("expected run_block, got %v", endEv.Kind)
		}
	}
	select {
	case endEv = <-out:
		if endEv.Kind != contract.RunEnd {
			t.Fatalf("expected run_end, got %v", endEv.Kind)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for run_end event")
	}
	if endEv.Text != "The answer is 42." {
		t.Fatalf("run_end text = %q, want the streamed final answer %q", endEv.Text, "The answer is 42.")
	}
}

// TestStreamReasoningFallbackNoDeltas covers runs whose message_update deltas
// never arrive: reasoning and the answer must still surface, reasoning as a
// blockquote ahead of the finalised answer.
// TestStreamReasoningFallbackNoDeltas covers runs whose message_update deltas
// never arrive: reasoning and the answer must still surface, reasoning as a
// blockquote ahead of the finalised answer.
func TestStreamReasoningFallbackNoDeltas(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetDetailStore(&DetailStore{levels: DetailLevels{Thinking: DetailFull, ToolAction: DetailFull}})

	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{Manager: m, ChatID: 42, ctx: context.Background()}

	s.handleEvent(map[string]any{"type": "agent_start"})
	var startEv contract.Event
	select {
	case startEv = <-out:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for run_start event")
	}
	if startEv.Kind != contract.RunStart {
		t.Fatalf("run_start = %+v, want kind=%v", startEv, contract.RunStart)
	}
	var updates []streamCall

	s.handleEvent(map[string]any{"type": "tool_execution_start", "toolName": "read", "args": []any{}})
	for i := 0; i < 1; i++ {
		var ev contract.Event
		select {
		case ev = <-out:
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for run_block event %d", i)
		}
		if ev.Kind != contract.RunBlock {
			t.Fatalf("expected run_block, got %v", ev.Kind)
		}
		updates = append(updates, streamCall{draftID: string(ev.Run), block: ev.Block})
	}

	s.handleEvent(map[string]any{
		"type": "agent_end",
		"messages": []any{
			map[string]any{
				"role": "assistant",
				"content": []any{
					map[string]any{"type": "thinking", "thinking": "Reasoning without live deltas."},
					map[string]any{"type": "text", "text": "Final answer."},
				},
			},
		},
	})

	var endEv contract.Event
	for i := 0; i < 1; i++ {
		select {
		case endEv = <-out:
			if endEv.Kind != contract.RunBlock {
				t.Fatalf("expected run_block, got %v", endEv.Kind)
			}
			updates = append(updates, streamCall{draftID: string(endEv.Run), block: endEv.Block})
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for run_block event %d", i)
		}
	}
	if len(updates) != 2 {
		t.Fatalf("expected 2 updates (tool, reasoning fallback), got %d: %+v", len(updates), updates)
	}
	if updates[0].block.Kind != contract.BlockToolCall {
		t.Fatalf("updates = %+v, want first update to be the tool call", updates)
	}
	if updates[1].block.Kind != contract.BlockThinking {
		t.Fatalf("updates = %+v, want second update to be the reasoning fallback thinking", updates)
	}
	var endEv2 contract.Event
	select {
	case endEv2 = <-out:
		if endEv2.Kind != contract.RunEnd {
			t.Fatalf("expected run_end, got %v", endEv2.Kind)
		}
		if endEv2.Text != "Final answer." {
			t.Fatalf("run_end text = %q, want %q", endEv2.Text, "Final answer.")
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for run_end event")
	}
}

// kinds returns the block kinds of a stream call slice, for failure messages.
func kinds(cs []streamCall) []string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		out = append(out, string(c.block.Kind))
	}
	return out
}

// TestFinishPublishesRunError verifies that a run which ended with an agent error
// publishes a first-class run error on the output bus instead of plain run end
// output, carrying the error text for the ui to surface to the user.
func TestFinishPublishesRunError(t *testing.T) {
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)
	s := &Session{ChatID: 5, Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background(), draftID: "7"}
	m.sessions[5] = s
	s.finish(map[string]any{"messages": []any{map[string]any{"role": "assistant", "stopReason": "error", "errorMessage": "boom"}}})
	select {
	case ev := <-out:
		if ev.Kind != contract.RunError || chatIDOf(ev) != 5 || ev.Text != "boom" {
			t.Fatalf("expected run error event, got %+v", ev)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for run error event")
	}
}

// TestOnProcessExitPublishesRunError verifies that a dead detached process
// surfaces as a run error on the output bus, so the ui answers the user with a
// plain message instead of a half-finished stream.
func TestOnProcessExitPublishesRunError(t *testing.T) {
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)
	s := &Session{ChatID: 9, Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background(), draftID: "3", detached: true}
	m.onProcessExit(s)
	select {
	case ev := <-out:
		if ev.Kind != contract.RunError || chatIDOf(ev) != 9 || ev.Text == "" {
			t.Fatalf("expected run error event, got %+v", ev)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for run error event")
	}
}

// TestStartClientRetriesAfterHungInstance guards the daemon bug where opening a
// session failed with a pi rpc timeout because a previous pi instance hung and
// was never replaced. The manager must stop the stuck client and start a fresh
// instance before giving up.
// TestOnProcessExitFinalizesRunningSession verifies that when the pi process
// exits while a session is still marked running, the manager finalises the run:
// it must leave the running state and publish the terminal run event, so the ui
// delivers the final answer instead of hanging on a stuck stream.
func TestOnProcessExitFinalizesRunningSession(t *testing.T) {
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)
	s := &Session{ChatID: 7, Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background(), draftID: "5"}
	m.sessions[7] = s
	m.onProcessExit(s)
	s.mu.Lock()
	status := s.Status
	s.mu.Unlock()
	if status != "idle" {
		t.Fatalf("status after process exit = %q, want %q", status, "idle")
	}
	select {
	case ev := <-out:
		if ev.Kind != contract.RunEnd || chatIDOf(ev) != 7 || string(ev.Run) != "5" {
			t.Fatalf("expected run_end event for draft %q, got %+v", "5", ev)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for run_end event")
	}
}

func TestStartClientRetriesAfterHungInstance(t *testing.T) {
	m := NewManager("", nil, "", 2)
	var starts int
	m.startClient = func(ctx context.Context, dir string) (*Client, error) {
		starts++
		// A wedged instance: the rpc call hangs until the client context timeout.
		return newSilentClient(), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	starts = 0
	if _, err := m.startLocked(ctx, 4242, "/tmp"); err == nil {
		t.Fatalf("startLocked: expected error when the instance never answers")
	}
	if starts != 2 {
		t.Fatalf("startLocked: expected 2 client starts (retry after hang), got %d", starts)
	}
}

// TestSwitchSessionRestartsWedgedClient guards the daemon bug where opening a
// session failed with a pi rpc timeout against a wedged live client: the manager
// must kill the stuck instance and retry the switch on a fresh one.
func TestSwitchSessionRestartsWedgedClient(t *testing.T) {
	m := NewManager("", nil, "", 2)
	var starts int
	m.startClient = func(ctx context.Context, dir string) (*Client, error) {
		starts++
		return newSilentClient(), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	m.sessions[4242] = &Session{ChatID: 4242, Dir: "/tmp", Status: "idle", Manager: m, ctx: ctx}
	m.sessions[4242].Client = newSilentClient()

	err := m.SwitchSession(ctx, 4242, "/tmp/sessions/test.jsonl")
	if err == nil {
		t.Fatalf("SwitchSession: expected error when client never answers")
	}
	if starts != 2 {
		t.Fatalf("SwitchSession: expected 2 fresh client starts after hang, got %d", starts)
	}
}

// TestAbortClearsStuckRunningStatus guards the state transition after a stop
// request: aborting a running session must clear the running marker, otherwise
// every later prompt is parked in the queue instead of reaching the engine.
func TestAbortClearsStuckRunningStatus(t *testing.T) {
	m := NewManager("", nil, "", 2)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	s := &Session{ChatID: 12, Dir: "/tmp", Status: "running", Manager: m, ctx: ctx}
	m.sessions[12] = s
	s.Client = newSilentClient()

	if err := m.Abort(ctx, 12); err == nil {
		t.Fatalf("Abort: expected error when the client never answers")
	}
	s.mu.Lock()
	status := s.Status
	s.mu.Unlock()
	if status != "idle" {
		t.Fatalf("status after abort = %q, want idle", status)
	}
}

// TestAgentEndAfterAbortStillFinalisesRun is the regression test for the
// "bot stops replying" bug: Abort clears the stuck running marker (so later
// prompts reach the engine instead of being parked), but the run that was
// stopped is still in flight and must be finalised when the agent ends. If
// finalise drops the terminal agent_end event because the status is already
// idle, the final answer never reaches the user and queued prompts never
// drain.
func TestAgentEndAfterAbortStillFinalisesRun(t *testing.T) {
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	// Status is already idle here: Abort cleared the running marker before the
	// agent process ended, so finalise must still treat agent_end as terminal.
	s := &Session{ChatID: 42, Dir: "/tmp", Status: "idle", Manager: m, ctx: context.Background(), draftID: "7"}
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

	var endEv contract.Event
	for i := 0; i < 2; i++ {
		select {
		case endEv = <-out:
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for run_end after abort: the final answer was dropped")
		}
		if endEv.Kind == contract.RunEnd {
			break
		}
	}
	if endEv.Kind != contract.RunEnd || string(endEv.Run) != "7" {
		t.Fatalf("run_end = %+v, want kind=%v draft=%q", endEv, contract.RunEnd, "7")
	}
	if endEv.Text != "Final answer." {
		t.Fatalf("run_end text = %q, want %q", endEv.Text, "Final answer.")
	}
}

// TestSendPromptRetriesWedgedClientInsteadOfParking guards the daemon bug where
// a prompt sent to a wedged pi instance was parked in the queue instead of
// replacing the stuck client and retrying: the user message never reached the
// engine and the chat stayed silent until a manual new session.
func TestSendPromptRetriesWedgedClientInsteadOfParking(t *testing.T) {
	m := NewManager("", nil, "", 2)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	s := &Session{ChatID: 77, Dir: "/tmp", Status: "idle", Manager: m, ctx: ctx}
	wedged := newSilentClient()
	m.sessions[77] = s
	s.Client = wedged
	m.startClient = func(ctx context.Context, dir string) (*Client, error) {
		return newSilentClient(), nil
	}

	if err := m.SendPrompt(ctx, 77, "/tmp", "hello", nil, nil); err != nil {
		t.Fatalf("SendPrompt: %v", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Client == wedged {
		t.Fatalf("SendPrompt parked the prompt on a wedged client instead of replacing it")
	}
}

// TestAgentBusRoutesAgentEventsIntoSessionDispatcher is the live wiring guard
// for the delivery break: the client event listener publishes raw agent events
// on the manager agent bus, and the session's dispatcher must receive them
// through the agentBus subscription on the session channel. Without that
// subscription the bus fans the events out to nobody, the run never reaches
// agent_end -> finish, and the answer the engine produced is never emitted as
// run_end for the deliver stage.
func TestAgentBusRoutesAgentEventsIntoSessionDispatcher(t *testing.T) {
	m := NewManager("", nil, "", 2)
	var client *Client
	m.startClientFreshFn = func(ctx context.Context, dir string) (*Client, error) {
		client = newSilentClient()
		return client, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	s, err := m.GetSession(ctx, 42, "/tmp")
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if client == nil {
		t.Fatal("GetSession: expected a client to be started for the session")
	}
	if s == nil || s.agentCh == nil {
		t.Fatalf("GetSession: session agentCh = %v, want a live channel", s.agentCh)
	}

	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	// Drive the agent's terminal event through the same seam the real client
	// uses — one protocol line reaching the client — so the manager listener
	// publishes on the agent bus, the session dispatcher drains the session
	// channel, and finish() emits run_end.
	client.DeliverLine(`{"type":"agent_end","messages":[{"role":"assistant","stopReason":"stop","content":[{"type":"text","text":"Final answer."}]}]}`)

	var ev contract.Event
	select {
	case ev = <-out:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for run_end on the output bus: agent event never reached the session dispatcher")
	}
	if ev.Kind != contract.RunEnd {
		t.Fatalf("event kind = %v, want %v", ev.Kind, contract.RunEnd)
	}
	if ev.Text != "Final answer." {
		t.Fatalf("run_end text = %q, want %q", ev.Text, "Final answer.")
	}
}

// TestSessionNameMarksShortenedName keeps the session label honest: a first
// message cut to the session-name limit reads as cut, and one that fits is
// returned unchanged.
func TestSessionNameMarksShortenedName(t *testing.T) {
	dir := t.TempDir()
	sessionsDir := filepath.Join(dir, "sessions")
	if err := os.MkdirAll(filepath.Join(sessionsDir, "--p"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeSession := func(name, firstMsg string) string {
		path := filepath.Join(sessionsDir, "--p", name)
		line := `{"cwd":"/tmp/p","type":"message","message":{"role":"user","content":[{"type":"text","text":"` + firstMsg + `"}]}}`
		if err := os.WriteFile(path, []byte(line+"\n"), 0o644); err != nil {
			t.Fatalf("write session %s: %v", name, err)
		}
		return path
	}
	// 39 runes then a space: the cut lands on the space, so the marker must not
	// carry doubled whitespace.
	longMsg := strings.Repeat("a", 39) + " " + strings.Repeat("b", 10)
	shortMsg := "short session title"

	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(filepath.Join(dir, "pibot-state.json"))
	m.overlay = map[int64]*ChatState{
		1: {Session: writeSession("long.jsonl", longMsg)},
		2: {Session: writeSession("short.jsonl", shortMsg)},
	}

	got := m.SessionName(1)
	want := strings.Repeat("a", 39) + "…"
	if got != want {
		t.Fatalf("SessionName of a shortened name = %q, want the shortened name marked: %q", got, want)
	}
	if got := m.SessionName(2); got != shortMsg {
		t.Fatalf("SessionName of a name that fits = %q, want it unchanged with no marker", got)
	}
}

// chatIDOf reads an output-bus event's conversation identity as the numeric chat id these
// fixtures key sessions by. The identity comes from a chat id the test itself passed in,
// so a parse failure here is a broken fixture, not a runtime case.
func chatIDOf(e contract.Event) int64 {
	id, _ := e.Conversation.Int64()
	return id
}

// TestIdleWindowComesFromTheCentrePolicy is the seam 5.1 opens: the harness still
// runs the timer, but the number and the decision are the centre's. If the harness
// kept its own copy of the window, this test would still pass while the rule had
// quietly stayed behind, so it checks both directions — the default the centre
// supplies, and a window asked for by the bridge reaching the harness unchanged.
func TestIdleWindowComesFromTheCentrePolicy(t *testing.T) {
	m := NewManager("/bin/false", nil, t.TempDir(), 8)
	if got, want := m.IdleWindow(), manager.DefaultIdleWindow; got != want {
		t.Fatalf("the harness applies %s, the centre's default is %s", got, want)
	}
	m.SetIdleTimeout(30 * time.Second)
	if got := m.IdleWindow(); got != 30*time.Second {
		t.Fatalf("a window of 30s reached the harness as %s", got)
	}
	// The centre's own rule about an unset number, seen through the harness rather
	// than only in the centre's tests: asking for no window must not mean hanging up
	// a session at once.
	m.SetIdleTimeout(0)
	if got := m.IdleWindow(); got != manager.DefaultIdleWindow {
		t.Fatalf("an unset window reached the harness as %s, want %s", got, manager.DefaultIdleWindow)
	}
}
