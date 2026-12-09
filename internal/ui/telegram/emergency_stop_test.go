package telegram

// emergency_stop_for_runs_rows_3_4_5_8_tests — the interface half of an emergency stop.
//
// Rows 3, 4, 5 and 8 of emergency-stop-for-runs all live in this bridge, and each is a claim about a
// different layer crossing, so they are tested apart:
//
//   - row 3: a stop command against a chat whose run is in flight reaches the stop path;
//   - row 4: the reader's stop and reboot reach this bridge on the working side that does not wait for a
//     run, whichever of their two shapes they arrived in;
//   - row 5: the line the chat reads names which of the four things the stop turned out to be, and what
//     became of what the reader had already seen;
//   - row 8: the start screen carries both emergency controls, and each shape of each control reaches the
//     one handler that owns it.
//
// What is deliberately not asserted here is the wording in full. Package internal/ui/telegram owns the
// sentences and tests them sentence by sentence; these tests name the parts that tell one outcome from
// another, because that is the bridge's decision — which fact, not which words.

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/telegram"
	"strings"
	"testing"
)

// emergencyBridge is a bridge with an agent side and nothing else wired: enough for a stop request to
// reach the centre's cut and come back as a fact, which is what every test here needs.
func emergencyBridge(t *testing.T, h *stubAgent) (*Bot, *fakeTransport) {
	t.Helper()
	ft := &fakeTransport{}
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp/some-project"}, tg: ft}
	wireAllPorts(b, h)
	return b, ft
}

// dispatchCallback hands the bridge one inline press, the way the poll loop would.
func dispatchCallback(b *Bot, data string) {
	b.handleUpdate(context.Background(), &telegram.TelegramUpdate{
		UpdateID: 2,
		Callback: &telegram.TelegramCallbackQuery{
			ID:   "1",
			Data: data,
			Message: &telegram.TelegramMessage{
				ID:   7,
				Chat: telegram.TelegramChat{ID: 42, Type: "private"},
				Date: 1,
			},
		},
	})
}

func callbackUpdate(data string) *telegram.TelegramUpdate {
	return &telegram.TelegramUpdate{
		UpdateID: 2,
		Callback: &telegram.TelegramCallbackQuery{ID: "1", Data: data},
	}
}

func messageUpdate(text string) *telegram.TelegramUpdate {
	return &telegram.TelegramUpdate{
		UpdateID: 1,
		Message: &telegram.TelegramMessage{
			ID:   9,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			From: &telegram.TelegramUser{ID: 42},
			Date: 1,
			Text: text,
		},
	}
}

func editedUpdate(text string) *telegram.TelegramUpdate {
	u := messageUpdate(text)
	u.Message = nil
	u.EditedMessage = &telegram.TelegramMessage{
		ID:   9,
		Chat: telegram.TelegramChat{ID: 42, Type: "private"},
		From: &telegram.TelegramUser{ID: 42},
		Date: 2,
		Text: text,
	}
	return u
}

// TestAnEmergencyControlIsNeverHandedTheSideThatWaitsForARun is rows 3 and 4's mechanism in one place.
//
// The prompt side of this daemon parks inside the send that waits for a run to answer, so an update
// handed to that side is an update that waits for the run. The reader of 2026-11-06 pressed stop five
// times and the run kept going for 4 min 18.7 s more; whatever else that was, a stop that queued behind
// the run it was typed to end was part of it.
//
// Both grammars of both controls must reach the fast side — typed as a command, in an edited message, and
// as the tap on the button — and the controls nobody is waiting on must keep the slower side, where a
// press cannot delay an answer.
func TestAnEmergencyControlIsNeverHandedTheSideThatWaitsForARun(t *testing.T) {
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}}

	must := map[string]*telegram.TelegramUpdate{
		"a typed /stop":            messageUpdate("/stop"),
		"a typed /stop with text":  messageUpdate("/stop now"),
		"an edited /stop":          editedUpdate("/stop"),
		"a typed /reboot":          messageUpdate("/reboot"),
		"an edited /reboot":        editedUpdate("/reboot"),
		"a tap on the stop button": callbackUpdate("nav:action:stop"),
		"a tap on the reboot":      callbackUpdate("nav:action:reboot"),
		// From reader-text-steers-the-run row 4.1, /restart joins them: it is a command the bridge answers
		// itself, and every one of those is recognised before a lane is chosen. This does not loosen what row
		// 2 of this change promised about /restart waiting for the run's settle - that waiting is the restart
		// door's doing (restart.go in this package, firePendingRestart), not a lane's, and restart_test.go holds
		// it. A control worked at once that asks for a restart at the settle is what the reader wanted in the
		// first place; a control that had to queue for it is the stand-off this row was written about.
		"a typed /restart": messageUpdate("/restart"),
		// The rule that was already here, kept in place by the same predicate: an answer to a question the
		// agent asked belongs to the fast side, because the run that asked it can only end once the answer
		// is worked out.
		"a press answering a question": callbackUpdate(DialogCallbackPrefix + "x"),
	}
	for what, u := range must {
		if !b.controlLaneUpdate(u) {
			t.Fatalf("%s was left on the side that waits for the run it is asking to end", what)
		}
	}

	mayNot := map[string]*telegram.TelegramUpdate{
		"a prompt":            messageUpdate("run the tests"),
		"a settings press":    callbackUpdate("nav:action:detail"),
		"a project press":     callbackUpdate("nav:action:add"),
		"nothing at all":      {},
		"a bare stop string":  messageUpdate("stop"),
		"a stop inside a run": messageUpdate("please /stop the whole idea of the test suite"),
	}
	for what, u := range mayNot {
		if b.controlLaneUpdate(u) {
			t.Fatalf("%s was pulled onto the fast side, where a control that is not waiting on anything can delay an answer", what)
		}
	}
}

