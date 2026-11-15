package bot

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/telegram"
)

// What fills the reader's /-menu was measured twice against the live pi in this repo: on 2026-11-03, the day
// Telegram refused the menu for the length of 49 agent descriptions, and on 2026-11-06, after the reader said
// both times what was wrong with it (Master 2026-11-06: «мой список команд сессии забит непонятными командами
// со смайлами вместо описания», «команда должна быть простой и короткой, максимум, одна команда и аргумент,
// хороший пример это команды openspec»). testdata/live_pi_commands_2026-11-06.json is the raw get_commands
// answer captured that day: 34 commands - 18 extension commands carried by packages installed under ~/.pi
// (sourceInfo origin "package", scope "user"), 2 commands the agent owns, whose sourceInfo names the source id
// "builtin" where a path would stand, 8 model-facing skills (source word "skill"), 6 prompt templates this
// project ships under .pi/prompts, and this repo's path-carried extension commands goal and goal-close.
//
// What the contract about those rows is today changed on 2026-11-14 (every-menu-redrawn-in-its-message, row
// 4.5). The rule used to be ownership - the list carried exactly the commands whose definition resolves inside
// the project the chat is bound to - because everything else had a door of its own on the sessions screen. That
// screen no longer carries command controls, and asked what should replace the door, the Master said «Их тоже
// в список команд Telegram». So the offer is what the agent reports for this chat, and the captures above stay
// in this file as the measured field values of the answer the rules were written against.
//
// The goal pair is gone from the machine (pibot-wraps-the-global-pi deleted pi-extensions/), and the capture is
// kept as it was answered. What the same project answers after the removal is the second capture this file
// reads: testdata/live_pi_commands_2026-11-06_after_extensions_removed.json, 17 commands.

type capturedCommandEntry struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Source      string `json:"source"`
	SourceInfo  struct {
		Path   string `json:"path"`
		Scope  string `json:"scope"`
		Origin string `json:"origin"`
	} `json:"sourceInfo"`
}

func capturedPiCommands20261106(t *testing.T) []capturedCommandEntry {
	t.Helper()
	raw, err := os.ReadFile("testdata/live_pi_commands_2026-11-06.json")
	if err != nil {
		t.Fatalf("the captured 2026-11-06 agent answer is missing: %v", err)
	}
	var captured []capturedCommandEntry
	if err := json.Unmarshal(raw, &captured); err != nil {
		t.Fatalf("the captured 2026-11-06 agent answer does not read: %v", err)
	}
	if len(captured) == 0 {
		t.Fatal("the captured 2026-11-06 agent answer is empty")
	}
	return captured
}

// menuName mirrors what the interface layer makes of an invocation name: the transport accepts lower-case
// letters, digits and underscores only, and tui.CommandName rewrites every other character the live answer
// carries (the hyphen in opsx-propose, the colon in skill names) into an underscore.
func menuName(name string) string {
	return strings.ToLower(strings.NewReplacer("-", "_", ":", "_").Replace(name))
}

