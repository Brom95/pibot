package telegram

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// richDump renders everything the bridge put on Telegram as one searchable string.
func richDump(ft *fakeTransport) string {
	parts := []string{}
	for _, c := range ft.finalizes {
		parts = append(parts, fmt.Sprintf("%v", c.rm))
	}
	for _, c := range ft.drafts {
		parts = append(parts, fmt.Sprintf("%v", c.rm))
	}
	for _, m := range ft.editedRichMessages {
		parts = append(parts, fmt.Sprintf("%v", m))
	}
	return strings.Join(parts, " | ")
}

// restarterHarness is the manager door the operator command reaches. It counts what it was
// asked for, can refuse, and can report what the ledger looked like at the moment it was
// asked -- which is how a test proves the answer went out before the restart.
type restarterHarness struct {
	resumingHarness
	requests int
	err      error
	openAt   func() int
	opens    []int
}

func (h *restarterHarness) RequestServiceRestart(ctx context.Context) error {
	h.requests++
	if h.openAt != nil {
		h.opens = append(h.opens, h.openAt())
	}
	return h.err
}

// restartBot builds a bridge and hands it the door the composition root would hand it. In the running
// program that door is built in package main and reaches the rebuild mechanism there; here it is an
// adapter over the test harness, so a test can count requests and make the door refuse. The bridge
// itself never builds one.
func restartBot(t *testing.T, h allPorts) *Bot {
	t.Helper()
	b, _ := newReconcileBot(t, h)
	if restarter, ok := h.(manager.ServiceRestarter); ok {
		b.SetRestartDoor(testRestartDoor{restarter: restarter})
	}
	return b
}

// testRestartDoor is a test-only adapter: it turns a harness that answers RequestServiceRestart into
// the door the bridge is handed.
type testRestartDoor struct {
	restarter manager.ServiceRestarter
}

func (d testRestartDoor) RequestRestart(ctx context.Context, cause contract.StopCause) error {
	return d.restarter.RequestServiceRestart(ctx)
}

// dispatchChat hands the bridge one private text update, the way the poll loop would.
func dispatchChat(b *Bot, text string) {
	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{
		UpdateID: 1,
		Message: &telegram.TelegramMessage{
			ID:   9,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			From: &telegram.TelegramUser{ID: 42},
			Date: 1,
			Text: text,
		},
	})
}

// A restart asked for when nothing is in flight is issued, and the bridge issues it itself:
// no prompt is sent, no run is opened, no draft is written for it.
func TestARestartCommandWithNothingInFlightRestartsNow(t *testing.T) {
	h := &restarterHarness{}
	b := restartBot(t, h)
	b.runs.OpenRun(chatRef(42), "ref")
	b.runs.CloseRun(chatRef(42))

	dispatchChat(b, "/restart")

	if h.requests != 1 {
		t.Fatalf("a restart asked for over an idle bridge: %d requests", h.requests)
	}
	if len(h.prompts) != 0 {
		t.Fatalf("the restart command was handed to the agent as a prompt: %+v", h.prompts)
	}
	writes := chatWrites(b.tg.(*fakeTransport))
	if len(writes) != 1 || !strings.Contains(strings.ToLower(writes[0]), "restart") {
		t.Fatalf("the chat got %d lines and none of them said what was started: %+v", len(writes), writes)
	}
	if len(b.runs.OpenRuns()) != 0 {
		t.Fatalf("the restart command opened a run of its own: %+v", b.runs.OpenRuns())
	}
}

// The command is an online command: Telegram shows it in the contextual menu for both the
// home state and a bound session, and it is deduplicated the way every bridge command is.
func TestTheRestartCommandIsRegisteredInTheMenu(t *testing.T) {
	cases := []struct {
		name    string
		harness allPorts
	}{
		{"no session bound", &stubAgent{}},
		{"session bound", &stubAgent{lastDir: "/tmp/some-project"}},
		{"the agent offers the same name", &stubAgent{lastDir: "/tmp/some-project", agentCommands: []agent.CommandSpec{{Name: "restart", Description: "agent's own"}}}},
	}
	for _, tc := range cases {
		ft := &fakeTransport{}
		agentStub := tc.harness
		b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
		wireAllPorts(b, agentStub)
		if err := b.applyMenuCommands(context.Background(), 42); err != nil {
			t.Fatalf("%s: applyMenuCommands: %v", tc.name, err)
		}
		// The offer is written to every scope a chat resolves (menu_scope_test.go), so "registered once"
		// means once inside each menu the bridge wrote - and the check is run on each of them, because a menu
		// that carries /restart in one scope and not in another is the invisible-menu defect again.
		for _, set := range ft.setCommands {
			if len(set) > telegram.MenuCommandsMax {
				t.Fatalf("%s: the menu grew past the Telegram entry limit: %d", tc.name, len(set))
			}
			count := 0
			for _, c := range set {
				if c.Command == "restart" {
					count++
				}
			}
			if count == 0 {
				t.Fatalf("%s: /restart is not part of the registered menu", tc.name)
			}
			if count > 1 {
				t.Fatalf("%s: /restart is registered more than once in one menu: %d", tc.name, count)
			}
		}
	}
}

