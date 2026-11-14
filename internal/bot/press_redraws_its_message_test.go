package bot

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/manager"
	telegram "github.com/brom/pibot/internal/telegram"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// This file pins what the reader sees when he presses a control of one of the bridge's own menu screens: the
// screen that answers goes onto the message he pressed on, and the chat does not grow another copy of it
// (change every-menu-redrawn-in-its-message, the requirement `A menu is redrawn on the message its control was
// pressed on`).
//
// The reason is his, in his words, on 2026-11-14: «меню должны редактировать то сообщение, с которого их
// вызвали» - and the fact that makes it possible without any memory in the bridge is that a callback query
// names the message its control was drawn on. The readings below are taken from the calls the fake transport
// recorded, which is the same shape of evidence the question redraw uses.

// pressedOn builds the press the reader makes: a control he tapped on the message the bridge drew a moment ago.
func pressedOn(messageID int64, data string) *telegram.TelegramCallbackQuery {
	return &telegram.TelegramCallbackQuery{
		ID:   "q-" + data,
		Data: data,
		From: &telegram.TelegramUser{ID: 42},
		Message: &telegram.TelegramMessage{
			ID:   messageID,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 1,
			Text: "a menu the bridge drew",
		},
	}
}

// TestAPressDrawsItsScreenOnTheMessageItWasPressedOn is row 3.1: one funnel draws the screen, and the press is
// what tells it where the screen belongs. The settings screens are the case that was wrong - they sent a fresh
// message for every tap, so a reader who changed the delivery cadence twice was looking at two cadence menus.
func TestAPressDrawsItsScreenOnTheMessageItWasPressedOn(t *testing.T) {
	h := &settingsHarness{stubAgent: &stubAgent{}, enabled: true, positions: map[string]string{"state": "footer"}}
	b, ft, ctx := newSettingsBot(h)

	if err := b.HandleCallbackQuery(ctx, pressedOn(601, tui.StatuslineActionCallback())); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	ft.mu.Lock()
	edited, calls := append([]int64{}, ft.editedRichIDs...), append([]string{}, ft.calls...)
	sends, plainEdits := len(ft.finalizes), len(ft.plainSends)
	ft.mu.Unlock()
	t.Logf("the settings press left: edited message ids %v, sends %d, calls %v", edited, sends, calls)
	if len(edited) != 1 || edited[0] != 601 {
		t.Fatalf("the submenu was drawn on %v, want the pressed message 601; calls: %v", edited, calls)
	}
	if sends != 0 || plainEdits != 0 {
		t.Fatalf("the press put a new message in the chat (%d sends, %d plain sends); calls: %v", sends, plainEdits, calls)
	}
	if !strings.Contains(strings.Join(calls, "\n"), "editMessageTextRich#601") {
		t.Fatalf("the screen did not go out as an edit of the pressed message; calls: %v", calls)
	}
}