// TestTheTelegramCommandMenuOffersEveryCommandTheAgentReports drives the captured live answer through the real
// composition, with the chat bound to this very repo (the test runs in internal/bot, so the project root
// resolves from the working directory). Every expectation is derived from the capture itself, so the test
// cannot drift from what the machine answered. The rule it pins is row 4.5's: the offer carries everything the
// agent reported - prompt template, extension command, skill, installed package, the agent's own command - and
// a command is kept out only when its name is one this bridge answers to.
func TestTheTelegramCommandMenuOffersEveryCommandTheAgentReports(t *testing.T) {
	rootAbs, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve project root: %v", err)
	}
	captured := capturedPiCommands20261106(t)

	var cmds []manager.AgentCommand
	for _, c := range captured {
		cmds = append(cmds, manager.AgentCommand{
			Name: c.Name, Description: c.Description, Source: c.Source,
			SourcePath: c.SourceInfo.Path, Origin: c.SourceInfo.Origin, Scope: c.SourceInfo.Scope,
		})
	}
	h := &stubAgent{dirs: []string{rootAbs}, lastDir: rootAbs, agentCommands: cmds}
	b := &Bot{cfg: &config.Config{WorkingDir: rootAbs}, tg: &fakeTransport{}}
	wireAllPorts(b, h)

	// The journal belongs to this reading: the offer no longer curates by who ships a command, and what it does
	// hold back it has to name. One command in this capture is spelled `logs`, which this bridge answers to
	// itself, so exactly one of the 34 is held out - and the line that says so has to give the reason in words
	// that name it (row 4.6).
	var journal bytes.Buffer
	log.SetOutput(&journal)
	base := append([]telegram.Command{}, homeCommands...)
	resolved := b.menuCommands(context.Background(), 42, base)
	log.SetOutput(os.Stderr)
	recorded := journal.String()
	if !strings.Contains(recorded, `agent command "logs" is held out of the Telegram command list: the bridge answers to that name itself`) {
		t.Errorf("the curation does not name the command it held back and that the reason was the name:\n%s", recorded)
	}
	for _, retired := range []string{"belonging to the agent environment", "skills, installed packages", "and stay on the sessions screen"} {
		if strings.Contains(recorded, retired) {
			t.Errorf("the curation holds commands back for %q, which is the rule row 4.5 retired:\n%s", retired, recorded)
		}
	}
	baseName := map[string]bool{}
	for _, c := range base {
		baseName[c.Command] = true
	}
	// What the reader can reach by a menu press is what the routing lookup resolves: a name that reached the
	// menu has an entry saying which agent command stands behind it.
	reached := map[string]bool{}
	for _, agentName := range b.agentCommandLookup {
		reached[agentName] = true
	}

	wantReached := 0
	for _, c := range captured {
		name := menuName(c.Name)
		if baseName[name] {
			// A name this bridge answers to itself is kept from the agent command - not because the command
			// is not the reader's, but because two doors on one word is one door too many. The requirement of
			// its own that owns this rule is `The bridge owns the command names it answers to`.
			if _, ok := b.agentCommandLookup[name]; ok {
				t.Errorf("the foreign command %q is registered behind %q, which this bridge answers to itself", c.Name, name)
			}
			continue
		}
		wantReached++
		if !reached[c.Name] {
			t.Errorf("the command %q (source %q, origin %q) never reached the offer", c.Name, c.Source, c.SourceInfo.Origin)
		}
	}
	if got := len(resolved) - len(base); got != wantReached {
		t.Fatalf("the menu carries %d agent commands beside this bridge own set, want the %d the agent reported", got, wantReached)
	}

	// A command whose own name the transport cannot spell reaches the menu under the simple name Telegram
	// accepts, and a press on it resolves back to the agent's own spelling.
	if got := b.agentCommandLookup["opsx_propose"]; got != "opsx-propose" {
		t.Fatalf("the /opsx_propose press resolves back to %q rather than to the agent's own spelling", got)
	}
	// What reaches Telegram is what the composition sent, not what the agent answered: the live answer carries
	// skill descriptions of 264, 289, 308 and 433 characters, and every entry the transport accepts is cut at
	// the description budget (menu-single-source-of-truth decision 5). Now that the offer carries the agent's
	// whole answer, this is the assertion that keeps the 2026-11-03 refusal out of the journal again - the day
	// the menu was rejected for the length of 49 agent descriptions.
	for _, entry := range resolved {
		if d := telegram.Characters(entry.Description); d > telegram.CommandDescriptionMaxLen {
			t.Errorf("the menu entry %q carries a %d-character description", entry.Command, d)
		}
	}
}

// TestTheOfferAfterThisProjectShipsNoExtension reads the same composition against the capture taken after
// pibot-wraps-the-global-pi deleted pi-extensions/: 17 commands. Before 2026-11-14 the offer of this project
// was the six opsx prompt templates and nothing else, and the other 11 - the reader's own skills and installed
// commands - had their door on the sessions screen. That door is closed, so the offer is the 17: this is the
// measurement of row 4.5 on the machine answer rather than on a file listing.
func TestTheOfferAfterThisProjectShipsNoExtension(t *testing.T) {
	rootAbs, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve project root: %v", err)
	}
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

	cmds := make([]manager.AgentCommand, 0, len(captured))
	for _, c := range captured {
		cmds = append(cmds, manager.AgentCommand{
			Name: c.Name, Description: c.Description, Source: c.Source,
			SourcePath: c.SourceInfo.Path, Origin: c.SourceInfo.Origin, Scope: c.SourceInfo.Scope,
		})
	}
	h := &stubAgent{dirs: []string{rootAbs}, lastDir: rootAbs, agentCommands: cmds}
	b := &Bot{cfg: &config.Config{WorkingDir: rootAbs}, tg: &fakeTransport{}}
	wireAllPorts(b, h)

	base := append([]telegram.Command{}, homeCommands...)
	resolved := b.menuCommands(context.Background(), 42, base)
	baseName := map[string]bool{}
	for _, c := range base {
		baseName[c.Command] = true
	}
	reached := map[string]bool{}
	for _, agentName := range b.agentCommandLookup {
		reached[agentName] = true
	}
	collisions := 0
	missing := []string{}
	for _, c := range captured {
		if baseName[menuName(c.Name)] {
			collisions++
			continue
		}
		if !reached[c.Name] {
			missing = append(missing, c.Name)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("the offer leaves out %v of the 17 commands the agent reported; only a name this bridge answers to may do that", missing)
	}
	if got, want := len(resolved)-len(base), len(captured)-collisions; got != want {
		t.Fatalf("the menu carries %d agent commands beside this bridge own set, want %d (the 17 reported, %d kept back for a name the bridge owns)", got, want, collisions)
	}
}

