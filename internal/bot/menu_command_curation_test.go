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
	"github.com/brom/pibot/internal/pi"
	"github.com/brom/pibot/internal/telegram"
)

// What fills the reader's /-menu was measured twice against the live pi in this repo: on 2026-11-03, the day
// Telegram refused the menu for the length of 49 agent descriptions, and on 2026-11-06, after the reader said
// both times what was wrong with it (Master 2026-11-06: «мой список команд сессии забит непонятными командами
// со смайлами вместо описания», «команда должна быть простой и короткой, максимум, одна команда и аргумент,
// хороший пример это команды openspec»). testdata/live_pi_commands_2026-11-06.json is the raw get_commands
// answer captured that day, while this repo still shipped its own pi extension: 34 commands - 18 extension
// commands carried by packages installed under ~/.pi (sourceInfo origin "package", scope "user"), 2 commands
// the agent owns, whose sourceInfo names the source id "builtin" where a path would stand, 8 model-facing
// skills (source word "skill"), 6 prompt templates this project ships under .pi/prompts, and this repo's
// path-carried extension commands goal and goal-close, answered under the repo path like the prompts are. The
// contract those rows wrote and this test pins: the Telegram command list carries exactly the commands whose
// definition resolves inside the project the chat is bound to, and nothing else. Nothing is hidden from the
// reader - the sessions screen still lists all of them.
//
// The goal pair is gone from the machine (pibot-wraps-the-global-pi deleted pi-extensions/), and the capture
// is kept as it was answered, because the rule it measures has to be checked against the answer that produced
// the rule. What the same project answers after the removal is the second capture this file reads:
// testdata/live_pi_commands_2026-11-06_after_extensions_removed.json, 17 commands, and the offer of this
// project is the six opsx prompt templates and nothing else.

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

// TestTheTelegramCommandMenuOffersOnlyCommandsThisProjectCarries drives the captured live answer through the
// real composition, with the chat bound to this very repo (the test runs in internal/bot, so the project root
// resolves from the working directory). Every expectation is derived from the capture itself, so the test
// cannot drift from what the machine answered.
func TestTheTelegramCommandMenuOffersOnlyCommandsThisProjectCarries(t *testing.T) {
	rootAbs, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve project root: %v", err)
	}
	captured := capturedPiCommands20261106(t)

	var cmds []pi.AgentCommand
	for _, c := range captured {
		cmds = append(cmds, pi.AgentCommand{
			Name: c.Name, Description: c.Description, Source: c.Source,
			SourcePath: c.SourceInfo.Path, Origin: c.SourceInfo.Origin, Scope: c.SourceInfo.Scope,
		})
	}
	h := &stubAgent{dirs: []string{rootAbs}, lastDir: rootAbs, agentCommands: cmds}
	b := &Bot{cfg: &config.Config{WorkingDir: rootAbs}, tg: &fakeTransport{}}
	wireAllPorts(b, h)

	base := append([]telegram.Command{}, homeCommands...)
	resolved := b.menuCommands(context.Background(), 42, base)
	offered := map[string]bool{}
	for _, c := range resolved {
		offered[c.Command] = true
	}

	wantOffered := 0
	for _, c := range captured {
		name := menuName(c.Name)
		path := c.SourceInfo.Path
		inside := path != "" && (path == rootAbs || strings.HasPrefix(path, rootAbs+string(filepath.Separator)))
		switch {
		case c.Source == "skill":
			// A skill is a prompt for the model: the pile the reader called «команды со смайлами вместо
			// описания» (the offer rule command-menu-carries-this-project took over from the withdrawn
			// goal-close-act-and-abort-recovery). It stays off the list, even when this project ships it.
			if offered[name] {
				t.Errorf("skill %q is offered to the reader as a command", c.Name)
			}
		case !inside:
			// A package installed into the reader's agent environment, or the agent's own command
			// answered with a source id instead of a path: not this project's menu. The name may still
			// stand in the list when this bridge owns it itself (/logs is this daemon's own command) - what
			// must not happen is a foreign command winning that name, so the check is on the routing entry:
			// no held-back command may resolve from a menu press.
			if got := b.agentCommandLookup[name]; got != "" {
				t.Errorf("agent environment command %q (origin %q, path %q) is registered behind the menu name %q", c.Name, c.SourceInfo.Origin, path, name)
			}
		default:
			wantOffered++
			if !offered[name] {
				t.Errorf("this project's command %q is missing from the offer", c.Name)
			}
		}
	}
	// The polluted capture of 2026-11-06 answers 8 such commands: the six opsx prompt templates and the two
	// commands of the pi extension this repo carried then. The loop above checks each of them by name; what is
	// checked here is that the offer is exactly the base set plus those eight - nothing entered the menu
	// beside them.
	if got := len(resolved) - len(base); got != wantOffered || wantOffered != 8 {
		t.Fatalf("the menu carries %d agent commands, expected the %d this project carries", got, wantOffered)
	}

	// A project-carried command whose own name the transport cannot spell reaches the menu under the simple
	// name Telegram accepts, and a press on it resolves back to the agent's own spelling (the same shape the
	// withdrawn close command was measured on: a one-word command the reader can tap).
	if !offered["opsx_propose"] {
		t.Fatalf("the prompt template /opsx-propose is not in the offer under the name the transport carries: %v", offered)
	}
	if got := b.agentCommandLookup["opsx_propose"]; got != "opsx-propose" {
		t.Fatalf("the /opsx_propose press resolves back to %q rather than to the agent's own spelling", got)
	}
	for _, c := range captured {
		if c.Source == "skill" || c.Name == "goal" || c.Name == "goal-close" {
			continue
		}
		if d := telegram.Characters(c.Description); d > telegram.CommandDescriptionMaxLen {
			t.Errorf("the offer of %q would carry a %d-character description", c.Name, d)
		}
	}
}

