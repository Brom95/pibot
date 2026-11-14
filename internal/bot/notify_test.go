package bot

import (
	"bytes"
	"context"
	"fmt"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/telegram"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// delivered is one message the bot handed to the transport, with the mode the
// transport was asked to deliver it in. notify is the inverse of the wire flag
// disable_notification: notify == true means the message interrupts the user.
type delivered struct {
	text   string
	notify bool
	menu   bool
}

func plainDeliveries(ft *fakeTransport) []delivered {
	out := []delivered{}
	for _, p := range ft.plainSends {
		out = append(out, delivered{
			text:   p.text,
			notify: !p.disableNotif,
			menu:   len(p.markup) > 0,
		})
	}
	return out
}

// richTextOfBlocks renders every block of a rich message as plain text so a
// delivery can be recognized by what the Master would read.
func richTextOfBlocks(rm map[string]any) string {
	parts := []string{}
	for _, blk := range richBlocks(rm) {
		parts = append(parts, richTextOf(blk))
	}
	return strings.Join(parts, "\n")
}

// richDeliveries reports the real rich messages (ft.finalizes), not the drafts.
func richDeliveries(ft *fakeTransport) []delivered {
	out := []delivered{}
	for _, c := range ft.finalizes {
		out = append(out, delivered{
			text:   richTextOfBlocks(c.rm),
			notify: !c.disableNotif,
			menu:   hasInlineKeyboard(c.markup),
		})
	}
	return out
}

// hasInlineKeyboard reports whether a reply markup carries a keyboard, whatever
// shape the keyboard builder produced.
func hasInlineKeyboard(markup map[string]any) bool {
	if markup == nil {
		return false
	}
	v, ok := markup["inline_keyboard"]
	if !ok {
		return false
	}
	switch rows := v.(type) {
	case [][]map[string]any:
		return len(rows) > 0
	case []any:
		return len(rows) > 0
	}
	rendered := fmt.Sprint(v)
	return rendered != "" && rendered != "[]" && rendered != "<nil>"
}

// notifyingDeliveries is every message of the run/interaction that interrupts
// the user, plain and rich together, in delivery order.
func notifyingDeliveries(ft *fakeTransport) []delivered {
	out := []delivered{}
	for _, d := range append(plainDeliveries(ft), richDeliveries(ft)...) {
		if d.notify {
			out = append(out, d)
		}
	}
	return out
}

func describeDeliveries(ds []delivered) string {
	parts := []string{}
	for _, d := range ds {
		mode := "notify=false"
		if d.notify {
			mode = "notify=true"
		}
		menu := ""
		if d.menu {
			menu = ", keyboard"
		}
		text := d.text
		if len([]rune(text)) > 50 {
			text = string([]rune(text)[:50]) + "…"
		}
		parts = append(parts, "["+mode+menu+" "+text+"]")
	}
	if len(parts) == 0 {
		return "(no messages)"
	}
	return strings.Join(parts, " ")
}

func mustAllSilent(t *testing.T, ft *fakeTransport, what string) {
	t.Helper()
	for _, d := range notifyingDeliveries(ft) {
		t.Errorf("%s: message delivered with a notification: [notify=true %q]", what, d.text)
	}
}

// TestCommandReplyArrivesSilently covers the slash-command surface: a reply to a
// command the Master just typed must not interrupt him.
func TestCommandReplyArrivesSilently(t *testing.T) {
	ctx := context.Background()
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft}

	if err := b.HandleInfo(ctx, &telegram.TelegramMessage{Chat: telegram.TelegramChat{ID: 42}}); err != nil {
		t.Fatalf("HandleInfo: %v", err)
	}
	plain := plainDeliveries(ft)
	if len(plain) == 0 {
		t.Fatalf("/info delivered no message")
	}
	if !strings.Contains(plain[0].text, "Working dir") {
		t.Fatalf("/info delivered %q, want the working directory reply", plain[0].text)
	}
	mustAllSilent(t, ft, "slash command reply")

	// /logs with an unreadable log file is a command reply too.
	ft2 := &fakeTransport{}
	b2 := &Bot{cfg: &config.Config{LogFile: "/definitely-not-a-log-file-pibot-test.log"}, tg: ft2}
	if err := b2.HandleLogs(ctx, &telegram.TelegramMessage{Chat: telegram.TelegramChat{ID: 42}}); err != nil {
		t.Fatalf("HandleLogs: %v", err)
	}
	if len(plainDeliveries(ft2)) == 0 {
		t.Fatalf("/logs delivered no message")
	}
	mustAllSilent(t, ft2, "/logs failure reply")
}