// A chat the bridge does not answer cannot restart the service.
func TestARestartFromAChatTheBridgeDoesNotAnswerIssuesNothing(t *testing.T) {
	h := &restarterHarness{}
	b := restartBot(t, h)
	b.cfg.TelegramAllowedUserID = 4242

	if err := b.HandleUpdate(context.Background(), &telegram.TelegramUpdate{
		UpdateID: 1,
		Message: &telegram.TelegramMessage{
			ID:   9,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			From: &telegram.TelegramUser{ID: 77},
			Date: 1,
			Text: "/restart",
		},
	}); err != nil {
		t.Fatalf("HandleUpdate: %v", err)
	}
	if h.requests != 0 {
		t.Fatalf("an unauthorised chat restarted the service: %d requests", h.requests)
	}
	if writes := chatWrites(b.tg.(*fakeTransport)); len(writes) != 0 {
		t.Fatalf("the unauthorised chat was answered: %+v", writes)
	}
}

// The restart is never issued into a live run. The answer is delivered, the run's record
// closes, and only then does the restart go out -- the opposite of the drain burning its
// window because a run was blocked on the restart it was asking for.
func TestARestartWaitsForTheAnswerAndThenFollows(t *testing.T) {
	h := &restarterHarness{openAt: func() int { return 0 }}
	b := restartBot(t, h)
	opened := false
	h.openAt = func() int {
		if opened {
			return len(b.runs.OpenRuns())
		}
		return -1
	}

	b.runs.OpenRun(chatRef(42), "session-ref-1")
	opened = true

	// The run is live: its draft exists, the operator asks while the agent is working,
	// and only then does the run report its end.
	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.RunStart,
		Conversation: contract.ConversationIDFromInt64(42),
		Run:          contract.RunRef("draft-1"),
		Cause:        contract.StopCause(""),
	})

	dispatchChat(b, "/restart")
	if h.requests != 0 {
		t.Fatalf("the restart was issued into a run in flight: %d requests", h.requests)
	}

	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.RunEnd,
		Conversation: contract.ConversationIDFromInt64(42),
		Text:         "the answer the Master was waiting for",
		Cause:        contract.StopCause("end_turn"),
	})

	if h.requests != 1 {
		t.Fatalf("the restart did not follow the settled run: %d requests", h.requests)
	}
	if len(h.opens) != 1 || h.opens[0] != 0 {
		t.Fatalf("the restart was issued while the run was still open in the ledger: %+v", h.opens)
	}
	if !strings.Contains(richDump(b.tg.(*fakeTransport)), "Master was waiting for") {
		t.Fatalf("the answer did not reach the chat before the restart: %s", richDump(b.tg.(*fakeTransport)))
	}
}

// A run the bridge gave up on is still a settle point: the restart the operator asked for
// is issued after the bridge has said what it stopped doing, not before it.
func TestARestartWaitsForAGivenUpRunToo(t *testing.T) {
	h := &restarterHarness{}
	b := restartBot(t, h)
	b.runs.OpenRun(chatRef(42), "") // a run with no session reference to return to

	dispatchChat(b, "/restart")
	if h.requests != 0 {
		t.Fatalf("the restart was issued into a run still on the record: %d", h.requests)
	}

	b.ReconcileRuns(context.Background())

	if h.requests != 1 {
		t.Fatalf("the restart did not follow the run the bridge gave up on: %d", h.requests)
	}
	writes := chatWrites(b.tg.(*fakeTransport))
	joined := strings.Join(writes, " | ")
	if !strings.Contains(joined, "stopped trying") {
		t.Fatalf("the run was given up on silently before the restart: %+v", writes)
	}
}

