package bot

// The sessions screen used to carry a control for every command the Telegram command list held back, and that
// pairing is what kept the offer narrow: command-menu-carries-this-project decision 3 recorded it («The screen
// already carries every command, and the reader loses none»), and row 4.2 of that change measured the pairing
// against the live answer - 17 commands reported, 6 offered, 11 held out and carried by the screen.
//
// Row 4.1 of every-menu-redrawn-in-its-message took the pairing apart on the Master's word of 2026-11-14. He had
// seen what those controls had become («а через что я смогу их вызвать? Почему он не может быть просто по
// названию команды? Мне это не нравится»), and asked what should replace the door, he said «Их тоже в список
// команд Telegram». So the list now carries the agent's whole answer for a chat that has a project, this screen
// carries none of it, and what is left to prove here is the seam: a message drawn before this change still shows
// its own command buttons, and a press on one of them still has to reach the agent in the agent's own spelling.

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
)

// postRemovalPiCommands reads the capture taken after `pibot-wraps-the-global-pi` deleted `pi-extensions/`:
// the 17 commands the same project answers when it ships no extension of its own - 6 prompt templates this
// project ships, 3 commands of the reader's agent environment, 8 model-facing skills, 0 carried by an installed
// package. It is the machine answer the offer rule of 2026-11-14 was read against.
func postRemovalPiCommands(t *testing.T) []capturedCommandEntry {
	t.Helper()
	raw, err := os.ReadFile("testdata/live_pi_commands_2026-11-06_after_extensions_removed.json")
	if err != nil {
		t.Fatalf("the post-removal capture is missing: %v", err)
	}
	var captured []capturedCommandEntry
	if err := json.Unmarshal(raw, &captured); err != nil {
		t.Fatalf("the post-removal capture does not read: %v", err)
	}
	if len(captured) != 17 {
		t.Fatalf("the post-removal capture answers %d commands, expected the 17 measured", len(captured))
	}
	return captured
}

func agentCommandFixtures(captured []capturedCommandEntry) []manager.AgentCommand {
	cmds := make([]manager.AgentCommand, 0, len(captured))
	for _, c := range captured {
		cmds = append(cmds, manager.AgentCommand{
			Name: c.Name, Description: c.Description, Source: c.Source,
			SourcePath: c.SourceInfo.Path, Origin: c.SourceInfo.Origin, Scope: c.SourceInfo.Scope,
		})
	}
	return cmds
}

// sessionsScreenPresses reads the keyboard of the screen the bridge just sent and returns the callback data of
// its agent command controls, keyed by the name each control spells.
func sessionsScreenPresses(t *testing.T, ft *fakeTransport) map[string]bool {
	t.Helper()
	rows, ok := ft.lastMarkup["inline_keyboard"].([][]map[string]any)
	if !ok {
		t.Fatalf("the sessions screen reached the reader with no keyboard: %v", ft.lastMarkup)
	}
	presses := map[string]bool{}
	for _, row := range rows {
		for _, btn := range row {
			data, _ := btn["callback_data"].(string)
			if strings.HasPrefix(data, "agentcmd:") {
				presses[strings.TrimPrefix(data, "agentcmd:")] = true
			}
		}
	}
	return presses
}