// TestMenuAndScreenDeliveriesArriveSilently covers every inline-keyboard surface:
// the message must arrive silently with the same keyboard attached.
func TestMenuAndScreenDeliveriesArriveSilently(t *testing.T) {
	ctx := context.Background()
	dir := "/home/user/project"
	h := &stubAgent{
		dirs: []string{dir},
		sessions: []agent.SessionMeta{
			{Ref: agent.SessionRef(dir + "/20261031-120000-abcdef1234567890.jsonl"), Current: true},
		},
	}

	t.Run("rich menu", func(t *testing.T) {
		ft := &fakeTransport{}
		agentStub3 := h
		b := &Bot{cfg: &config.Config{WorkingDir: dir}, tg: ft}
		wireAllPorts(b, agentStub3)
		rows := []tui.Row{tui.Row{tui.Button{Text: "📁 project", CallbackData: tui.DirActionCallback(dir), StylePrimary: true}}}
		if err := b.SendRichMenu(ctx, 42, "Choose a project:", rows); err != nil {
			t.Fatalf("SendRichMenu: %v", err)
		}
		rich := richDeliveries(ft)
		if len(rich) != 1 {
			t.Fatalf("rich menu deliveries = %d, want 1: %s", len(rich), describeDeliveries(rich))
		}
		if !rich[0].menu {
			t.Fatalf("rich menu delivered without an inline keyboard: %s", describeDeliveries(rich))
		}
		mustAllSilent(t, ft, "rich menu screen")
	})

	t.Run("markup submenu", func(t *testing.T) {
		ft := &fakeTransport{}
		agentStub4 := h
		b := &Bot{cfg: &config.Config{WorkingDir: dir}, tg: ft}
		wireAllPorts(b, agentStub4)
		keyboard := tui.BuildInlineKeyboard([]tui.Row{tui.Row{tui.Button{Text: "📊 Tokens", CallbackData: "detail:0", StylePrimary: true}}})
		if err := b.SendMarkup(ctx, 42, "Statusline:", keyboard); err != nil {
			t.Fatalf("SendMarkup: %v", err)
		}
		plain := plainDeliveries(ft)
		if len(plain) != 1 || !plain[0].menu {
			t.Fatalf("submenu deliveries = %s, want one message carrying the keyboard", describeDeliveries(plain))
		}
		mustAllSilent(t, ft, "statusline submenu")
	})

	t.Run("session list screen", func(t *testing.T) {
		ft := &fakeTransport{}
		agentStub5 := h
		b := &Bot{cfg: &config.Config{WorkingDir: dir}, tg: ft}
		wireAllPorts(b, agentStub5)
		if err := b.SendSessionList(ctx, 42, dir, 0, nil); err != nil {
			t.Fatalf("SendSessionList: %v", err)
		}
		// A menu screen goes out as a rich message now (every-menu-redrawn-in-its-message, decision 3), so
		// the delivery this test is about is in the rich channel. What it checks is unchanged: one message,
		// its controls on it, and silent.
		plain := richDeliveries(ft)
		if len(plain) == 0 {
			t.Fatalf("session list delivered no message")
		}
		if !plain[0].menu {
			t.Fatalf("session list delivered without a keyboard: %s", describeDeliveries(plain))
		}
		mustAllSilent(t, ft, "session list screen")
	})

	t.Run("project management screen", func(t *testing.T) {
		ft := &fakeTransport{}
		agentStub6 := h
		b := &Bot{cfg: &config.Config{WorkingDir: dir}, tg: ft}
		wireAllPorts(b, agentStub6)
		if err := b.SendManageMenu(ctx, 42, dir, nil); err != nil {
			t.Fatalf("SendManageMenu: %v", err)
		}
		plain := richDeliveries(ft)
		if len(plain) == 0 {
			t.Fatalf("manage menu delivered no message")
		}
		if !plain[0].menu {
			t.Fatalf("manage menu delivered without a keyboard: %s", describeDeliveries(plain))
		}
		mustAllSilent(t, ft, "project management screen")
	})

	t.Run("project list screen", func(t *testing.T) {
		ft := &fakeTransport{}
		agentStub7 := h
		b := &Bot{cfg: &config.Config{WorkingDir: dir, TelegramProjectRoot: dir}, tg: ft}
		wireAllPorts(b, agentStub7)
		if err := b.SendProjectList(ctx, 42, dir, 0, nil); err != nil {
			t.Fatalf("SendProjectList: %v", err)
		}
		if len(ft.finalizes) == 0 {
			t.Fatalf("project list delivered no rich message: %s", describeDeliveries(plainDeliveries(ft)))
		}
		mustAllSilent(t, ft, "project list screen")
	})
}