// TestAStopAgainstAChatWhoseRunIsInFlightReachesTheStop is row 3. The run being in flight is the normal
// case, not the edge: the reader types /stop precisely while the agent is working. The stop is not handed
// to the agent as a prompt, it reaches the centre's cut, and the chat is told which stop it got.
func TestAStopAgainstAChatWhoseRunIsInFlightReachesTheStop(t *testing.T) {
	h := &stubAgent{cutOutcome: contract.RunStopAcknowledged}
	b, ft := emergencyBridge(t, h)
	b.runs.OpenRun(chatRef(42), "ref")

	dispatchChat(b, "/stop")

	if len(h.abortedChats) != 1 || h.abortedChats[0] != 42 {
		t.Fatalf("the stop never reached the centre's cut: %v", h.abortedChats)
	}
	if h.lastCutWhy == "" {
		t.Fatalf("the cut was asked without saying why, and the centre carries that reason to the run's record")
	}
	if len(h.promptCalls) != 0 {
		t.Fatalf("the stop was handed to the agent as a prompt and will arrive after the run's own turn: %+v", h.promptCalls)
	}
	if len(ft.sentTexts) != 1 || unescapeTelegram(ft.sentTexts[0]) != stopNoticeAcknowledged {
		t.Fatalf("the chat read %v, want the one line that names the stop", ft.sentTexts)
	}
}

// TestAStopNoticeNamesWhichOfTheFourStopsHappened is row 5's central claim. The four outcomes are four
// different facts about the world, and a chat shown the same words for all four has learned nothing —
// least of all in the one case where what it needs to learn is that the run may still be going.
func TestAStopNoticeNamesWhichOfTheFourStopsHappened(t *testing.T) {
	cases := []struct {
		outcome     contract.RunStopOutcome
		wantSnippet string
		why         string
	}{
		{contract.RunStopAcknowledged, "accepted the stop", "the agent took the cut"},
		{contract.RunStopUnacknowledged, "did not confirm", "the cut went out and nothing answered it"},
		{contract.RunStopNothingInFlight, "nothing to stop", "there was no run to cut"},
		{contract.RunStopRefused, "refused to stop", "the agent said no"},
	}
	for _, tc := range cases {
		h := &stubAgent{cutOutcome: tc.outcome, cutReason: "I cannot drop this"}
		b, ft := emergencyBridge(t, h)

		dispatchChat(b, "/stop")

		if len(ft.sentTexts) != 1 {
			t.Fatalf("%s: the chat got %d lines, want one: %+v", tc.why, len(ft.sentTexts), ft.sentTexts)
		}
		line := unescapeTelegram(ft.sentTexts[0])
		if !strings.Contains(line, tc.wantSnippet) {
			t.Fatalf("%s: the line reads %q, which does not say %q", tc.why, line, tc.wantSnippet)
		}
		if tc.outcome == contract.RunStopRefused {
			// The agent's own reason travels into the line unchanged: showing what the agent said is not
			// this interface improving on it.
			if !strings.Contains(line, "I cannot drop this") {
				t.Fatalf("a refusal reached the chat without the reason the agent gave: %q", line)
			}
		}
		// And no outcome may be worded as a verdict about the run having ended — the bridge has asked and
		// heard, nothing more, and package internal/ui/telegram holds the same rule over the table itself.
		for _, forbidden := range []string{"stopped.", "finished", "completed", "the run ended"} {
			if strings.Contains(line, forbidden) {
				t.Fatalf("%s: the line states the run ended (%q): %q", tc.why, forbidden, line)
			}
		}
	}
}