// One request is one restart, however many times it is asked for.
func TestTwoRestartRequestsAreOneRestart(t *testing.T) {
	h := &restarterHarness{}
	b := restartBot(t, h)
	b.runs.OpenRun(chatRef(42), "session-ref-1")

	dispatchChat(b, "/restart")
	dispatchChat(b, "/restart")

	if h.requests != 0 {
		t.Fatalf("a request was issued into a run in flight: %d", h.requests)
	}
	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.RunEnd,
		Conversation: contract.ConversationIDFromInt64(42),
		Text:         "settled",
		Cause:        contract.StopCause("end_turn"),
	})
	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.RunEnd,
		Conversation: contract.ConversationIDFromInt64(42),
		Text:         "settled again",
		Cause:        contract.StopCause("end_turn"),
	})
	if h.requests != 1 {
		t.Fatalf("the pending restart fired more than once: %d requests", h.requests)
	}
}

// A request that arrives while the process is already shutting down is dropped, not queued
// for a settle that will never come.
func TestARestartAskedDuringShutdownIsDropped(t *testing.T) {
	h := &restarterHarness{}
	b := restartBot(t, h)
	b.BeginDrain()

	dispatchChat(b, "/restart")

	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.RunEnd,
		Conversation: contract.ConversationIDFromInt64(42),
		Text:         "settled during shutdown",
		Cause:        contract.StopCause("end_turn"),
	})
	if h.requests != 0 {
		t.Fatalf("a restart was issued while the bridge was already draining: %d", h.requests)
	}
}

// When the restart cannot be issued, the chat is told and the bridge keeps running: no
// self-termination, no retry loop on every settled run.
func TestARefusedRestartIsToldAndNotRetried(t *testing.T) {
	h := &restarterHarness{err: errors.New("no transient unit could be started")}
	b := restartBot(t, h)

	dispatchChat(b, "/restart")

	if h.requests != 1 {
		t.Fatalf("the restart was not attempted: %d", h.requests)
	}
	writes := chatWrites(b.tg.(*fakeTransport))
	joined := strings.ToLower(strings.Join(writes, " | "))
	if !strings.Contains(joined, "not") || !strings.Contains(joined, "restart") {
		t.Fatalf("the chat was not told the restart was not issued: %+v", writes)
	}

	b.runs.OpenRun(chatRef(42), "session-ref-1")
	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.RunEnd,
		Conversation: contract.ConversationIDFromInt64(42),
		Text:         "settled",
		Cause:        contract.StopCause("end_turn"),
	})
	if h.requests != 1 {
		t.Fatalf("a refused restart is retried on every settled run: %d", h.requests)
	}
}

// No run is given the means to restart the process that owns it. The rebuild-and-restart
// path exists only in the runner file; no prompt composition, menu text or agent-facing
// surface carries it anywhere else.
func TestNoRunIsOfferedTheRestartPath(t *testing.T) {
	// Nothing in these directories is allowed to carry the path: the mechanism lives at the
	// composition root (restart.go in package main) and the bridge reaches it only through the door it
	// was handed.
	allowed := map[string]bool{}
	sentinels := []string{"install.sh", "systemd-run", "systemctl"}

	for _, dir := range []string{".", "../../manager"} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read %s: %v", dir, err)
		}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			rel := filepath.Join(dir, name)
			if allowed[name] {
				continue
			}
			src, err := os.ReadFile(rel)
			if err != nil {
				t.Fatalf("read %s: %v", rel, err)
			}
			for i, line := range strings.Split(string(src), "\n") {
				// A comment may name the deployment path without handing it to anyone: only
				// what the code itself can reach is what a run could reach.
				if strings.HasPrefix(strings.TrimSpace(line), "//") {
					continue
				}
				for _, s := range sentinels {
					if strings.Contains(line, s) {
						t.Fatalf("%s:%d hands the restart path to something other than the runner: %s", rel, i+1, strings.TrimSpace(line))
					}
				}
			}
		}
	}
}

// failedPromptHarness is a manager that cannot take the message at all, so the record the
// bridge opened for it closes without a run ever starting.
type failedPromptHarness struct {
	*restarterHarness
}

func (h *failedPromptHarness) SendPrompt(ctx context.Context, chatID int64, dir string, text string, images []agent.Image, attachments []string) error {
	return errors.New("the manager could not take the message")
}

