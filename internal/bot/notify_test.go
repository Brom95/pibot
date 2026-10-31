package bot

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/pi"
	"github.com/brom/pibot/internal/telegram"
	"github.com/brom/pibot/internal/telegram/ui"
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
	b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft, pi: nil}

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
	b2 := &Bot{cfg: &config.Config{LogFile: "/definitely-not-a-log-file-pibot-test.log"}, tg: ft2, pi: nil}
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
	h := &fakeHarness{
		dirs: []string{dir},
		sessions: []pi.SessionEntry{
			{ID: "20261031-120000-abcdef1234567890", Path: dir + "/20261031-120000-abcdef1234567890.jsonl", Active: true},
		},
	}

	t.Run("rich menu", func(t *testing.T) {
		ft := &fakeTransport{}
		b := &Bot{cfg: &config.Config{WorkingDir: dir}, tg: ft, pi: h}
		rows := []ui.Row{ui.Row{ui.Button{Text: "📁 project", CallbackData: ui.DirActionCallback(dir), StylePrimary: true}}}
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
		b := &Bot{cfg: &config.Config{WorkingDir: dir}, tg: ft, pi: h}
		keyboard := ui.BuildInlineKeyboard([]ui.Row{ui.Row{ui.Button{Text: "📊 Tokens", CallbackData: "detail:0", StylePrimary: true}}})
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
		b := &Bot{cfg: &config.Config{WorkingDir: dir}, tg: ft, pi: h}
		if err := b.SendSessionList(ctx, 42, dir, 0); err != nil {
			t.Fatalf("SendSessionList: %v", err)
		}
		plain := plainDeliveries(ft)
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
		b := &Bot{cfg: &config.Config{WorkingDir: dir}, tg: ft, pi: h}
		if err := b.SendManageMenu(ctx, 42, dir); err != nil {
			t.Fatalf("SendManageMenu: %v", err)
		}
		plain := plainDeliveries(ft)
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
		b := &Bot{cfg: &config.Config{WorkingDir: dir, TelegramProjectRoot: dir}, tg: ft, pi: h}
		if err := b.SendProjectList(ctx, 42, dir, 0); err != nil {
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
		b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft, pi: &fakeHarness{}}
		if err := b.SendDirBrowser(ctx, 42, "/definitely-not-a-directory-pibot-test"); err != nil {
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
		b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft, pi: &fakeHarness{}}
		if err := b.SendProjectList(ctx, 42, "/home/user/project", 0); err != nil {
			t.Fatalf("SendProjectList: %v", err)
		}
		plain := plainDeliveries(ft)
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
	h := &fakeHarness{}
	b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft, pi: h, drafts: map[int64]*draftState{}}

	b.draftMu.Lock()
	b.drafts[42] = &draftState{heldAnswer: "💬 half an answer the Master already read"}
	b.draftMu.Unlock()

	if err := b.stopRun(ctx, 42); err != nil {
		t.Fatalf("stopRun: %v", err)
	}
	notifying := notifyingDeliveries(ft)
	if len(notifying) != 1 {
		t.Fatalf("stopped run notifying deliveries = %s, want exactly one - the stop acknowledgement", describeDeliveries(append(plainDeliveries(ft), richDeliveries(ft)...)))
	}
	if !strings.Contains(notifying[0].text, "Stopping agent") {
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
		b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft, pi: &fakeHarness{}}
		b.StreamErrorHandler(ctx, 42, "process exploded")
		notifying := notifyingDeliveries(ft)
		if len(notifying) != 1 || !strings.Contains(notifying[0].text, "process exploded") {
			t.Fatalf("live run error deliveries = %s, want exactly one notifying error message", describeDeliveries(append(plainDeliveries(ft), richDeliveries(ft)...)))
		}
	})

	t.Run("stopped run", func(t *testing.T) {
		ft := &fakeTransport{}
		b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft, pi: &fakeHarness{}}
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
	b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft, pi: &fakeHarness{}}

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
	b := &Bot{cfg: &config.Config{WorkingDir: "/home/user/project"}, tg: ft, pi: &fakeHarness{}}

	if err := b.Send(ctx, 42, "a silent interface reply"); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if err := b.SendRichMenu(ctx, 42, "Choose a project:", []ui.Row{ui.Row{ui.Button{Text: "📁 project", CallbackData: ui.DirActionCallback("/home/user/project"), StylePrimary: true}}}); err != nil {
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