// TestEachSettingsFamilyRedrawsItsOwnScreenOnTheMessageItCameFrom is row 3.2: one test per settings family. Two
// presses stay on one message id, and the last edit carries the mark that moved - which is the pair the reader
// asked for: the state changes in front of him, on the same screen, and the screen does not multiply.
func TestEachSettingsFamilyRedrawsItsOwnScreenOnTheMessageItCameFrom(t *testing.T) {
	cases := []struct {
		what string
		// first is the press that opens the screen the family lives on.
		first string
		// second is the press that moves the state.
		second string
		// marked is the control that must carry the filled box after the second press,
		// unmarked the control that must carry the empty one.
		marked   string
		unmarked string
		// state is what the harness must have been told after the press, when the family writes one.
		held func(h *settingsHarness) bool
		// wantMark is the box the pressed control carries once the press has had its say. A switch that was
		// on is off after he presses it, so the box he sees is an empty one; the group of choices marks the
		// choice the press put the chat into.
		wantMark bool
	}{
		{
			what:     "the delivery cadence",
			first:    tui.CadenceActionCallback(),
			second:   tui.CadenceSetActionCallback(string(manager.CadenceWindows)),
			marked:   tui.CadenceSetActionCallback(string(manager.CadenceWindows)),
			unmarked: tui.CadenceSetActionCallback(string(manager.CadenceEachBlock)),
			wantMark: true,
		},
		{
			what:     "the statusline switch",
			first:    tui.StatuslineActionCallback(),
			second:   tui.StatuslineEnabledActionCallback(),
			marked:   tui.StatuslineEnabledActionCallback(),
			unmarked: "",
			wantMark: false,
			held:     func(h *settingsHarness) bool { return !h.enabled },
		},
		{
			what:     "a statusline element's position",
			first:    tui.StatuslineSubmenuActionCallback("state"),
			second:   tui.StatuslinePositionActionCallback("state", "header"),
			marked:   tui.StatuslinePositionActionCallback("state", "header"),
			unmarked: tui.StatuslinePositionActionCallback("state", "footer"),
			wantMark: true,
		},
		{
			what:     "a stream's detail level",
			first:    tui.DetailActionCallback(detailStreamThinking),
			second:   tui.DetailLevelCallback(detailStreamThinking, string(manager.DetailFull)),
			marked:   tui.DetailLevelCallback(detailStreamThinking, string(manager.DetailFull)),
			unmarked: tui.DetailLevelCallback(detailStreamThinking, string(manager.DetailOff)),
			wantMark: true,
		},
	}
	for _, c := range cases {
		t.Run(c.what, func(t *testing.T) {
			h := &settingsHarness{stubAgent: &stubAgent{}, enabled: true, positions: map[string]string{"state": "footer"}}
			b, ft, ctx := newSettingsBot(h)
			// The delivery door is installed by the test that needs it, not by the one call that wires the
			// rest: several stand-ins in this package answer every capability an interface names without
			// answering any of them, and installing the door through that call would put a nil interface where
			// the bridge reads a value.
			if c.first == tui.CadenceActionCallback() {
				b.cadence = h
			}

			if err := b.HandleCallbackQuery(ctx, pressedOn(601, c.first)); err != nil {
				t.Fatalf("HandleCallbackQuery(%q): %v", c.first, err)
			}
			if err := b.HandleCallbackQuery(ctx, pressedOn(601, c.second)); err != nil {
				t.Fatalf("HandleCallbackQuery(%q): %v", c.second, err)
			}
			ft.mu.Lock()
			edited, calls := append([]int64{}, ft.editedRichIDs...), append([]string{}, ft.calls...)
			sends := len(ft.finalizes)
			ft.mu.Unlock()

			t.Logf("two presses of the %s left message ids %v, sends %d, calls %v", c.what, edited, sends, calls)
			if len(edited) != 2 || edited[0] != 601 || edited[1] != 601 {
				t.Fatalf("the chat holds message ids %v across two presses of the %s, want 601 twice; calls: %v", edited, c.what, calls)
			}
			if sends != 0 {
				t.Fatalf("the %s grew a second message: %d send(s); calls: %v", c.what, sends, calls)
			}
			if got := controlText(t, ft, c.marked); !strings.HasPrefix(got, tui.ControlMark(c.wantMark)) {
				t.Errorf("the last edit does not carry the box the press put there (want %q): %q", tui.ControlMark(c.wantMark), got)
			}
			if c.unmarked != "" {
				if got := controlText(t, ft, c.unmarked); !strings.HasPrefix(got, tui.ControlMark(!c.wantMark)) {
					t.Errorf("the last edit leaves another control of the same group on the wrong side of the mark: %q", got)
				}
			}
			if c.held != nil && !c.held(h) {
				t.Errorf("the mark moved but the setting behind it did not")
			}
		})
	}
}