// TestAStopNoticeSaysWhatBecameOfWhatTheReaderHadAlreadySeen is row 5's second clause. A stop sends a
// message, and a message makes an open draft disappear: what the reader had read in the draft either
// became a real message or it did not, and the line has to say which. Only when it did.
func TestAStopNoticeSaysWhatBecameOfWhatTheReaderHadAlreadySeen(t *testing.T) {
	kept := &stubAgent{cutOutcome: contract.RunStopUnacknowledged}
	bKept, ftKept := emergencyBridge(t, kept)
	// A draft the reader had already read: the held answer is what he saw streaming and what a stop would
	// otherwise throw away, since any message this bridge sends closes a draft.
	bKept.drafts = map[int64]*Draft{42: {DraftID: "d42", HeldAnswer: "💬 half of the answer the reader had already seen"}}

	dispatchChat(bKept, "/stop")

	line := strings.Join(unchanged(ftKept), " | ")
	if !strings.Contains(line, "draft") {
		t.Fatalf("a draft the reader had read disappeared under the stop notice and the line hides it: %q", line)
	}

	empty := &stubAgent{cutOutcome: contract.RunStopUnacknowledged}
	bEmpty, ftEmpty := emergencyBridge(t, empty)
	bEmpty.drafts = map[int64]*Draft{42: {DraftID: "d42"}}

	dispatchChat(bEmpty, "/stop")

	line = strings.Join(unchanged(ftEmpty), " | ")
	if strings.Contains(line, "draft") {
		t.Fatalf("a chat with nothing in its draft was told a draft became a message: %q", line)
	}
}

// TestAStopNoticeCountsTheQuestionsTheStopClosed is row 5's third clause. A run parked inside a question
// it asked the reader holds a question he can still answer; a cut releases it, and the count of them is a
// fact the reader needs in order to know why his answer now goes nowhere.
func TestAStopNoticeCountsTheQuestionsTheStopClosed(t *testing.T) {
	cases := []struct {
		parked  int
		want    string
		notWant string
	}{
		{0, "", "question"},
		{1, "1 question", ""},
		{2, "2 questions", ""},
		{5, "5 questions", ""},
	}
	for _, tc := range cases {
		h := &stubAgent{cutOutcome: contract.RunStopUnacknowledged, cutParked: tc.parked}
		b, ft := emergencyBridge(t, h)

		dispatchChat(b, "/stop")

		if len(ft.sentTexts) != 1 {
			t.Fatalf("%d parked: the chat got %d lines: %+v", tc.parked, len(ft.sentTexts), ft.sentTexts)
		}
		line := unescapeTelegram(ft.sentTexts[0])
		if tc.want != "" && !strings.Contains(line, tc.want) {
			t.Fatalf("%d parked: the line is %q, which does not count them", tc.parked, line)
		}
		if tc.notWant != "" && strings.Contains(line, tc.notWant) {
			t.Fatalf("a stop that closed no questions still talked about them: %q", line)
		}
	}
}

// TestTheStartScreenCarriesBothEmergencyControls is row 8. The controls have to be on the screen the
// reader is looking at when the run is not answering, because that is the only moment he looks for them.
// They sit side by side in one row: two doors, one row, and the screen's own row ceiling is what holds it.
func TestTheStartScreenCarriesBothEmergencyControls(t *testing.T) {
	// Updated by the reader's word of 2026-12-09 (the-start-menu-points-at-the-project-and-hides-
	// management): the doors hide in the management submenu. The start screen carries neither control,
	// and the submenu carries both with the way back - one control per row, the column the reader chose.
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp/some-project"}, tg: &fakeTransport{}}
	startKeyboard := b.StartScreenKeyboard(42)
	startRows, ok := startKeyboard["inline_keyboard"].([][]map[string]any)
	if !ok {
		t.Fatalf("the start screen produced no keyboard: %v", startKeyboard["inline_keyboard"])
	}
	for _, row := range startRows {
		for _, btn := range row {
			text, _ := btn["text"].(string)
			if text == Sentence(MenuStopRun) || text == Sentence(MenuRebootNow) {
				t.Fatalf("the start screen still carries an emergency control: %q", text)
			}
		}
	}

	keyboard := b.keyboard(b.managementMenuRows())
	rows, ok := keyboard["inline_keyboard"].([][]map[string]any)
	if !ok {
		t.Fatalf("the management submenu produced no keyboard: %v", keyboard["inline_keyboard"])
	}
	if len(rows) > MaxRows {
		t.Fatalf("the management submenu grew past the row ceiling: %d rows, ceiling %d", len(rows), MaxRows)
	}

	want := map[string]string{
		Sentence(MenuStopRun):   StopActionCallback(),
		Sentence(MenuRebootNow): RebootActionCallback(),
	}
	found := map[string]string{}
	for _, row := range rows {
		if len(row) != 1 {
			t.Fatalf("a management submenu row carries more than one control; a menu row carries one")
		}
		text, _ := row[0]["text"].(string)
		cb, _ := row[0]["callback_data"].(string)
		if _, ok := want[text]; ok {
			found[text] = cb
		}
	}
	for text, wantCB := range want {
		got, ok := found[text]
		if !ok {
			t.Fatalf("the management submenu carries no %q control", text)
		}
		if got != wantCB {
			t.Fatalf("%q answers with %q, want %q", text, got, wantCB)
		}
	}

	// The way back sits last, as every submenu's does.
	lastRow := rows[len(rows)-1]
	lastText, _ := lastRow[0]["text"].(string)
	if lastText != Sentence(BackShort) {
		t.Fatalf("the management submenu's last row is %q, want the way back", lastText)
	}
}

