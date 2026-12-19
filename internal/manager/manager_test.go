package manager

import (
	"context"
	"errors"
	"fmt"
	"github.com/brom/pibot/internal/agent"
	agentpi "github.com/brom/pibot/internal/agent/pi"
	"github.com/brom/pibot/internal/contract"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

// TestTheCentreCarriesTheCommandsTheAgentAnsweredUnchanged is the shape row 16.8 left behind:
// the centre holds no command shape of its own, so what reaches the bridge is what the agent
// answered. A missing description stays missing and an unclassified command stays unclassified -
// the centre invents nothing on the way up.
func TestTheCentreCarriesTheCommandsTheAgentAnsweredUnchanged(t *testing.T) {
	answered := []agent.CommandSpec{
		{Name: "deploy", Description: "Deploy the service", Kind: "extension"},
		{Name: "skill:code-review", Kind: "skill"},
		{Name: "unclassified"},
	}
	m := NewManager("/bin/false", nil, "/tmp", 8)
	if err := m.SetAgentCommands(context.Background(), 7, answered); err != nil {
		t.Fatalf("SetAgentCommands: %v", err)
	}
	held, err := m.AgentCommands(context.Background(), 7)
	if err != nil {
		t.Fatalf("AgentCommands: %v", err)
	}
	if len(held) != 3 {
		t.Fatalf("the centre answered %d command(s), want one per spec the agent answered: %+v", len(held), held)
	}
	if held[0].Name != "deploy" || held[0].Description != "Deploy the service" || held[0].Kind != "extension" {
		t.Errorf("first command = %+v, want the agent's name, description and classification carried across", held[0])
	}
	if held[1].Description != "" {
		t.Errorf("second command = %+v, want a missing description carried as missing, not filled in", held[1])
	}
	if held[2].Kind != "" {
		t.Errorf("third command = %+v, want no classification invented where the agent named none", held[2])
	}
}
func TestSetAgentCommandsStoresForSelectedAgentKind(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 8)
	if err := m.SetAgentCommands(context.Background(), 42, []agent.CommandSpec{{Name: "deploy", Description: "Deploy", Kind: "extension"}}); err != nil {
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
	cached := len(m.agentCommands)
	m.agentCommandsMu.Unlock()
	if cached != 0 {
		t.Fatalf("AgentCommands cached %d project command set(s) for a chat with no live agent process: an answer given without a live agent process must not become the cached truth", cached)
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

// TestGetSessionAttachesPersistedSessionAfterRestart verifies that after a
// restart (empty in-memory session map) a chat with a persisted session in the
// overlay gets attached to that session instead of starting a fresh one.
func TestGetSessionAttachesPersistedSessionAfterRestart(t *testing.T) {
	m := NewManager("", nil, "", 2)
	m.bindings.Replace(map[int64]*ChatState{77: {Dir: "/tmp", Session: "/tmp/sess.jsonl"}})
	var switchedTo string
	m.switchSession = func(ctx context.Context, chatID int64, sessionPath string) error {
		switchedTo = sessionPath
		return nil
	}
	var startedDirs []string
	a := newFakeAgent(m, contract.ConversationIDFromInt64(77))
	a.raiseHook = func(_ contract.ConversationID, d string) { startedDirs = append(startedDirs, d) }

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
	if _, ok := m.sessions[convOf(77)]; !ok {
		t.Fatal("GetSession: expected session registered for chat 77")
	}
	if switchedTo != "/tmp/sess.jsonl" {
		t.Fatalf("expected persisted session /tmp/sess.jsonl, got %q", switchedTo)
	}
	if len(startedDirs) != 1 || startedDirs[0] != "/tmp" {
		t.Fatalf("expected single client start for dir /tmp, got %v", startedDirs)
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
	m.SetSessionRecords(agentpi.SessionStore{Dir: sessionsDir})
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

// TestReattachDetachedNoDoubleUnlock guards the daemon crash where Reattach
// reused a detached session: the detached-reuse branch unlocked m.mu manually
// while the function also deferred an unlock, producing a fatal
// "unlock of unlocked mutex" that took down the whole process.
func TestReattachDetachedNoDoubleUnlock(t *testing.T) {
	m := NewManager("/bin/false", nil, "/tmp", 2)
	chatID := int64(42)
	dir := "/tmp/proj"

	s := &Session{ConvID: contract.ConversationIDFromInt64(chatID), Dir: dir, Status: "idle"}
	m.sessions[contract.ConversationIDFromInt64(chatID)] = s

	// Detach moves the session into the detached pool — exactly the state that
	// triggered the double-unlock in Reattach.
	if err := m.Detach(context.Background(), chatID); err != nil {
		t.Fatalf("Detach: %v", err)
	}
	if _, ok := m.detached[contract.ConversationIDFromInt64(chatID)]; !ok {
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
	s := &Session{ConvID: contract.ConversationIDFromInt64(chatID), Dir: dir, Status: "idle", Manager: m, ctx: ctx}
	m.sessions[contract.ConversationIDFromInt64(chatID)] = s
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
	if _, ok := m.detached[contract.ConversationIDFromInt64(chatID)]; ok {
		t.Fatal("GetSession: detached session should have been promoted to active")
	}
}

// TestGetSessionSpawnsWhenNoDetachedSession verifies the fresh-chat path: with
// no detached process in play the manager spawns a new session.
func TestGetSessionSpawnsWhenNoDetachedSession(t *testing.T) {
	m := NewManager("", nil, "", 2)
	var startedDirs []string
	a := newFakeAgent(m, contract.ConversationIDFromInt64(77))
	a.raiseHook = func(_ contract.ConversationID, d string) { startedDirs = append(startedDirs, d) }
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
		t.Fatalf("expected one agent raised for /tmp, got %v", startedDirs)
	}
}

// TestGetSessionDeadDetachedFallsBackToSpawn verifies that a detached process
// which died is not reused: the death retires it and the next prompt spawns.
func TestGetSessionDeadDetachedFallsBackToSpawn(t *testing.T) {
	m := NewManager("", nil, "", 2)
	newFakeAgent(m, contract.ConversationIDFromInt64(42))
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	chatID, dir := int64(42), "/tmp/proj"
	s := &Session{ConvID: contract.ConversationIDFromInt64(chatID), Dir: dir, Status: "idle", Manager: m, ctx: ctx}
	m.sessions[contract.ConversationIDFromInt64(chatID)] = s
	if err := m.Detach(ctx, chatID); err != nil {
		t.Fatalf("Detach: %v", err)
	}
	// Simulate the detached process dying while it was idle.
	m.onProcessExit(s)
	if _, ok := m.detached[contract.ConversationIDFromInt64(chatID)]; ok {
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

// TestSessionByRefReportsOrRefuses is the centre half of asking about one session by the identity the
// store gave it: a record it holds is reported with what the core carries about it, a session a live
// conversation sits on is reported as the current one, and a record it does not hold is refused with the
// identity named rather than answered as a blank session. The listing half of this reading - which
// sessions a project holds, and in what order a reader walks them - moved to the screen that renders the
// listing (session_listing_order_test.go in the interface side's package), because ordering a list a person reads is not
// something the agent store promised.
func TestSessionByRefReportsOrRefuses(t *testing.T) {
	projectDir := filepath.Join(t.TempDir(), "project")
	storeDir := t.TempDir()
	record := writeSessionRecord(t, storeDir, "group-a", "2026-11-04T10-00-00-aaaa.jsonl", projectDir, "restart the screen work", "restart screen work")

	m := NewManager("/bin/false", nil, projectDir, 2)
	m.SetStateFile(filepath.Join(t.TempDir(), "pibot-state.json"))
	m.SetSessionRecords(agentpi.SessionStore{Dir: storeDir})

	meta, err := m.SessionByRef(context.Background(), agent.SessionRef(record))
	if err != nil {
		t.Fatalf("SessionByRef(%s): %v", record, err)
	}
	if string(meta.Ref) != record {
		t.Fatalf("SessionByRef reported ref %q, want the record path %s", meta.Ref, record)
	}
	if meta.Name != "restart screen work" {
		t.Fatalf("SessionByRef reported name %q, want the name the record carries", meta.Name)
	}
	if meta.FirstPrompt != "restart the screen work" {
		t.Fatalf("SessionByRef reported first prompt %q, want the first message the record carries", meta.FirstPrompt)
	}
	if meta.Dir != projectDir {
		t.Fatalf("SessionByRef reported dir %q, want %s", meta.Dir, projectDir)
	}
	if meta.Current {
		t.Fatal("SessionByRef reported a session no conversation is on as current")
	}

	// The same record once a conversation is on it: whether a session is current is the centre's own
	// knowledge, and it is also what protects that session from a deletion.
	m.bindings.Replace(map[int64]*ChatState{1: {Dir: projectDir, Session: record}})
	live, err := m.SessionByRef(context.Background(), agent.SessionRef(record))
	if err != nil {
		t.Fatalf("SessionByRef on a live session: %v", err)
	}
	if !live.Current {
		t.Fatal("the session a live conversation is on was not reported as current")
	}

	// A record this store does not hold is refused, with the identity the caller asked about named back.
	got, err := m.SessionByRef(context.Background(), agent.SessionRef(filepath.Join(storeDir, "group-a", "does-not-exist.jsonl")))
	if err == nil {
		t.Fatalf("SessionByRef on a record the store does not hold answered %+v, want a refusal", got)
	}
	if !strings.Contains(err.Error(), "does-not-exist") {
		t.Fatalf("the refusal says %q, want it to carry the identity it was asked about", err)
	}
}

// TestDeleteCompletedSessionsProtectsTheSessionALiveChatIsOn is the centre's own half of the delete
// (row 3.4 of layered-module-architecture): the caller names a project directory, and which records to
// spare is decided here, from the conversations this centre holds. The halves that belong to the reading -
// that a removal touches only the records of the directory it was told about, and that another project's
// record survives - are proven where that reading lives, in internal/agent/pi
// (TestDeleteFinishedKeepsWhatItIsToldToKeep).
func TestDeleteCompletedSessionsProtectsTheSessionALiveChatIsOn(t *testing.T) {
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
	m.SetSessionRecords(agentpi.SessionStore{Dir: sessionsDir})
	// Chat 1 is on a. Nobody hands this delete a set of records to spare.
	m.bindings.Replace(map[int64]*ChatState{1: {Dir: projectDir, Session: aPath}})

	removed, err := m.DeleteCompletedSessions(projectDir)
	if err != nil {
		t.Fatalf("DeleteCompletedSessions: %v", err)
	}
	if removed != 1 {
		t.Fatalf("DeleteCompletedSessions reported %d removed, want 1", removed)
	}
	if _, err := os.Stat(aPath); err != nil {
		t.Fatalf("the session a live chat is on was deleted: %v", err)
	}
	if _, err := os.Stat(bPath); !os.IsNotExist(err) {
		t.Fatalf("the finished session b should be gone, stat err = %v", err)
	}
	if _, err := os.Stat(otherPath); err != nil {
		t.Fatalf("a session of another project was removed: %v", err)
	}

	// A project with nothing finished reports nothing removed and removes nothing.
	kept, err := m.DeleteCompletedSessions(projectDir)
	if err != nil || kept != 0 {
		t.Fatalf("a second clear of the same project = %d, %v, want 0 and no error", kept, err)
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
	m.SetDetailStore(detailStoreWith(t, DetailFull, DetailFull))

	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{Manager: m, ConvID: convOf(42), ctx: context.Background()}

	// agent_start -> run_start on the output bus with a non-zero draft id.
	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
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
	s.feedHarnessEvent(map[string]any{"type": "tool_execution_start", "toolName": "read", "args": []any{}})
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
	s.feedHarnessEvent(map[string]any{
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
	m.SetDetailStore(detailStoreWith(t, DetailFull, DetailFull))

	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{Manager: m, ConvID: convOf(42), ctx: context.Background()}

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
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
	s.feedHarnessEvent(map[string]any{
		"type": "message_update",
		"assistantMessageEvent": map[string]any{
			"type":         "thinking_delta",
			"contentIndex": float64(0),
			"delta":        "Let me think this through.",
		},
	})
	s.feedHarnessEvent(map[string]any{
		"type": "message_update",
		"assistantMessageEvent": map[string]any{
			"type":         "thinking_end",
			"contentIndex": float64(0),
		},
	})

	// A tool action arrives between reasoning and the answer.
	s.feedHarnessEvent(map[string]any{"type": "tool_execution_start", "toolName": "grep", "args": []any{}})

	// The answer streams live: a delta then its end marker.
	s.feedHarnessEvent(map[string]any{
		"type": "message_update",
		"assistantMessageEvent": map[string]any{
			"type":         "text_delta",
			"contentIndex": float64(0),
			"delta":        "The answer is 42.",
		},
	})
	s.feedHarnessEvent(map[string]any{
		"type": "message_update",
		"assistantMessageEvent": map[string]any{
			"type":         "text_end",
			"contentIndex": float64(0),
		},
	})

	// The thought's growth crossed to the bus while its block was still open, ahead of the
	// finished block (the-growing-thought-reaches-the-draft-before-it-finishes).
	var growthEv contract.Event
	select {
	case growthEv = <-out:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for the thought's growth event")
	}
	if growthEv.Kind != contract.RunBlockGrowth {
		t.Fatalf("expected run_block_growth, got %v", growthEv.Kind)
	}
	if growthEv.Block == nil || growthEv.Block.Text != "Let me think this through." {
		t.Fatalf("the growth carried %+v, want the open thought's raw text", growthEv.Block)
	}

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
	s.feedHarnessEvent(map[string]any{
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
	m.SetDetailStore(detailStoreWith(t, DetailFull, DetailFull))

	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{Manager: m, ConvID: convOf(42), ctx: context.Background()}

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
	select {
	case <-out:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for run_start event")
	}

	s.feedHarnessEvent(map[string]any{
		"type": "message_update",
		"assistantMessageEvent": map[string]any{
			"type":         "text_delta",
			"contentIndex": float64(0),
			"delta":        "The answer is 42.",
		},
	})
	s.feedHarnessEvent(map[string]any{
		"type": "message_update",
		"assistantMessageEvent": map[string]any{
			"type":         "text_end",
			"contentIndex": float64(0),
		},
	})

	s.feedHarnessEvent(map[string]any{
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
	m.SetDetailStore(detailStoreWith(t, DetailFull, DetailFull))

	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{Manager: m, ConvID: convOf(42), ctx: context.Background()}

	s.feedHarnessEvent(map[string]any{"type": "agent_start"})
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

	s.feedHarnessEvent(map[string]any{"type": "tool_execution_start", "toolName": "read", "args": []any{}})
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

	s.feedHarnessEvent(map[string]any{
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
	s := &Session{ConvID: convOf(5), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background(), draftID: "7"}
	m.sessions[convOf(5)] = s
	s.feedHarnessEvent(map[string]any{"type": "agent_end", "messages": []any{map[string]any{"role": "assistant", "stopReason": "error", "errorMessage": "boom"}}})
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
	s := &Session{ConvID: convOf(9), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background(), draftID: "3", detached: true}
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
	s := &Session{ConvID: convOf(7), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background(), draftID: "5"}
	m.sessions[convOf(7)] = s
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

// TestTheCentreRaisesOneLiveAgentPerConversationAndKeepsNoSessionBehindAFailedRaise is the centre's half
// of the raising row 16.2 moved to the launcher: the centre asks for a live agent, hands the raise its
// door and its question host, and keeps no process of its own. What a fresh process that answers nothing
// costs - the readiness probe and the one retry - is now measured where it happens, as
// TestAFreshHarnessThatAnswersNoUsableReadIsRaisedOnceMoreAndThenGivenUpOn (internal/agent/pi/live_test.go:230);
// what is measured here is that the centre neither stores a session nor replaces an agent on its own.
func TestTheCentreRaisesOneLiveAgentPerConversationAndKeepsNoSessionBehindAFailedRaise(t *testing.T) {
	m := NewManager("", nil, "", 2)
	a := newFakeAgent(m, convOf(4242))
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	s, err := m.startLocked(ctx, 4242, "/tmp")
	if err != nil {
		t.Fatalf("startLocked: the raise was refused: %v", err)
	}
	if a.raises != 1 {
		t.Fatalf("startLocked asked for %d live agents, want exactly one", a.raises)
	}
	if !s.live {
		t.Fatal("a session whose agent was raised is not marked live")
	}
	if a.notices == nil || a.dialogHost == nil {
		t.Fatal("the raise was made without the door its notices come back through and the host its questions are answered by")
	}

	a.raiseErr = errors.New("this machine has no pi on it")
	if _, err := m.startLocked(ctx, 4343, "/tmp"); err == nil {
		t.Fatal("startLocked reported a session for a raise that was refused")
	}
	if _, ok := m.sessions[convOf(4343)]; ok {
		t.Fatal("a session whose agent could not be raised stands in the manager's map")
	}
	if a.revives != 0 {
		t.Fatalf("a refused raise led to %d revivals; the centre replaces nothing by itself", a.revives)
	}
}

// TestASwitchOntoAWedgedAgentIsRevivedOnceAndAskedAgain guards the daemon bug where opening a session
// failed with a timeout against a wedged live agent. The measurement stays this centre's - a timeout is
// the cause it licenses a replacement - and the replacement itself is the launcher's Revive, which is
// measured on its own side as TestTheLauncherReplacesAHarnessWithoutMovingItsDoor
// (internal/agent/pi/live_test.go:275).
func TestASwitchOntoAWedgedAgentIsRevivedOnceAndAskedAgain(t *testing.T) {
	m := NewManager("", nil, "", 2)
	a := newFakeAgent(m, convOf(4242))
	a.setErr = agent.ErrReadUnanswered
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	m.sessions[convOf(4242)] = &Session{ConvID: convOf(4242), Dir: "/tmp", Status: "idle", Manager: m, ctx: ctx, live: true}

	if err := m.SwitchSession(ctx, 4242, "/tmp/session.jsonl"); err == nil {
		t.Fatal("SwitchSession: expected the timeout of an agent that answers nothing")
	}
	if len(a.switched) != 2 {
		t.Fatalf("SwitchSession asked the agent %d times, want twice: once against the wedged one, once after the revival", len(a.switched))
	}
	if a.revives != 1 {
		t.Fatalf("a wedged agent was revived %d times, want exactly once", a.revives)
	}
}

// TestACutOfAStuckRunLeavesNoPromiseBehind is row 5's other half of a promise the old Abort made and
// this change takes away. The old one set the session idle by hand after asking pi to abort, so a chat
// could be called idle with its run still streaming, and the next prompt queued behind a run the bridge
// had already declared over. Now the label waits for the agent's own ending, and what replaces the old
// guarantee is this: a cut that never landed comes back with the agent's reason, so the drain says it
// could not end the turn instead of saying it did.
func TestACutOfAStuckRunLeavesNoPromiseBehind(t *testing.T) {
	m := NewManager("", nil, "", 2)
	// The cut is answered by the ports: the verdict says the agent never acknowledged it, and no harness is
	// raised to prove what a verdict does.
	ports := newFakeAgent(m, convOf(12))
	ports.cutErr = agentpi.ErrCutUnacknowledged
	m.setCutWait(Milliseconds(30))
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	s := &Session{ConvID: convOf(12), Dir: "/tmp", Status: "running", Manager: m, ctx: ctx}
	m.sessions[convOf(12)] = s
	s.live = true

	err := m.Abort(ctx, 12)
	if err == nil {
		t.Fatal("Abort: expected the cut's own reason when the agent never answers")
	}
}

// TestAgentEndAfterAbortStillFinalisesRun is the regression test for the
// "bot stops replying" bug: a session can stand idle while its run is still
// in flight, and the run must still be finalised when the agent ends. If
// finalise drops the terminal agent_end event because the status is already
// idle, the final answer never reaches the user and queued prompts never
// drain.
func TestAgentEndAfterAbortStillFinalisesRun(t *testing.T) {
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	// Status is already idle here: this is a run that ended on its own terms and the session was
	// settled before the terminal event was delivered, so finalise must still treat agent_end as
	// terminal and hand the answer to the reader.
	s := &Session{ConvID: convOf(42), Dir: "/tmp", Status: "idle", Manager: m, ctx: context.Background(), draftID: "7"}
	s.feedHarnessEvent(map[string]any{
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

// TestSendPromptReplacesAClientThatAnswersNoMore guards the promise that a prompt is not left
// waiting on a client which cannot answer it any more: the send comes back released with the
// reason, the session gets a client that can run the prompt, and the replacement happens
// exactly once. The release itself — a process that ended, a client that was retired — is
// pinned in internal/agent/pi; what is pinned here is what the bridge does when it sees one.
func TestSendPromptReplacesAClientThatAnswersNoMore(t *testing.T) {
	m := NewManager("", nil, "", 2)
	m.setAgentWait(Milliseconds(60))
	ctx := context.Background()

	a := newFakeAgent(m, convOf(77))
	// A process that ended answers nothing more, and that is one of the causes a prompt send acts on.
	a.answerErr = agentpi.ErrProcessGone
	a.refusal = agent.RefusalHarnessGone
	s := &Session{ConvID: convOf(77), Dir: "/tmp", Status: "idle", Manager: m, ctx: ctx, live: true}
	m.sessions[convOf(77)] = s

	if err := m.SendPrompt(ctx, 77, "/tmp", "hello", nil, nil); err != nil {
		t.Fatalf("SendPrompt: %v", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if a.revives != 1 {
		t.Fatalf("an agent that answers no more was revived %d times, want exactly once", a.revives)
	}
	if len(a.prompts) != 2 {
		t.Fatalf("the prompt was sent %d times, want twice: once against the dead agent, once against the fresh one", len(a.prompts))
	}
	if !s.live {
		t.Fatal("the session stayed on an agent that answers nothing")
	}
}

// TestSendPromptLeavesTheClientAloneWhenTheCallerGivesUp is the other half of the same rule,
// and the half that broke: the prompt response is written when preflight ends, a preflight can
// be an automatic context compaction, and a deadline that passes during one belongs to the
// caller, not to the client. Reading it as a wedged client replaced a healthy process, a
// compaction that was cut appends nothing to the session, and the fresh process started the
// same summarization from the beginning — measured in chat 123456789 as five «Context compacted»
// reports with no answer among them, and four summarizations thrown away.
func TestSendPromptLeavesTheClientAloneWhenTheCallerGivesUp(t *testing.T) {
	m := NewManager("", nil, "", 2)
	// The bound the agent is given sits far beyond the caller's deadline, so the only thing that
	// can end this wait is the caller — which is the case that used to burn a compaction.
	m.setAgentWait(Minutes(30))
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	a := newFakeAgent(m, convOf(77))
	// The wait ended because the caller walked away, which is none of the three causes: the agent is
	// simply still working, and this is the reading that used to burn a compaction.
	a.answerErr = context.DeadlineExceeded
	s := &Session{ConvID: convOf(77), Dir: "/tmp", Status: "idle", Manager: m, ctx: ctx, live: true}
	m.sessions[convOf(77)] = s

	// Whatever the caller makes of the failed send, the agent is not its business: it is
	// simply still working, and moving the session off it is what destroyed the work.
	_ = m.SendPrompt(ctx, 77, "/tmp", "hello", nil, nil)
	s.mu.Lock()
	defer s.mu.Unlock()
	if a.revives != 0 {
		t.Fatalf("a caller's deadline revived an agent that had done nothing wrong (%d times)", a.revives)
	}
	if !s.live {
		t.Fatal("the session was moved off an agent that is merely still working")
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
	a := newFakeAgent(m, convOf(42))
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	s, err := m.GetSession(ctx, 42, "/tmp")
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if a.raises != 1 {
		t.Fatalf("GetSession raised %d live agents, want one: nothing reaches the bus until the centre raises an agent for this conversation", a.raises)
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
	a.speakProtocol(t, convOf(42), `{"type":"agent_end","messages":[{"role":"assistant","stopReason":"stop","content":[{"type":"text","text":"Final answer."}]}]}`)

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
	m.SetSessionRecords(agentpi.SessionStore{Dir: sessionsDir})
	m.bindings.Replace(map[int64]*ChatState{
		1: {Session: writeSession("long.jsonl", longMsg)},
		2: {Session: writeSession("short.jsonl", shortMsg)},
	})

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
	if got, want := m.IdleWindow(), DefaultIdleWindow; got != want {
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
	if got := m.IdleWindow(); got != DefaultIdleWindow {
		t.Fatalf("an unset window reached the harness as %s, want %s", got, DefaultIdleWindow)
	}
}

// TestOnProcessExitEndsTheDraftOfARunThatAlreadySettled is the state the journal of 2026-11-14 19:27:54 shows
// absent. The run had already settled an second earlier (`emit run_end chat=123456789 draft="3"`), its answer was
// delivered, and the settled notice had opened a successor draft in the chat (`draft closed chat 123456789: "232"
// -> "233"`). Then the host exited — `onProcessExit chat=123456789 detached=false status="idle" draft="3"` — and
// onProcessExit returned at the "no run in flight" branch (manager.go:1007) with the draft mark still on the
// session and nothing published for it. The chat went on replaying that draft every 30 s for 4 min 3 s, and the
// manager kept reading the dead session twice, at 19:29:54 and 19:31:55, each read costing a two-minute rpc
// timeout. A run that settled is not a run whose draft can outlive its process.
func TestOnProcessExitEndsTheDraftOfARunThatAlreadySettled(t *testing.T) {
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)
	s := &Session{ConvID: convOf(11), Dir: "/tmp", Status: "idle", Manager: m, ctx: context.Background(), draftID: "3"}
	m.sessions[convOf(11)] = s
	m.onProcessExit(s)
	s.mu.Lock()
	draft := s.draftID
	status := s.Status
	s.mu.Unlock()
	if draft != "" {
		t.Fatalf("the session still carries draft %q after its process exited: every later reader of this session reads a draft that is not live, and %s", draft, "measured live at 19:29:54 and 19:31:55 with two pi rpc timeouts")
	}
	if status != "idle" {
		t.Fatalf("status = %q, want idle", status)
	}
	select {
	case ev := <-out:
		if ev.Kind != contract.RunEnd || chatIDOf(ev) != 11 || string(ev.Run) != "3" {
			t.Fatalf("expected the terminal run event for draft %q, got %+v", "3", ev)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no terminal event was published for the draft this chat kept replaying for 4 min 3 s")
	}
	// The session whose process is gone is let go rather than kept: the journal of the same act shows the
	// manager reading it twice after the exit, at 19:29:54 and 19:31:55, and each of those reads cost a
	// pi rpc timeout of about two minutes of the loop standing still.
	m.mu.Lock()
	kept := m.sessions[convOf(11)]
	m.mu.Unlock()
	if kept != nil {
		t.Fatalf("the dead session is still in the table, where the next stats read will wait two minutes on a process that is gone")
	}
}