// TestAScreenHopRewritesTheMessageItWasPressedOn is row 3.3: the reader walks down through the bridge's screens,
// and every hop - a child screen, another page of a list - rewrites the message he is standing on. Before this
// change each hop cost a message, so a walk from the start screen to an element submenu left four screens in the
// chat and the reader had to find the live one.
func TestAScreenHopRewritesTheMessageItWasPressedOn(t *testing.T) {
	t.Run("start to settings to statusline to an element", func(t *testing.T) {
		h := &settingsHarness{stubAgent: &stubAgent{}, enabled: true, positions: map[string]string{"state": "footer"}}
		b, ft, ctx := newSettingsBot(h)

		walk := []string{
			tui.ForwardCallback(tui.ScreenDetail, ""),
			tui.StatuslineActionCallback(),
			tui.StatuslineSubmenuActionCallback("state"),
		}
		for _, data := range walk {
			if err := b.HandleCallbackQuery(ctx, pressedOn(601, data)); err != nil {
				t.Fatalf("HandleCallbackQuery(%q): %v", data, err)
			}
		}
		ft.mu.Lock()
		edited, calls := append([]int64{}, ft.editedRichIDs...), append([]string{}, ft.calls...)
		sends := len(ft.finalizes)
		ft.mu.Unlock()
		t.Logf("the walk %q left message ids %v, sends %d, calls %v", walk, edited, sends, calls)
		if len(edited) != len(walk) {
			t.Fatalf("the walk rewrote %d message(s) (%v), want every hop on one message; calls: %v", len(edited), edited, calls)
		}
		for i, id := range edited {
			if id != 601 {
				t.Fatalf("hop %d (%q) was drawn on message %d, want the pressed message 601; calls: %v", i+1, walk[i], id, calls)
			}
		}
		if sends != 0 {
			t.Fatalf("the walk left %d new message(s) in the chat; calls: %v", sends, calls)
		}
		// The last screen he arrived on is live: its controls are the element submenu's own.
		if _, ok := menuButtonByCallback(menuRows(ft), tui.StatuslinePositionActionCallback("state", "header")); !ok {
			t.Fatalf("the last edit carries no controls of the element submenu: %v", menuRows(ft))
		}
	})

	t.Run("a page press, then a list item press", func(t *testing.T) {
		root := t.TempDir()
		dirs := []string{}
		for i := 0; i < 6; i++ {
			dirs = append(dirs, root+"/project-"+string(rune('a'+i)))
		}
		h := &stubAgent{dirs: dirs, lastDir: dirs[0], sessions: []agent.SessionMeta{
			{Ref: agent.SessionRef(dirs[0] + "/20261114-120000-abcdef1234567890.jsonl"), Current: true},
		}}
		ft := &fakeTransport{}
		b := &Bot{cfg: &config.Config{WorkingDir: dirs[0], TelegramProjectRoot: root}, tg: ft}
		wireAllPorts(b, h)
		ctx := context.Background()

		if err := b.HandleCallbackQuery(ctx, pressedOn(700, tui.PageCallback(tui.ScreenProjects, "", 2))); err != nil {
			t.Fatalf("the projects page press: %v", err)
		}
		if err := b.HandleCallbackQuery(ctx, pressedOn(700, tui.ProjectSessionsCallback(5))); err != nil {
			t.Fatalf("the project press: %v", err)
		}
		ft.mu.Lock()
		edited, calls := append([]int64{}, ft.editedRichIDs...), append([]string{}, ft.calls...)
		sends := len(ft.finalizes)
		ft.mu.Unlock()
		t.Logf("the page press and the list-item press left message ids %v, sends %d, calls %v", edited, sends, calls)
		if len(edited) != 2 || edited[0] != 700 || edited[1] != 700 {
			t.Fatalf("the two hops were drawn on %v, want 700 twice; calls: %v", edited, calls)
		}
		if sends != 0 {
			t.Fatalf("the hops put %d new message(s) in the chat; calls: %v", sends, calls)
		}
		if !strings.Contains(strings.Join(menuRowsText(menuRows(ft)), " "), "New session") {
			t.Fatalf("the last edit is not the sessions screen the project press opens: %v", menuRows(ft))
		}
	})
}

// menuRowsText answers the words on the controls of the keyboard the chat was last given.
func menuRowsText(rows [][]map[string]any) []string {
	out := []string{}
	for _, row := range rows {
		for _, btn := range row {
			if text, ok := btn["text"].(string); ok {
				out = append(out, text)
			}
		}
	}
	return out
}