// TestEachShapeOfEachEmergencyControlReachesTheOneHandler owns row 8's other half: the reader's request
// reaches its handler whichever shape it arrived in, and the grammar is not a fact the handler needs.
func TestEachShapeOfEachEmergencyControlReachesTheOneHandler(t *testing.T) {
	t.Run("stop", func(t *testing.T) {
		shapes := []func(*Bot){
			func(b *Bot) { dispatchChat(b, "/stop") },
			func(b *Bot) { b.handleUpdate(context.Background(), editedUpdate("/stop")) },
			func(b *Bot) { dispatchCallback(b, "nav:action:stop") },
		}
		for i, shape := range shapes {
			h := &stubAgent{cutOutcome: contract.RunStopAcknowledged}
			b, ft := emergencyBridge(t, h)
			shape(b)
			if len(h.abortedChats) != 1 {
				t.Fatalf("shape %d (%T) never reached the stop: %v", i, shape, h.abortedChats)
			}
			if len(ft.sentTexts) != 1 || unescapeTelegram(ft.sentTexts[0]) != stopNoticeAcknowledged {
				t.Fatalf("shape %d: the chat read %v, want the stop line", i, ft.sentTexts)
			}
		}
	})

	t.Run("reboot", func(t *testing.T) {
		shapes := []func(*Bot){
			func(b *Bot) { dispatchChat(b, "/reboot") },
			func(b *Bot) { b.handleUpdate(context.Background(), editedUpdate("/reboot")) },
			func(b *Bot) { dispatchCallback(b, "nav:action:reboot") },
		}
		for i, shape := range shapes {
			restarter := &restarterHarness{}
			b := restartBot(t, restarter)
			shape(b)
			if restarter.requests != 1 {
				t.Fatalf("shape %d asked the door %d time(s), want 1", i, restarter.requests)
			}
			dump := richDump(b.tg.(*fakeTransport)) + strings.Join(unchanged(b.tg.(*fakeTransport)), " | ")
			if !strings.Contains(dump, "Rebooting right away") {
				t.Fatalf("shape %d: the reader was not told an immediate restart is underway: %q", i, dump)
			}
		}
	})
}

// TestARebootAgainstAChatWhoseRunIsInFlightIsNotHeld is row 7 seen from the interface. A /restart over a
// run in flight is held, and a /reboot over the same run in flight is issued: that difference is the whole
// reason the emergency control is a control of its own, and a bridge that quietly routed it back to the
// held path would look exactly like the deadlock the change exists to end.
func TestARebootAgainstAChatWhoseRunIsInFlightIsNotHeld(t *testing.T) {
	held := &restarterHarness{}
	bHeld := restartBot(t, held)
	bHeld.runs.OpenRun(chatRef(42), "ref-in-flight")
	dispatchChat(bHeld, "/restart")
	if held.requests != 0 {
		t.Fatalf("a restart over a run in flight asked the door %d time(s); the held path holds it", held.requests)
	}
	if _, _, ok := bHeld.drainState().HeldRestart(); !ok {
		t.Fatalf("the restart request was not held behind the run")
	}

	// The emergency door, same shape of bridge, same run in flight.
	emergency := &restarterHarness{}
	bEmergency := restartBot(t, emergency)
	bEmergency.runs.OpenRun(chatRef(42), "ref-in-flight")
	dispatchChat(bEmergency, "/reboot")
	if emergency.requests != 1 {
		t.Fatalf("a reboot over a run in flight asked the door %d time(s), want 1 in the pass that asked for the cut", emergency.requests)
	}
	if _, _, ok := bEmergency.drainState().HeldRestart(); ok {
		t.Fatalf("the reboot request was held behind the very run it was asked to get past")
	}
}