// TestInterfaceFailureDeliveriesArriveSilently covers the empty-state and failure
// strings the interface produces when a screen cannot be built.
func TestInterfaceFailureDeliveriesArriveSilently(t *testing.T) {
	ctx := context.Background()

	t.Run("unreadable directory", func(t *testing.T) {
		ft := &fakeTransport{}
		agentStub8 := &stubAgent{}
		b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft}
		wireAllPorts(b, agentStub8)
		if err := b.SendDirBrowser(ctx, 42, "/definitely-not-a-directory-pibot-test", nil); err != nil {
			t.Fatalf("SendDirBrowser: %v", err)
		}
		plain := plainDeliveries(ft)
		if len(plain) != 1 || !strings.Contains(plain[0].text, "Failed to read directory") {
			t.Fatalf("deliveries = %s, want the directory failure message", describeDeliveries(plain))
		}
		mustAllSilent(t, ft, "directory failure message")
	})

	t.Run("empty project list", func(t *testing.T) {
		ft := &fakeTransport{}
		agentStub9 := &stubAgent{}
		b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft}
		wireAllPorts(b, agentStub9)
		if err := b.SendProjectList(ctx, 42, "/home/user/project", 0, nil); err != nil {
			t.Fatalf("SendProjectList: %v", err)
		}
		// The empty list is this screen with its own two controls, and a screen goes out rich now
		// (every-menu-redrawn-in-its-message, decision 3), so the empty-state words are read out of the
		// rich message the screen reached the chat in.
		plain := richDeliveries(ft)
		if len(plain) == 0 || !strings.Contains(plain[0].text, "No projects yet") {
			t.Fatalf("deliveries = %s, want the empty-state message", describeDeliveries(plain))
		}
		mustAllSilent(t, ft, "empty project list message")
	})
}