// TestAWarmedAnswerWithNoProjectRootOffersOnlyBridgeNamesAndSaysWhy is the other half of the startup rule:
// the offer is decided by the project root the chat works in, and a chat the centre remembers with no
// resolved root gets this bridge own commands only - with the reason in the journal, so an operator does not
// read "agent=0" as a lost command (row 1.2 of command-menu-carries-this-project).
func TestAWarmedAnswerWithNoProjectRootOffersOnlyBridgeNamesAndSaysWhy(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	ft := &fakeTransport{}
	h := &stubAgent{lastDir: "", agentCommands: agentCommandsForFallbackTest(3)}
	b := &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, h)

	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	for name := range registeredNames(ft) {
		if strings.HasPrefix(name, "tool_") {
			t.Fatalf("an agent command was offered without a resolved project root: %q", name)
		}
	}
	recorded := buf.String()
	if !strings.Contains(recorded, "no project root resolved for this chat") || !strings.Contains(recorded, "3 agent command(s) are not offered") {
		t.Fatalf("the missing root was not said as the reason, got %q", recorded)
	}
}

// TestABridgeOwnNameIsNotTakenByAnAgentCommand is the name half of the offer: this bridge answers /logs
// itself, so an agent command that calls itself "logs" - whether the reader installed it or a project ships
// it - must not be registered behind that name. The menu carries exactly one logs, and it resolves to this
// bridge, not to the agent (row 2.2 of command-menu-carries-this-project).
func TestABridgeOwnNameIsNotTakenByAnAgentCommand(t *testing.T) {
	foreign := manager.AgentCommand{Name: "logs", Description: "read the journal", Source: "extension", Origin: "package", Scope: "user", SourcePath: "/home/brom/.pi/agent/npm/node_modules/pi-some-journal/dist/logs.js"}
	own := manager.AgentCommand{Name: "logs", Description: "this project's own logs command", Source: "extension", Scope: "project", SourcePath: agentCommandsTestRoot + "/pi-extensions/logs/extensions/logs.ts"}

	for name, command := range map[string]manager.AgentCommand{"installed in the reader environment": foreign, "shipped by this project": own} {
		t.Run(name, func(t *testing.T) {
			ft := &fakeTransport{}
			b := menuBot(t, ft, command)
			if err := b.applyMenuCommands(context.Background(), 42); err != nil {
				t.Fatalf("applyMenuCommands: %v", err)
			}
			registered := registeredNames(ft)
			hits := 0
			for entry := range registered {
				if entry == "logs" || strings.HasPrefix(entry, "logs_") {
					hits++
				}
			}
			if hits != 1 {
				t.Fatalf("the menu carries %d entries for the name logs, expected this bridge's one: %v", hits, keysOf(registered))
			}
			if got := b.agentCommandLookup["logs"]; got != "" {
				t.Fatalf("the name logs resolves to the agent command %q; this bridge answers /logs itself", got)
			}
		})
	}
}