// TestATypedCommandStillGetsAMessageOfItsOwn is row 3.4, and it is green before the change as well: there is no
// message of the reader's to rewrite when he typed his way to a screen, and this change does not take that away.
// The row says so rather than claiming a fix.
func TestATypedCommandStillGetsAMessageOfItsOwn(t *testing.T) {
	h := &settingsHarness{stubAgent: &stubAgent{}, enabled: true, positions: map[string]string{"state": "footer"}}
	b, ft, ctx := newSettingsBot(h)

	// cb == nil is the typed path: the bridge has no pressed message to anchor the screen on.
	if err := b.SendDetailMenu(ctx, 42, nil); err != nil {
		t.Fatalf("SendDetailMenu: %v", err)
	}
	ft.mu.Lock()
	sends, edits := len(ft.finalizes), append([]int64{}, ft.editedRichIDs...)
	richText := ""
	if sends > 0 {
		richText = richMessageText(ft.finalizes[sends-1].rm)
	}
	markup := ft.lastMarkup
	ft.mu.Unlock()
	t.Logf("the typed screen left %d rich send(s) and %d edit(s)", sends, len(edits))
	if sends != 1 {
		t.Fatalf("a typed screen did not get exactly one message of its own: %d rich send(s), %d edit(s)", sends, len(edits))
	}
	if len(edits) != 0 {
		t.Fatalf("a typed screen rewrote a message it was never pressed on: %v", edits)
	}
	if !strings.Contains(richText, "Detail levels") {
		t.Fatalf("the message the typed screen got does not hold the screen: %q", richText)
	}
	if markup == nil || markup["inline_keyboard"] == nil {
		t.Fatalf("the message the typed screen got carries no controls: %v", markup)
	}
}

// TestARewriteTheTransportRefusesGoesDownTheLadderAndSaysSo is row 3.5: the ladder, rung by rung, with the
// message that would not take the edit named in the journal. Red first, because before this change there was no
// ladder on this path at all - the settings screens sent a new message and never tried a rewrite.
func TestARewriteTheTransportRefusesGoesDownTheLadderAndSaysSo(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	t.Run("the rich edit is refused and the plain edit takes it", func(t *testing.T) {
		h := &settingsHarness{stubAgent: &stubAgent{}, enabled: true, positions: map[string]string{"state": "footer"}}
		b, ft, ctx := newSettingsBot(h)
		ft.editRichErrs = []error{&telegram.APIError{Method: "editMessageTextRich", Code: 400, Description: "Bad Request: can't parse entities"}}

		if err := b.HandleCallbackQuery(ctx, pressedOn(611, tui.StatuslineActionCallback())); err != nil {
			t.Fatalf("HandleCallbackQuery: %v", err)
		}
		ft.mu.Lock()
		plain := append([]plainCapture{}, ft.plainEdits...)
		plainIDs := append([]int64{}, ft.editedTextIDs...)
		refused := append([]int64{}, ft.refusedRichEdits...)
		sends := len(ft.finalizes)
		ft.mu.Unlock()
		t.Logf("first rung refused: refused ids %v, plain edits %v on ids %v, sends %d", refused, plain, plainIDs, sends)
		if len(refused) != 1 || refused[0] != 611 {
			t.Fatalf("the rich refusal was not recorded against the pressed message: %v", refused)
		}
		if len(plain) != 1 || plainIDs[0] != 611 {
			t.Fatalf("the plain edit did not take the screen on the pressed message: %v on %v", plain, plainIDs)
		}
		if plain[0].markup == nil || plain[0].markup["inline_keyboard"] == nil {
			t.Fatalf("the screen arrived without its controls: %v", plain[0])
		}
		if sends != 0 {
			t.Fatalf("the second rung was enough, and yet a new message was sent: %d", sends)
		}
		t.Logf("what the journal said: %s", strings.TrimSpace(journalLine(buf.String(), "message=611")))
		if !strings.Contains(buf.String(), "message=611") {
			t.Fatalf("the journal does not name the message that would not take the rich edit: %q", buf.String())
		}
	})

	t.Run("both edits are refused and the screen goes in a message of its own", func(t *testing.T) {
		h := &settingsHarness{stubAgent: &stubAgent{}, enabled: true, positions: map[string]string{"state": "footer"}}
		b, ft, ctx := newSettingsBot(h)
		ft.editRichErrs = []error{&telegram.APIError{Method: "editMessageTextRich", Code: 400, Description: "Bad Request: message to edit not found"}}
		ft.editTextErr = &telegram.APIError{Method: "editMessageText", Code: 400, Description: "Bad Request: chat not found"}

		if err := b.HandleCallbackQuery(ctx, pressedOn(612, tui.StatuslineActionCallback())); err != nil {
			t.Fatalf("HandleCallbackQuery: %v", err)
		}
		ft.mu.Lock()
		sent := append([]richCapture{}, ft.finalizes...)
		calls := append([]string{}, ft.calls...)
		ft.mu.Unlock()
		t.Logf("both rungs refused: the screen went out as %d message(s) of its own, calls %v", len(sent), calls)
		if len(sent) != 1 {
			t.Fatalf("a screen whose rewrite both rungs refused did not reach the reader as a message of its own: %v", calls)
		}
		if sent[0].markup == nil || sent[0].markup["inline_keyboard"] == nil {
			t.Fatalf("the message the reader was given as a fallback carries no live controls: %v", sent[0].markup)
		}
		t.Logf("what the journal said: %s", strings.TrimSpace(journalLine(buf.String(), "message=612")))
		if !strings.Contains(buf.String(), "message=612") {
			t.Fatalf("the journal does not name the message that could not be rewritten: %q", buf.String())
		}
	})
}