// TestStoppedRunDeliversInterimSilentlyAndAcknowledgesNotifying is the run-side
// guard: what the user already saw arrives silently, and the stop acknowledgement
// is the run's one notifying message.
func TestStoppedRunDeliversInterimSilentlyAndAcknowledgesNotifying(t *testing.T) {
	ctx := context.Background()
	ft := &fakeTransport{}
	h := &stubAgent{}
	agentStub10 := h
	b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft, drafts: map[int64]*tui.Draft{}}
	wireAllPorts(b, agentStub10)

	b.draftMu.Lock()
	b.drafts[42] = &tui.Draft{HeldAnswer: "💬 half an answer the Master already read"}
	b.draftMu.Unlock()

	if err := b.stopRun(ctx, 42); err != nil {
		t.Fatalf("stopRun: %v", err)
	}
	notifying := notifyingDeliveries(ft)
	if len(notifying) != 1 {
		t.Fatalf("stopped run notifying deliveries = %s, want exactly one - the stop acknowledgement", describeDeliveries(append(plainDeliveries(ft), richDeliveries(ft)...)))
	}
	if !strings.Contains(unescapeTelegram(notifying[0].text), "🛑 Останавливаю") {
		t.Fatalf("the notifying delivery is %q, want the stop acknowledgement", notifying[0].text)
	}
	found := false
	for _, d := range append(plainDeliveries(ft), richDeliveries(ft)...) {
		if strings.Contains(d.text, "half an answer") {
			found = true
			if d.notify {
				t.Errorf("preserved draft content was delivered with a notification: %s", describeDeliveries([]delivered{d}))
			}
		}
	}
	if !found {
		t.Fatalf("stopped run dropped the draft content the user had already seen: %s", describeDeliveries(append(plainDeliveries(ft), richDeliveries(ft)...)))
	}
}

// TestAgentErrorNotifiesOnlyForALiveRun pins the terminal-message half of the
// policy: an agent error that catches a live run is that run's notifying message,
// and on a run the Master stopped the acknowledgement already notified.
func TestAgentErrorNotifiesOnlyForALiveRun(t *testing.T) {
	ctx := context.Background()

	t.Run("live run", func(t *testing.T) {
		ft := &fakeTransport{}
		agentStub11 := &stubAgent{}
		b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft}
		wireAllPorts(b, agentStub11)
		b.StreamErrorHandler(ctx, 42, "process exploded")
		notifying := notifyingDeliveries(ft)
		if len(notifying) != 1 || !strings.Contains(notifying[0].text, "process exploded") {
			t.Fatalf("live run error deliveries = %s, want exactly one notifying error message", describeDeliveries(append(plainDeliveries(ft), richDeliveries(ft)...)))
		}
	})

	t.Run("stopped run", func(t *testing.T) {
		ft := &fakeTransport{}
		agentStub12 := &stubAgent{}
		b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft}
		wireAllPorts(b, agentStub12)
		b.markRunStopped(42)
		b.StreamErrorHandler(ctx, 42, "process exploded")
		all := append(plainDeliveries(ft), richDeliveries(ft)...)
		if len(all) == 0 {
			t.Fatalf("stopped run error delivered nothing")
		}
		if len(notifyingDeliveries(ft)) != 0 {
			t.Fatalf("stopped run error deliveries = %s, want none notifying - the stop acknowledgement already notified", describeDeliveries(all))
		}
	})
}

// TestExactlyOneNotifyingDeliveryAcrossCommandAndRun pins the whole-interaction
// budget: a command reply plus the run it triggered interrupts exactly once.
func TestExactlyOneNotifyingDeliveryAcrossCommandAndRun(t *testing.T) {
	ctx := context.Background()
	ft := &fakeTransport{}
	agentStub13 := &stubAgent{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft}
	wireAllPorts(b, agentStub13)

	if err := b.HandleInfo(ctx, &telegram.TelegramMessage{Chat: telegram.TelegramChat{ID: 42}}); err != nil {
		t.Fatalf("HandleInfo: %v", err)
	}
	b.sendAnswerBlocks(ctx, 42, "💬 the final answer", true)

	all := append(plainDeliveries(ft), richDeliveries(ft)...)
	notifying := notifyingDeliveries(ft)
	if len(notifying) != 1 {
		t.Fatalf("interaction deliveries = %s, want exactly one notifying message - the final answer", describeDeliveries(all))
	}
	if !strings.Contains(notifying[0].text, "the final answer") {
		t.Fatalf("the notifying delivery is %q, want the final answer", notifying[0].text)
	}
}