// TestTheOfferAsksNothingAboutWhoShipsACommand names the field values the live get_commands answer carried on
// 2026-11-06, row by row, and checks them against the rule of 2026-11-14 (every-menu-redrawn-in-its-message,
// row 4.5): what the agent reports for a chat with a resolved project root is offered - a prompt template, an
// extension command, a skill, a package the reader installed, the agent's own command, and an answer that
// carries no path at all. Nothing here asks who ships the command; the offer asks only whether the chat has a
// project at all.
//
// The row for goal-close carries the shape of the pi extension this repo used to ship from pi-extensions/goal,
// which pibot-wraps-the-global-pi deleted on the reader's decision. It stays as the measured field values.
func TestTheOfferAsksNothingAboutWhoShipsACommand(t *testing.T) {
	rootAbs, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve project root: %v", err)
	}
	rows := []struct {
		what      string
		command   manager.AgentCommand
		wantOffer bool
	}{
		{
			what:      "a prompt template this project ships",
			command:   manager.AgentCommand{Name: "opsx-apply", Source: "prompt", Origin: "top-level", Scope: "project", SourcePath: rootAbs + "/.pi/prompts/opsx-apply.md"},
			wantOffer: true,
		},
		{
			what:      "an extension command this project ships, carried by a path inside the root",
			command:   manager.AgentCommand{Name: "goal-close", Source: "extension", Origin: "package", Scope: "user", SourcePath: rootAbs + "/pi-extensions/goal/extensions/goal.ts"},
			wantOffer: true,
		},
		{
			what:      "a skill this project ships, which the reader's own list carries like any other command",
			command:   manager.AgentCommand{Name: "skill:ask-the-master", Source: "skill", Origin: "top-level", Scope: "project", SourcePath: rootAbs + "/.pi/skills/ask-the-master/SKILL.md"},
			wantOffer: true,
		},
		{
			what:      "an extension command the reader installed as a package in his own agent environment",
			command:   manager.AgentCommand{Name: "logs", Source: "extension", Origin: "package", Scope: "user", SourcePath: "/home/brom/.pi/agent/npm/node_modules/pi-background-tasks/dist/extensions/background-tasks.js"},
			wantOffer: true,
		},
		{
			what:      "a command the agent ships itself, whose source names a source id where a path belongs",
			command:   manager.AgentCommand{Name: "mcp", Source: "extension", Origin: "top-level", Scope: "temporary", SourcePath: "builtin:mcp"},
			wantOffer: true,
		},
		{
			what:      "a command whose answer carries no source path at all",
			command:   manager.AgentCommand{Name: "somewhere", Source: "extension", Origin: "top-level", Scope: "user", SourcePath: ""},
			wantOffer: true,
		},
		{
			what:      "a relative value where an absolute path belongs, which is still the reader's command",
			command:   manager.AgentCommand{Name: "relative", Source: "prompt", Origin: "top-level", Scope: "project", SourcePath: ".pi/prompts/relative.md"},
			wantOffer: true,
		},
	}

	cmds := make([]manager.AgentCommand, 0, len(rows))
	for _, r := range rows {
		cmds = append(cmds, r.command)
	}
	offered, heldBack, withoutRoot := offerableAgentCommands(cmds, rootAbs)
	if withoutRoot {
		t.Fatal("a known project root was read as unknown, and the whole offer would be held back")
	}

	got := map[string]bool{}
	for _, c := range offered {
		got[c.Name] = true
	}
	for _, r := range rows {
		if got[r.command.Name] != r.wantOffer {
			t.Errorf("%s: offer answered %v, want %v (source %q, origin %q, scope %q, path %q)",
				r.what, got[r.command.Name], r.wantOffer, r.command.Source, r.command.Origin, r.command.Scope, r.command.SourcePath)
		}
	}
	if heldBack != 0 {
		t.Fatalf("the offer held back %d of the %d commands the agent reported for a chat with a resolved root; only a name may hold one back, and that is counted in ComposeMenuReport", heldBack, len(rows))
	}

	// origin and scope answer the same words for the command this repo used to ship and for the package the
	// reader installed, and the two now get the same answer: the offer asks neither field. The pair is kept
	// because it is the measured reason the old rule could not have worked on origin - and because a future
	// reader tempted to add an origin or a scope check finds this assertion in the way.
	if rows[1].command.Origin != rows[3].command.Origin || rows[1].command.Scope != rows[3].command.Scope {
		t.Fatalf("the two rows meant to prove origin does not decide no longer carry the same origin and scope words")
	}
	if !got[rows[1].command.Name] || !got[rows[3].command.Name] {
		t.Fatalf("two commands answering the same origin and scope words were decided differently: the offer reads " +
			"who ships the command, and since 2026-11-14 it must not")
	}
}