// TestAPressThatAnswersWithAWordKeepsThatWord is row 3.6: the presses whose outcome is a line about what
// happened - a session started, a project registered - keep the shape they have today. The word goes on the
// message he pressed on, its controls come off, and the redraw of screens does not turn the word into a menu.
// The shape of the delete confirmation is pinned here too: it asks once, and its two controls sit on two rows.
// journalLine returns the recorded line that carries the given marker, so a reading can quote the journal the
// way the next reading will read it.
func journalLine(recorded, marker string) string {
	for _, line := range strings.Split(recorded, "\n") {
		if strings.Contains(line, marker) {
			return line
		}
	}
	return ""
}

func TestAPressThatAnswersWithAWordKeepsThatWord(t *testing.T) {
	t.Run("a session started", func(t *testing.T) {
		dir := t.TempDir()
		h := &stubAgent{dirs: []string{dir}, lastDir: dir}
		ft := &fakeTransport{}
		b := &Bot{cfg: &config.Config{WorkingDir: dir}, tg: ft}
		wireAllPorts(b, h)
		ctx := context.Background()

		// The key of the New session control, read off the screen the bridge itself drew: the press carries
		// the key the screen minted, not a path.
		key := ""
		for _, row := range b.StartScreenRows(42) {
			for _, btn := range row {
				if strings.HasPrefix(btn.CallbackData, tui.NewActionCallback("")) {
					key = btn.CallbackData
				}
			}
		}
		if key == "" {
			t.Fatal("the start screen carries no New session control to press")
		}
		if err := b.HandleCallbackQuery(ctx, pressedOn(621, key)); err != nil {
			t.Fatalf("HandleCallbackQuery(new session): %v", err)
		}
		ft.mu.Lock()
		plain := append([]plainCapture{}, ft.plainEdits...)
		plainIDs := append([]int64{}, ft.editedTextIDs...)
		richIDs := append([]int64{}, ft.editedRichIDs...)
		calls := append([]string{}, ft.calls...)
		ft.mu.Unlock()
		t.Logf("the word went to: plain edit ids %v, redrawn menus %v, calls %v", plainIDs, richIDs, calls)
		if len(plain) == 0 {
			t.Fatalf("the word the press answers with never reached the pressed message; calls: %v", calls)
		}
		if len(plainIDs) > 0 && plainIDs[0] != 621 {
			t.Fatalf("the word was written on message %v, want the pressed message 621; calls: %v", plainIDs, calls)
		}
		if len(richIDs) != 0 {
			t.Fatalf("the answer grew a redrawn menu: %v; calls: %v", richIDs, calls)
		}
		last := plain[len(plain)-1]
		if len(last.markup) != 0 {
			t.Fatalf("the controls of the message the word was written on were left standing: %v", last.markup)
		}
	})

	t.Run("the delete confirmation asks once, on two rows", func(t *testing.T) {
		dir := t.TempDir()
		h := &stubAgent{dirs: []string{dir}, lastDir: dir}
		ft := &fakeTransport{}
		b := &Bot{cfg: &config.Config{WorkingDir: dir}, tg: ft}
		wireAllPorts(b, h)
		ctx := context.Background()

		if err := b.HandleCallbackQuery(ctx, pressedOn(631, tui.DeleteAllActionCallback(0))); err != nil {
			t.Fatalf("HandleCallbackQuery(delete-all): %v", err)
		}
		ft.mu.Lock()
		plainIDs := append([]int64{}, ft.editedTextIDs...)
		plain := append([]plainCapture{}, ft.plainEdits...)
		sends := len(ft.finalizes)
		ft.mu.Unlock()
		t.Logf("the confirmation was asked on message ids %v, with %d rows of controls and %d new message(s)", plainIDs, len(plain[0].markup["inline_keyboard"].([][]map[string]any)), sends)
		if len(plainIDs) != 1 || plainIDs[0] != 631 {
			t.Fatalf("the confirmation was not asked on the pressed message: %v", plainIDs)
		}
		if sends != 0 {
			t.Fatalf("the confirmation added a message of its own: %d", sends)
		}
		rows, ok := plain[0].markup["inline_keyboard"].([][]map[string]any)
		if !ok {
			// The keyboard the bridge mints is the assembled payload; read it through the same funnel the
			// bridge uses rather than assuming the shape of the map.
			raw, err := json.Marshal(plain[0].markup)
			if err != nil {
				t.Fatalf("the confirmation's markup does not read: %v", plain[0].markup)
			}
			var decoded struct {
				InlineKeyboard [][]map[string]any `json:"inline_keyboard"`
			}
			if err := json.Unmarshal(raw, &decoded); err != nil || len(decoded.InlineKeyboard) == 0 {
				t.Fatalf("the confirmation's keyboard does not read: %s", raw)
			}
			rows = decoded.InlineKeyboard
		}
		if len(rows) != 2 {
			t.Fatalf("the confirmation carries %d rows, want two controls on two rows: %v", len(rows), rows)
		}
		for i, row := range rows {
			if len(row) != 1 {
				t.Errorf("the confirmation's row %d carries %d controls, want one", i, len(row))
			}
		}
	})
}