// TestNotifyModeIsLogged makes the delivery mode observable, because Telegram's
// own response to a send carries no notification field.
func TestNotifyModeIsLogged(t *testing.T) {
	ctx := context.Background()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	ft := &fakeTransport{}
	agentStub14 := &stubAgent{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft}
	wireAllPorts(b, agentStub14)

	if err := b.Send(ctx, 42, "a silent interface reply"); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if err := b.SendRichMenu(ctx, 42, "Choose a project:", []tui.Row{tui.Row{tui.Button{Text: "📁 project", CallbackData: tui.DirActionCallback("/home/user/project"), StylePrimary: true}}}); err != nil {
		t.Fatalf("SendRichMenu: %v", err)
	}
	b.sendAnswerBlocks(ctx, 42, "💬 the final answer", true)
	b.StreamErrorHandler(ctx, 42, "process exploded")

	logged := buf.String()
	for _, want := range []string{"notify=false", "notify=true"} {
		if !strings.Contains(logged, want) {
			t.Errorf("bot log does not name the delivery mode %q; log was:\n%s", want, logged)
		}
	}
}

// TestRunStopReasonIsClassifiedInAgentVocabulary is the rule behind the outcome
// wording: "stop" is what the live agent reports for a finished run (25/25 runs in
// the last 24h), and anything the bridge cannot recognise is treated as an
// interruption, never as a finished answer.
func TestRunStopReasonIsClassifiedInAgentVocabulary(t *testing.T) {
	cases := []struct {
		name       string
		stopReason string
		text       string
		want       runOutcome
	}{
		{"finished answer", "stop", "the answer body", outcomeNormal},
		{"agent synthesized stop line", "stop", "partial work\n🛑 Generation stopped.", outcomeStopped},
		{"no reason at all", "", "partial work", outcomeInterrupted},
		{"unknown reason", "connection_lost", "partial work", outcomeInterrupted},
	}
	for _, c := range cases {
		if got := classifyRunStop(c.stopReason, c.text); got != c.want {
			t.Errorf("%s: classifyRunStop(%q, %q) = %v, want %v", c.name, c.stopReason, c.text, got, c.want)
		}
	}
}

// TestStoppedRunKeepsOneNotifyingLineAndNoSynthesizedMarker is the Master's 16:11
// case: the stop acknowledgement stays the run's one notifying message, the
// synthesized "🛑 Generation stopped." system line is not delivered as an answer,
// and no notifying partial answer follows.
func TestStoppedRunKeepsOneNotifyingLineAndNoSynthesizedMarker(t *testing.T) {
	ctx := context.Background()
	ft := &fakeTransport{}
	agentStub15 := &stubAgent{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft, drafts: map[int64]*tui.Draft{}, bufferStates: map[int64]*tui.BufferWindow{}, batches: map[int64]*tui.BatchRun{}, stoppedChats: map[int64]bool{}}
	wireAllPorts(b, agentStub15)

	b.draftMu.Lock()
	b.drafts[42] = &tui.Draft{DraftID: "d42", HeldAnswer: "💬 half an answer the Master already read"}
	b.draftMu.Unlock()

	if err := b.stopRun(ctx, 42); err != nil {
		t.Fatalf("stopRun: %v", err)
	}
	b.StreamFinaliseHandler(ctx, 42, "half an answer\n🛑 Generation stopped.", "stop")

	notify := notifyingDeliveries(ft)
	if len(notify) != 1 {
		t.Fatalf("stopped run notifying deliveries = %s, want exactly one - the stop outcome line", describeDeliveries(append(plainDeliveries(ft), richDeliveries(ft)...)))
	}
	for _, d := range notify {
		if strings.Contains(d.text, "Generation stopped") {
			t.Fatalf("the synthesized system marker was delivered as an answer: %q", d.text)
		}
	}
	seen := false
	for _, d := range append(plainDeliveries(ft), richDeliveries(ft)...) {
		if strings.Contains(d.text, "half an answer") {
			seen = true
			if d.notify {
				t.Fatalf("the partial answer notified on top of the stop outcome: %q", d.text)
			}
		}
	}
	if !seen {
		t.Fatal("the partial answer was not delivered as visible content")
	}
}