// TestARebootFromABridgeNobodyWiredToADoorSaysItCannotReachTheRestart is row 8's refusal. A bridge
// without a door does not pretend: the line names what it cannot reach, which is the difference between
// a reader waiting for a daemon that is already back and one waiting for a restart nobody can perform.
func TestARebootFromABridgeNobodyWiredToADoorSaysItCannotReachTheRestart(t *testing.T) {
	h := &stubAgent{}
	b, ft := emergencyBridge(t, h)

	dispatchChat(b, "/reboot")

	dump := strings.Join(unchanged(ft), " | ") + " | " + richDump(ft)
	if !strings.Contains(dump, "Restart not issued") {
		t.Fatalf("a reboot with no door was not reported as the refusal it is: %q", dump)
	}
}

// TestARebootOfTheChatTheBridgeDoesNotAnswerAsksForNothing keeps the emergency door behind the same
// allowlist every other control is behind. The lane that carries it is deliberately coarse — it chooses a
// working side, not an action — so the handler is where a stranger's request is dropped.
func TestARebootOfTheChatTheBridgeDoesNotAnswerAsksForNothing(t *testing.T) {
	restarter := &restarterHarness{}
	b := restartBot(t, restarter)
	b.cfg.TelegramAllowedUserID = 4242

	if err := b.HandleUpdate(context.Background(), &telegram.TelegramUpdate{
		UpdateID: 1,
		Message: &telegram.TelegramMessage{
			ID:   9,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			From: &telegram.TelegramUser{ID: 77},
			Date: 1,
			Text: "/reboot",
		},
	}); err != nil {
		t.Fatalf("HandleUpdate: %v", err)
	}
	if restarter.requests != 0 {
		t.Fatalf("a chat this bridge does not answer restarted the service: %d requests", restarter.requests)
	}
}

// unchanged answers the plain lines a fake transport was told to send, with the escaping undone: a stop
// notice, a drain line, a refusal — everything this bridge says to a chat in one message.
func unchanged(ft *fakeTransport) []string {
	out := make([]string, 0, len(ft.sentTexts))
	for _, s := range ft.sentTexts {
		out = append(out, unescapeTelegram(s))
	}
	return out
}

// TestTheEmergencyAskAfterAHeldRestartTellsTheReaderItActed is the reader's sequence of 2026-11-14 seen from
// the interface: `/restart` held behind his run at 19:34:00, `/reboot` at 19:34:11, and the line the chat read
// was «Перезапуск уже идёт — второй раз я его не начинаю» while nothing at all was being cut. The escalation
// itself lives in the centre; what this layer owns is the sentence, and the sentence for an emergency ask that
// found a request held is the immediate one, naming the cut it made.
func TestTheEmergencyAskAfterAHeldRestartTellsTheReaderItActed(t *testing.T) {
	restarter := &restarterHarness{}
	b := restartBot(t, restarter)
	b.runs.OpenRun(chatRef(42), "ref-in-flight")

	dispatchChat(b, "/restart")
	if _, _, ok := b.drainState().HeldRestart(); !ok {
		t.Fatalf("the first ask did not leave a request held behind the run in flight")
	}
	if restarter.requests != 0 {
		t.Fatalf("the held ask asked the door %d time(s), want it waiting at its run's ending", restarter.requests)
	}

	dispatchChat(b, "/reboot")
	if restarter.requests != 1 {
		t.Fatalf("the emergency ask asked the door %d time(s), want the one replacement the pair is owed", restarter.requests)
	}
	ft := b.tg.(*fakeTransport)
	dump := richDump(ft) + " | " + strings.Join(unchanged(ft), " | ")
	if strings.Contains(dump, "already underway") {
		t.Fatalf("the chat read that a restart was already planned, which is the answer of 2026-11-14 and 84 s of standing still: %q", dump)
	}
	if !strings.Contains(dump, "Rebooting right away") {
		t.Fatalf("the chat was not told the emergency path is acting now: %q", dump)
	}
	if _, _, ok := b.drainState().HeldRestart(); ok {
		t.Fatalf("a request stayed held behind a replacement that had already been asked")
	}
}