// A prompt that never became a run still closes the record it opened, and that is a settle
// point: the restart the operator asked for is issued there rather than waiting for a run end
// that will never arrive.
func TestAPromptThatNeverBecameARunIsStillASettlePointForARestart(t *testing.T) {
	inner := &restarterHarness{}
	h := &failedPromptHarness{restarterHarness: inner}
	b := restartBot(t, h)
	b.runs.OpenRun(chatRef(42), "")

	dispatchChat(b, "/restart")
	if inner.requests != 0 {
		t.Fatalf("the restart was issued into a run still on the record: %d", inner.requests)
	}

	dispatchChat(b, "continue the work")

	if inner.requests != 1 {
		t.Fatalf("the restart did not follow the record that closed without a run: %d", inner.requests)
	}
	if got := len(b.runs.OpenRuns()); got != 0 {
		t.Fatalf("the record is still open after a prompt that never became a run: %d", got)
	}
}

// What the composition root's door says when the deployment recorded no directory a rebuild can
// happen in, quoted here so the chat-facing half of that refusal is tested where the chat is: a
// bridge whose door refuses tells the chat it refused, in the words the door used, and never announces
// a restart that could not happen.
const unrebuildableDirReason = " carries no install.sh, so it is not a rebuild directory"

// A bridge whose door refuses because the recorded directory cannot rebuild passes that refusal
// through to the chat. Nothing is started, and no unit is left failing in the user's session manager.
func TestAProjectWithNoUsableRebuildDirectoryIsRefusedToTheChat(t *testing.T) {
	plain := t.TempDir()
	b := restartBot(t, &restarterHarness{err: errors.New(plain + unrebuildableDirReason)})

	dispatchChat(b, "/restart")

	writes := chatWrites(b.tg.(*fakeTransport))
	joined := strings.ToLower(strings.Join(writes, " | "))
	if !strings.Contains(joined, "not issued") {
		t.Fatalf("the chat was not told the restart was refused: %+v", writes)
	}
	// The reason is checked in the words the door used, not byte for byte: what the bridge
	// sends is Telegram-escaped text, and a punctuation mark in a sentence arrives escaped.
	if !strings.Contains(joined, "install") || !strings.Contains(joined, "rebuild directory") {
		t.Fatalf("the refusal did not carry the door's own reason: %+v", writes)
	}
	if units := restartUnitsFor(t, plain); units != "" {
		t.Fatalf("a unit was started for a rebuild directory that cannot rebuild: %s", units)
	}
}

// restartUnitsFor asks systemd whether any transient restart unit carrying this directory in
// its command line exists. A refusal that means what it says leaves none.
func restartUnitsFor(t *testing.T, dir string) string {
	t.Helper()
	out, err := exec.Command("systemctl", "--user", "list-units", "--all", "--no-pager", "pibot-restart-*").CombinedOutput()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, dir) {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

// The exact shape of both poisonings of the Master's daemon configuration: a bridge built over hand-made
// settings with no allowed user handles one private text update, and the path it takes
// (registerAllowedUserFrom → the store the wiring would hand) is where a write could begin. The runtime
// file the deployment reads must be left exactly as it was. This bridge was built with no store at all,
// which is the same refusal the settings package gave for settings never loaded from a file: the id is
// remembered for this process, nothing is written, and the update still stands.
func TestAChatUpdateCannotRewriteTheRuntimeConfiguration(t *testing.T) {
	dir := t.TempDir()
	runtimeFile := filepath.Join(dir, "pibot.json")
	seeded := []byte(`{"workingDir":"/media/brom/storage/Projects/personal","stateFile":"` +
		filepath.Join(dir, "pibot-state.json") + `","telegramAllowedUserId":0}`)
	if err := os.WriteFile(runtimeFile, seeded, 0o600); err != nil {
		t.Fatalf("seed the runtime file: %v", err)
	}
	t.Setenv("PI_CONFIG_FILE", runtimeFile)

	h := &restarterHarness{}
	b := restartBot(t, h)
	if b.cfg.TelegramAllowedUserID > 0 {
		t.Fatalf("the harness configuration already has an allowed user, so the test proves nothing")
	}

	dispatchChat(b, "a message from a user the bridge has not seen")

	got, err := os.ReadFile(runtimeFile)
	if err != nil {
		t.Fatalf("read the runtime file back: %v", err)
	}
	if !bytes.Equal(got, seeded) {
		t.Fatalf("handling a chat update rewrote the runtime configuration:\n%s", got)
	}
}
