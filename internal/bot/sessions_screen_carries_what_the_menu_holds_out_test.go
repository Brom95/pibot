package bot

// The two readings row 4.2 of `command-menu-carries-this-project` still owed, held as assertions.
//
// The row's live half asked for two readings that needed the Master's hand: the command count on the sessions
// screen, which he sees when he opens it, and a project command arriving through a press. The rule the Master
// set on 2026-11-07 («критерий вида „нажать контрол, снять окно журнала, замерить“ - плохой критерий;
// строке меняют Verify на тест») moves those two clauses here, and the journal readings the row already
// recorded (11:44:02 on 2026-11-06: `command warm ... cached 17 agent command(s)`, `menu curated ... 11 agent
// command(s) ... held out`, `menu registered ... total=18 bot=12 agent=6`) stay as the measurement the
// expectations were read off, not as the criterion.
//
// What is checked here is the promise the curation line makes about what it does with what it holds out: «held
// out of the Telegram command list and stay on the sessions screen». So the sessions screen has to carry every
// command the menu refused, and a press on one of them has to reach the agent in the agent's own spelling. The
// fixture is the machine answer this change's offer rule was read off - the post-removal `get_commands`
// capture, 17 commands: 6 prompt templates this project ships, 3 commands of the reader's agent environment,
// 8 skills - and both expectations are derived from it rather than typed by hand.
//
// The command the press test presses is `/search-config`: the one the reader tapped on 2026-11-06 at 10:11:05
// and the reason `a-handled-prompt-never-opens-a-run` exists. It is an environment command, so the Telegram
// list does not carry it - the sessions screen is the only door he has to it.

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
	"github.com/brom/pibot/internal/pi"
	"github.com/brom/pibot/internal/telegram"
)

// postRemovalPiCommands reads the capture taken after `pibot-wraps-the-global-pi` deleted `pi-extensions/`:
// the 17 commands the same project answers when it ships no extension of its own.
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

func agentCommandFixtures(captured []capturedCommandEntry) []pi.AgentCommand {
	cmds := make([]pi.AgentCommand, 0, len(captured))
	for _, c := range captured {
		cmds = append(cmds, pi.AgentCommand{
			Name: c.Name, Description: c.Description, Source: c.Source,
			SourcePath: c.SourceInfo.Path, Origin: c.SourceInfo.Origin, Scope: c.SourceInfo.Scope,
		})
	}
	return cmds
}

// sessionsScreenPresses reads the keyboard of the screen the bridge just sent and returns the callback data of
// its agent command controls, keyed by the agent command's name as the control spells it.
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

// TestTheSessionsScreenCarriesEveryCommandTheTelegramMenuHoldsOut is the count reading of row 4.2. The offer
// holds 11 of the 17 out of the Telegram command list, so the sessions screen must carry exactly those 11
// beside the 6 it offers: curation moves commands out of the menu, and a command that left the menu without
// arriving on the screen would be a command the reader simply lost.
func TestTheSessionsScreenCarriesEveryCommandTheTelegramMenuHoldsOut(t *testing.T) {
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

	// What the Telegram list offers, and what the curation line therefore names as held out.
	base := append([]telegram.Command{}, homeCommands...)
	resolved := b.menuCommands(context.Background(), 42, base)
	offered := map[string]bool{}
	for _, c := range resolved {
		offered[c.Command] = true
	}
	heldBack := 0
	for _, c := range captured {
		if !offered[menuName(c.Name)] {
			heldBack++
		}
	}
	if got := len(resolved) - len(base); got != 6 {
		t.Fatalf("the Telegram command list carries %d agent commands, expected the 6 this project carries", got)
	}
	if heldBack != 11 {
		t.Fatalf("the menu holds out %d of the 17 commands, expected the 11 the live curation line named", heldBack)
	}

	// The screen he opens, read off the keyboard that screen actually carried.
	if err := b.SendSessionList(context.Background(), 42, rootAbs, 1); err != nil {
		t.Fatalf("SendSessionList: %v", err)
	}
	presses := sessionsScreenPresses(t, ft)
	if len(presses) != len(captured) {
		t.Fatalf("the sessions screen carries %d command controls for the %d commands the agent reported: %v",
			len(presses), len(captured), pressedNames(presses))
	}
	for _, c := range captured {
		if !presses[menuName(c.Name)] {
			t.Errorf("%q (source %q) is neither in the Telegram list nor on the sessions screen: curation lost it", c.Name, c.Source)
		}
	}
}

// TestAPressOnASessionsScreenCommandReachesTheAgentInTheAgentsOwnSpelling is the press reading of row 4.2: the
// command has to arrive at the agent, in the spelling the agent answered with, through the control the screen
// rendered. The transport cannot spell the hyphen in `/search-config`, so the control carries the name it can
// spell and the press resolves back - which is the half no journal line shows, because a menu press that
// arrives as the wrong spelling still produces a line in the journal.
func TestAPressOnASessionsScreenCommandReachesTheAgentInTheAgentsOwnSpelling(t *testing.T) {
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

	// The screen first: the controls it renders are what fill the press's resolution back to the agent's name,
	// so a press of a command this screen never rendered must not resolve either.
	if err := b.SendSessionList(context.Background(), 42, rootAbs, 1); err != nil {
		t.Fatalf("SendSessionList: %v", err)
	}
	if !sessionsScreenPresses(t, ft)["search_config"] {
		t.Fatal("the sessions screen rendered no control for /search-config, so there is nothing to press")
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