// TestInterruptedRunDeliversContentSilentlyThenOneInterruptingLine is the Master's
// 17:04 case: the accumulated part survives as visible content, and one plain
// notifying line says the run was interrupted - with no leftover system marker and
// no notifying partial answer after it.
func TestInterruptedRunDeliversContentSilentlyThenOneInterruptingLine(t *testing.T) {
	ctx := context.Background()
	ft := &fakeTransport{}
	agentStub16 := &stubAgent{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft, drafts: map[int64]*tui.Draft{}, bufferStates: map[int64]*tui.BufferWindow{}, batches: map[int64]*tui.BatchRun{}, stoppedChats: map[int64]bool{}}
	wireAllPorts(b, agentStub16)

	b.draftMu.Lock()
	b.drafts[43] = &tui.Draft{DraftID: "d43", LiveAnswer: "💬 the streamed part"}
	b.draftMu.Unlock()
	b.bufferMu.Lock()
	b.bufferStates[43] = &tui.BufferWindow{WindowStart: time.Now(), Blocks: []map[string]any{{"type": "text", "text": "accumulated interim work"}}}
	b.bufferMu.Unlock()
	b.deliveryWindows.Set(contract.ConversationIDFromInt64(43), true)

	b.StreamFinaliseHandler(ctx, 43, "the unfinished part", "")

	notify := notifyingDeliveries(ft)
	if len(notify) != 1 {
		t.Fatalf("interrupted run notifying deliveries = %s, want exactly one interruption line", describeDeliveries(append(plainDeliveries(ft), richDeliveries(ft)...)))
	}
	if !strings.Contains(strings.ToLower(notify[0].text), "interrupt") {
		t.Fatalf("interruption outcome line = %q, want a plain interruption line", notify[0].text)
	}
	for _, d := range notify {
		if strings.Contains(d.text, "the unfinished part") {
			t.Fatalf("the partial answer was notified instead of delivered as content: %q", d.text)
		}
	}
	found := false
	for _, d := range append(plainDeliveries(ft), richDeliveries(ft)...) {
		if d.notify {
			continue
		}
		if strings.Contains(d.text, "accumulated interim work") || strings.Contains(d.text, "the unfinished part") {
			found = true
		}
	}
	if !found {
		t.Fatal("the accumulated content was not delivered silently")
	}
}

// TestFinishedRunSaysNothingAboutInterruption keeps a normal answer intact.
func TestFinishedRunSaysNothingAboutInterruption(t *testing.T) {
	ctx := context.Background()
	ft := &fakeTransport{}
	agentStub17 := &stubAgent{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft, drafts: map[int64]*tui.Draft{}, bufferStates: map[int64]*tui.BufferWindow{}, batches: map[int64]*tui.BatchRun{}, stoppedChats: map[int64]bool{}}
	wireAllPorts(b, agentStub17)

	b.StreamStartHandler(ctx, 44)
	b.StreamFinaliseHandler(ctx, 44, "the finished answer", "stop")

	notify := notifyingDeliveries(ft)
	if len(notify) != 1 || !strings.Contains(notify[0].text, "the finished answer") {
		t.Fatalf("finished run notifying deliveries = %s, want the answer once", describeDeliveries(append(plainDeliveries(ft), richDeliveries(ft)...)))
	}
	for _, d := range append(plainDeliveries(ft), richDeliveries(ft)...) {
		if strings.Contains(strings.ToLower(d.text), "interrupt") {
			t.Fatalf("a finished run talked about interruption: %q", d.text)
		}
	}
}