// TestAPressOnAnOlderCopyOfAScreenRewritesThatCopy is row 3.7: the chat can hold more than one copy of a screen,
// and the copy the reader pressed is the copy that changes. No per-chat memory is involved, so the press does
// not steal the newest copy's message, which is what a remembered id would have done.
func TestAPressOnAnOlderCopyOfAScreenRewritesThatCopy(t *testing.T) {
	h := &settingsHarness{stubAgent: &stubAgent{}, enabled: true, positions: map[string]string{"state": "footer"}}
	b, ft, ctx := newSettingsBot(h)

	// Two copies in the chat: the reader typed for the first, pressed for the second.
	if err := b.SendDetailMenu(ctx, 42, nil); err != nil {
		t.Fatalf("the first copy (typed): %v", err)
	}
	if err := b.HandleCallbackQuery(ctx, pressedOn(702, tui.ForwardCallback(tui.ScreenDetail, ""))); err != nil {
		t.Fatalf("the second copy (pressed): %v", err)
	}
	ft.mu.Lock()
	before := append([]int64{}, ft.editedRichIDs...)
	ft.mu.Unlock()
	if len(before) != 1 || before[0] != 702 {
		t.Fatalf("the second copy was not drawn on the message it was pressed from: %v", before)
	}

	// Now he presses a control on the older copy - the message the typed command put in the chat.
	if err := b.HandleCallbackQuery(ctx, pressedOn(701, tui.StatuslineActionCallback())); err != nil {
		t.Fatalf("HandleCallbackQuery on the older copy: %v", err)
	}
	ft.mu.Lock()
	edited, calls := append([]int64{}, ft.editedRichIDs...), append([]string{}, ft.calls...)
	ft.mu.Unlock()
	t.Logf("two copies in the chat: edits so far %v, calls %v", edited, calls)
	if len(edited) != 2 || edited[1] != 701 {
		t.Fatalf("the press on the older copy rewrote %v, want the older copy 701; calls: %v", edited, calls)
	}
	// The copy he did not touch stands where it was drawn: exactly one edit landed on 702, and that was the
	// press that redrew it a moment ago, not this one.
	onNewer := 0
	for _, id := range edited {
		if id == 702 {
			onNewer++
		}
	}
	if onNewer != 1 {
		t.Fatalf("the press on the older copy reached the newer one as well: %v", edited)
	}
	// The control answers the same thing it answers on the newest copy: the screen that arrived is the
	// statusline submenu, controls and all.
	if _, ok := menuButtonByCallback(menuRows(ft), tui.StatuslineEnabledActionCallback()); !ok {
		t.Fatalf("the redraw of the older copy carries no statusline switch: %v", menuRows(ft))
	}
}