// pressedNames spells the control names the screen carried, for a failure a reader can compare with the answer.
func pressedNames(presses map[string]bool) []string {
	out := make([]string, 0, len(presses))
	for name := range presses {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// TestTheSessionsScreenCarriesNoAgentCommandAndTheMenuCarriesAllSeventeen is row 4.1 and row 4.5 read against
// the machine's own answer. The sessions screen carries no command control at all, whatever the agent reports;
// the Telegram list carries all 17 commands that answer names, except a name this bridge answers to itself. The
// pair is what makes taking the controls away honest: a command the reader could reach before can still be
// reached, and he reaches it by name.
func TestTheSessionsScreenCarriesNoAgentCommandAndTheMenuCarriesAllSeventeen(t *testing.T) {
	rootAbs, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve project root: %v", err)
	}
	captured := postRemovalPiCommands(t)

	h := &stubAgent{
		dirs: []string{rootAbs}, lastDir: rootAbs,
		agentCommands: agentCommandFixtures(captured),
		sessions:      []agent.SessionMeta{{Ref: agent.SessionRef(rootAbs + "/20261106-114402-abcdef1234567890.jsonl"), Current: true}},
	}
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: rootAbs}, tg: ft}
	wireAllPorts(b, h)

	// The Telegram list: everything the agent reported, less a name this bridge owns.
	base := append([]telegram.Command{}, homeCommands...)
	resolved := b.menuCommands(context.Background(), 42, base)
	bridgeOwnName := map[string]bool{}
	for _, c := range base {
		bridgeOwnName[c.Command] = true
	}
	offered := map[string]bool{}
	for _, c := range resolved {
		offered[c.Command] = true
	}
	want := 0
	for _, c := range captured {
		if bridgeOwnName[menuName(c.Name)] {
			continue
		}
		want++
		if !offered[menuName(c.Name)] {
			t.Errorf("%q (source %q, origin %q) is not offered, although the agent reported it for a chat that has a project",
				c.Name, c.Source, c.SourceInfo.Origin)
		}
	}
	if got := len(resolved) - len(base); got != want {
		t.Fatalf("the Telegram command list carries %d agent commands, want %d: the 17 the agent reported, less a name this bridge owns", got, want)
	}

	// The screen he opens: no command control at all, and no command name or description in its text.
	if err := b.SendSessionList(context.Background(), 42, rootAbs, 1, nil); err != nil {
		t.Fatalf("SendSessionList: %v", err)
	}
	presses := sessionsScreenPresses(t, ft)
	if len(presses) != 0 {
		t.Fatalf("the sessions screen carries %d command controls (%v); row 4.1 gave this screen back to the sessions and their navigation",
			len(presses), pressedNames(presses))
	}
	text := strings.Join(ft.sentTexts, "\n")
	for _, c := range captured {
		if strings.Contains(text, "/"+c.Name) || (c.Description != "" && strings.Contains(text, c.Description)) {
			t.Errorf("the sessions screen text carries the command %q; the screen holds sessions, not commands", c.Name)
		}
	}
	if !strings.Contains(text, "Sessions in ") {
		t.Fatalf("the screen the reader got is not the sessions screen:\n%s", text)
	}
}

// TestAPressOnAKeyboardDrawnBeforeTheCommandControlsWereTakenStillReachesTheAgent is the seam. The screen stops
// minting command controls, but a message drawn before this change still shows the ones it minted, and a press
// on one of them has to reach the agent in the spelling the agent answered with. `/search-config` is the command
// the reader tapped on 2026-11-06 at 10:11:05, the reason `a-handled-prompt-never-opens-a-run` exists; the
// transport cannot spell its hyphen, so the control carried `search_config` and the press resolves back.
//
// The resolution comes from the same warm lookup that fills the Telegram list, which is why row 4.1 and row 4.5
// can be closed together: taking the screen's controls away does not take away the answer of which agent command
// a spelling belongs to.
func TestAPressOnAKeyboardDrawnBeforeTheCommandControlsWereTakenStillReachesTheAgent(t *testing.T) {
	rootAbs, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve project root: %v", err)
	}
	h := &stubAgent{
		dirs: []string{rootAbs}, lastDir: rootAbs,
		agentCommands: agentCommandFixtures(postRemovalPiCommands(t)),
		sessions:      []agent.SessionMeta{{Ref: agent.SessionRef(rootAbs + "/20261106-114402-abcdef1234567890.jsonl"), Current: true}},
	}
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{WorkingDir: rootAbs}, tg: ft}
	wireAllPorts(b, h)

	// The screen first: it must render no control, which is what row 4.1 says.
	if err := b.SendSessionList(context.Background(), 42, rootAbs, 1, nil); err != nil {
		t.Fatalf("SendSessionList: %v", err)
	}
	if sessionsScreenPresses(t, ft)["search_config"] {
		t.Fatal("the sessions screen still mints a control for /search-config, which row 4.1 took away")
	}

	// The menu state is what resolves the older keyboard's spelling back to the agent's own name.
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	if got := b.agentCommandLookup["search_config"]; got != "search-config" {
		t.Fatalf("the warm lookup resolves search_config to %q, want the agent's own spelling search-config", got)
	}

	press := &telegram.TelegramCallbackQuery{
		ID:   "2",
		Data: "agentcmd:search_config",
		From: &telegram.TelegramUser{ID: 111},
		Message: &telegram.TelegramMessage{
			ID:   7,
			Chat: telegram.TelegramChat{ID: 42, Type: "private"},
			Date: 2,
			Text: "Sessions",
		},
	}
	if err := b.HandleCallbackQuery(context.Background(), press); err != nil {
		t.Fatalf("HandleCallbackQuery: %v", err)
	}
	if len(h.promptCalls) != 1 {
		t.Fatalf("the press produced %d prompt calls, expected one: %+v", len(h.promptCalls), h.promptCalls)
	}
	if h.promptCalls[0].text != "/search-config" {
		t.Fatalf("the press reached the agent as %q rather than in the spelling the agent answered with", h.promptCalls[0].text)
	}
}