// TestTheOfferAfterThisProjectShipsNoExtension reads the same composition against the capture taken after
// pibot-wraps-the-global-pi deleted pi-extensions/: 17 commands, of which 6 prompt templates this project
// ships. It is the offer as the reader gets it now, and it checks the removal by the machine answer rather
// than by the file listing.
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

	cmds := make([]pi.AgentCommand, 0, len(captured))
	for _, c := range captured {
		cmds = append(cmds, pi.AgentCommand{
			Name: c.Name, Description: c.Description, Source: c.Source,
			SourcePath: c.SourceInfo.Path, Origin: c.SourceInfo.Origin, Scope: c.SourceInfo.Scope,
		})
	}
	h := &stubAgent{dirs: []string{rootAbs}, lastDir: rootAbs, agentCommands: cmds}
	b := &Bot{cfg: &config.Config{WorkingDir: rootAbs}, tg: &fakeTransport{}}
	wireAllPorts(b, h)

	base := append([]telegram.Command{}, homeCommands...)
	resolved := b.menuCommands(context.Background(), 42, base)

	var offeredNames []string
	for _, c := range resolved {
		for _, want := range []string{"opsx_apply", "opsx_archive", "opsx_explore", "opsx_propose", "opsx_sync", "opsx_update"} {
			if c.Command == want {
				offeredNames = append(offeredNames, want)
			}
		}
		if strings.HasPrefix(c.Command, "goal") || strings.HasPrefix(c.Command, "skill_") {
			t.Errorf("the offer carries %q, which this project no longer ships", c.Command)
		}
	}
	if len(offeredNames) != 6 {
		t.Fatalf("the offer carries the agent commands %v, expected the six opsx prompt templates", offeredNames)
	}
	if got := len(resolved) - len(base); got != 6 {
		t.Fatalf("the menu carries %d agent commands beside this bridge own set, expected 6", got)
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
	foreign := pi.AgentCommand{Name: "logs", Description: "read the journal", Source: "extension", Origin: "package", Scope: "user", SourcePath: "/home/brom/.pi/agent/npm/node_modules/pi-some-journal/dist/logs.js"}
	own := pi.AgentCommand{Name: "logs", Description: "this project's own logs command", Source: "extension", Scope: "project", SourcePath: agentCommandsTestRoot + "/pi-extensions/logs/extensions/logs.ts"}

	for name, command := range map[string]pi.AgentCommand{"installed in the reader environment": foreign, "shipped by this project": own} {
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

// TestTheOfferDecidesBySourcePathAndSourceWord names the decision row by row, with the field values the live
// get_commands answer carried on 2026-11-06, and checks them against the offer rule of
// command-menu-carries-this-project: a command is offered when its definition path resolves inside the project
// the chat is bound to, and held back for a skill, for a path outside that root, and for an answer that carries
// no path at all.
//
// The row for goal-close carries the shape of the pi extension this repo used to ship from
// pi-extensions/goal, which pibot-wraps-the-global-pi deleted on the reader's decision. It is kept here as the
// measured field values, not as a command this project offers: an extension command this project ships is
// offered by its path, and goal-close was measured answering exactly that way (the file it names no longer
// exists, and no path check is involved in this decision, so the value stays readable as evidence).
func TestTheOfferDecidesBySourcePathAndSourceWord(t *testing.T) {
	rootAbs, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve project root: %v", err)
	}
	rows := []struct {
		what      string
		command   pi.AgentCommand
		wantOffer bool
	}{
		{
			what:      "a prompt template this project ships",
			command:   pi.AgentCommand{Name: "opsx-apply", Source: "prompt", Origin: "top-level", Scope: "project", SourcePath: rootAbs + "/.pi/prompts/opsx-apply.md"},
			wantOffer: true,
		},
		{
			what:      "an extension command this project ships, carried by a path inside the root",
			command:   pi.AgentCommand{Name: "goal-close", Source: "extension", Origin: "package", Scope: "user", SourcePath: rootAbs + "/pi-extensions/goal/extensions/goal.ts"},
			wantOffer: true,
		},
		{
			what:      "a skill this project ships, which is a prompt for the model rather than a command for the reader",
			command:   pi.AgentCommand{Name: "skill:ask-the-master", Source: "skill", Origin: "top-level", Scope: "project", SourcePath: rootAbs + "/.pi/skills/ask-the-master/SKILL.md"},
			wantOffer: false,
		},
		{
			what:      "an extension command the reader installed as a package in his own agent environment",
			command:   pi.AgentCommand{Name: "logs", Source: "extension", Origin: "package", Scope: "user", SourcePath: "/home/brom/.pi/agent/npm/node_modules/pi-background-tasks/dist/extensions/background-tasks.js"},
			wantOffer: false,
		},
		{
			what:      "a command the agent ships itself, whose source names a source id where a path belongs",
			command:   pi.AgentCommand{Name: "mcp", Source: "extension", Origin: "top-level", Scope: "temporary", SourcePath: "builtin:mcp"},
			wantOffer: false,
		},
		{
			what:      "a command whose answer carries no source path at all",
			command:   pi.AgentCommand{Name: "somewhere", Source: "extension", Origin: "top-level", Scope: "user", SourcePath: ""},
			wantOffer: false,
		},
		{
			what:      "a relative value where an absolute path belongs, which must not be joined onto the root",
			command:   pi.AgentCommand{Name: "relative", Source: "prompt", Origin: "top-level", Scope: "project", SourcePath: ".pi/prompts/relative.md"},
			wantOffer: false,
		},
	}

	cmds := make([]pi.AgentCommand, 0, len(rows))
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
	if want := len(rows) - 2; heldBack != want {
		t.Fatalf("the log line would name %d held-back command(s), want %d", heldBack, want)
	}

	// origin answers the same words for the project-shipped extension command and for the one the reader
	// installed as a package, and the two get opposite answers: what decides is the path, never origin. This is
	// why the rule does not consult origin, and a future reader who is tempted to add an origin check should
	// find this assertion in the way.
	if rows[1].command.Origin != rows[3].command.Origin || rows[1].command.Scope != rows[3].command.Scope {
		t.Fatalf("the two rows meant to prove origin does not decide no longer carry the same origin and scope words")
	}
	if got[rows[1].command.Name] == got[rows[3].command.Name] {
		t.Fatal("two commands answering the same origin and scope words were decided the same way: the offer reads " +
			"origin, and it must read the path the definition resolves to")
	}
}
