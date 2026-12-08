package telegram

import (
	"bytes"
	"context"
	"errors"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/telegram"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

// These tests pin the command-menu contract with Telegram: the names and
// descriptions the bot derives must be the ones Telegram accepts, a collision
// must not silently drop an agent command, and a registration Telegram rejected
// must not be remembered as applied.

var commandNameRe = regexp.MustCompile(`^[a-z0-9_]+$`)

func menuBot(t *testing.T, ft *fakeTransport, commands ...agent.CommandSpec) *Bot {
	t.Helper()
	h := &stubAgent{agentCommands: commands}
	// Agent commands are only merged while a session is bound.
	h.lastDir = "/tmp/some-project"
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, h)
	return b
}

func registeredNames(ft *fakeTransport) map[string]string {
	names := map[string]string{}
	for _, c := range ft.lastSetCommands {
		names[c.Command] = c.Description
	}
	return names
}

// TestAgentCommandNameFitsTelegramCommandContract is the name half of the
// BotCommand contract: 1-32 characters of a-z0-9_, never edge separators.
func TestAgentCommandNameFitsTelegramCommandContract(t *testing.T) {
	cases := []struct {
		agentName string
		want      string
	}{
		{"/deploy", "deploy"},
		{"My Tool: Run!", "my_tool_run"},
		// Edge separators are what Telegram does not take; underscores inside
		// the name are part of the agent's own name and stay.
		{"__leading__and__trailing__", "leading__and__trailing"},
		{"Claude Cache", "claude_cache"},
	}
	ft := &fakeTransport{}
	agentCommands := make([]agent.CommandSpec, 0, len(cases)+1)
	for _, c := range cases {
		agentCommands = append(agentCommands, agent.CommandSpec{Name: c.agentName, Description: c.agentName + " description", Kind: "extension", SourcePath: "/tmp/some-project/pi-extensions/cmd/extensions/cmd.ts"})
	}
	agentCommands = append(agentCommands, agent.CommandSpec{
		Name: "very_long_agent_command_name_that_exceeds_thirty_two_characters", Description: "long", Kind: "extension",
		SourcePath: "/tmp/some-project/pi-extensions/very_long_agent_command_name_that_exceeds_thirty_two_characters/extensions/very_long_agent_command_name_that_exceeds_thirty_two_characters.ts",
	})
	b := menuBot(t, ft, agentCommands...)
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	names := registeredNames(ft)
	for _, c := range cases {
		if _, ok := names[c.want]; !ok {
			t.Fatalf("agent command %q must be registered as %q, got menu %v", c.agentName, c.want, keysOf(names))
		}
	}

	// The over-long name has to come back within Telegram's limit, made only of
	// the allowed charset, and still recognizably the agent's own command.
	var shortened string
	for name := range names {
		if strings.HasPrefix(name, "very_long") {
			shortened = name
		}
	}
	if shortened == "" {
		t.Fatalf("the over-long agent command is missing from the menu: %v", keysOf(names))
	}
	if len(shortened) > 32 {
		t.Fatalf("registered name %q is %d characters; Telegram accepts at most 32", shortened, len(shortened))
	}
	if !commandNameRe.MatchString(shortened) {
		t.Fatalf("registered name %q is outside the a-z0-9_ charset", shortened)
	}
	if strings.HasPrefix(shortened, "_") || strings.HasSuffix(shortened, "_") {
		t.Fatalf("registered name %q begins or ends with a separator", shortened)
	}
	if !strings.HasPrefix("very_long_agent_command_name_that_exceeds", shortened) {
		t.Fatalf("shortened name %q is not the agent's command name shortened", shortened)
	}
}

// TestAgentCommandNameWithoutUsableCharsIsNotRegistered: a name with no letter
// or digit would be a separator-only command Telegram does not accept.
func TestAgentCommandNameWithoutUsableCharsIsNotRegistered(t *testing.T) {
	ft := &fakeTransport{}
	b := menuBot(t, ft, agent.CommandSpec{Name: "!!!", Description: "no usable characters", Kind: "extension", SourcePath: "/tmp/some-project/pi-extensions/___/extensions/___.ts"})
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	names := registeredNames(ft)
	for name := range names {
		if !commandNameRe.MatchString(name) || strings.HasPrefix(name, "_") || strings.HasSuffix(name, "_") {
			t.Fatalf("separator-only command registered as %q: %v", name, keysOf(names))
		}
	}
	if b.agentCommandLookup[""] != "" {
		t.Fatalf("a name with no usable characters entered the routing lookup: %v", b.agentCommandLookup)
	}
}

// TestCollidingAgentCommandNamesStayDistinct: two agent commands that normalize
// to the same name must both reach the menu, each resolving to its own command. Both of them are
// commands this project ships - the offer rule of command-menu-carries-this-project takes a foreign
// twin or a skill out of the running before the naming step is ever reached.
func TestCollidingAgentCommandNamesStayDistinct(t *testing.T) {
	first := agent.CommandSpec{Name: "My Tool: run", Description: "first tool", Kind: "extension", SourcePath: "/tmp/some-project/pi-extensions/my_tool__run/extensions/my_tool__run.ts"}
	second := agent.CommandSpec{Name: "My Tool/run", Description: "second tool", Kind: "prompt", Scope: "project", SourcePath: "/tmp/some-project/.pi/prompts/my-tool-run.md"}
	ft := &fakeTransport{}
	b := menuBot(t, ft, first, second)
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}

	names := registeredNames(ft)
	matches := []string{}
	for name := range names {
		if strings.HasPrefix(name, "my_tool_run") {
			matches = append(matches, name)
		}
	}
	if len(matches) != 2 {
		t.Fatalf("both colliding commands must be registered, got %v in menu %v", matches, keysOf(names))
	}
	resolved := map[string]bool{}
	for _, name := range matches {
		agent := b.agentCommandLookup[name]
		if agent == "" {
			t.Fatalf("registered name %q does not resolve to an agent command: %v", name, b.agentCommandLookup)
		}
		if len(name) > 32 || !commandNameRe.MatchString(name) {
			t.Fatalf("registered name %q is outside the command-name contract", name)
		}
		resolved[agent] = true
	}
	for _, want := range []string{first.Name, second.Name} {
		if !resolved[want] {
			t.Fatalf("agent command %q is not reachable from the menu: %v", want, b.agentCommandLookup)
		}
	}
}

// TestLongAgentCommandDescriptionIsShortenedWhole: Telegram counts 1-256
// characters, and a byte slice can cut a multi-byte character in half.
func TestLongAgentCommandDescriptionIsShortenedWhole(t *testing.T) {
	long := strings.Repeat("descriçi ", 60) + "𝔐" // characters outside ASCII plus an astral character
	ft := &fakeTransport{}
	b := menuBot(t, ft, agent.CommandSpec{Name: "verbose", Description: long, Kind: "extension", SourcePath: "/tmp/some-project/pi-extensions/verbose/extensions/verbose.ts"})
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	names := registeredNames(ft)
	got, ok := names["verbose"]
	if !ok {
		t.Fatalf("the command is missing from the menu: %v", keysOf(names))
	}
	if units := len(utf16.Encode([]rune(got))); units > 256 {
		t.Fatalf("description is %d characters (UTF-16 units); Telegram accepts at most 256", units)
	}
	if !utf8.ValidString(got) {
		t.Fatalf("shortened description is not valid UTF-8: %q", got)
	}
	if strings.ContainsRune(got, utf8.RuneError) {
		t.Fatalf("shortened description contains a half-cut character: %q", got)
	}
	if got == "" {
		t.Fatalf("shortened description is empty")
	}
}

// TestMenuRegistrationFailureIsNotCached: a set Telegram rejected has to be tried again, not
// remembered as applied. How many attempts one state costs is not the point - since row 4.12 a
// refusal is answered with a narrowed second offer - so what is pinned here is that no refused
// set is ever recorded as applied: the next menu state still goes to Telegram instead of being
// skipped by a remembered signature.
func TestMenuRegistrationFailureIsNotCached(t *testing.T) {
	ft := &fakeTransport{setCommandsErr: errors.New("can't parse BotCommand: Can't find field \"command\"")}
	b := menuBot(t, ft, agent.CommandSpec{Name: "deploy", Description: "Deploy the service", Kind: "extension", SourcePath: "/tmp/some-project/pi-extensions/deploy/extensions/deploy.ts"})
	ctx := context.Background()
	if err := b.applyMenuCommands(ctx, 42); err == nil {
		t.Fatalf("a failed registration must be reported to the caller")
	}
	refused := menuOffers(ft)
	if refused < 1 {
		t.Fatal("the refused menu was never offered to Telegram at all")
	}

	ft.setCommandsErr = nil
	if err := b.applyMenuCommands(ctx, 42); err != nil {
		t.Fatalf("applyMenuCommands after the failure: %v", err)
	}
	if menuOffers(ft) <= refused {
		t.Fatalf("a rejected command set was recorded as applied: %d registration(s) sent for one menu state", menuOffers(ft))
	}
}

// TestLiveMenuNamesAreNotRenamed pins the menu this bridge registers for a session chat, so tightening
// the name rules cannot move a command the reader already uses: each name below is spelled exactly as
// the transport spells the agent's own command, and no offered entry carries a suffix or a truncation.
func TestLiveMenuNamesAreNotRenamed(t *testing.T) {
	agentCommands := piCommandsForMenuTest()
	ft := &fakeTransport{}
	b := menuBot(t, ft, agentCommands...)
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	names := registeredNames(ft)
	for _, want := range liveMenuCommandNames() {
		if _, ok := names[want]; !ok {
			t.Fatalf("the menu changed: %q is no longer registered (got %v)", want, keysOf(names))
		}
	}
	// A command this project ships reaches the menu under the transport spelling of its own name - the
	// hyphen becomes an underscore and nothing else happens to it.
	for _, want := range []string{"opsx-apply", "opsx-propose", "opsx-update"} {
		if _, ok := names[menuName(want)]; !ok {
			t.Fatalf("the project command %q is not offered under %q", want, menuName(want))
		}
	}
	// Every command the agent reported reaches the menu under the transport spelling of its own name - the
	// reader's own installed extension commands and the model's skills included. Until 2026-11-14 the foreign
	// ones and the skills were held back here, because the sessions screen carried a control for each of them.
	// That screen no longer does (every-menu-redrawn-in-its-message rows 4.1 and 4.5), so the list is where the
	// reader meets them. What stays held out is a name this bridge answers to itself, which
	// TestABridgeOwnNameIsNotTakenByAnAgentCommand pins.
	for _, want := range []string{"blackhole", "blackhole_memory", "kill", "skill_relay", "skill_log_diagnosis"} {
		if _, ok := names[want]; !ok {
			t.Fatalf("%q is not offered although the agent reported it", want)
		}
	}
	for name := range names {
		if len(name) > 32 {
			t.Fatalf("registered name %q exceeds Telegram's 32 character limit", name)
		}
	}
}

// TestMenuReRegistersWhenAgentCommandsBecomeKnown is the regression Master hit: the
// first menu application after a restart happens while the agent process is not up
// yet, so the resolved menu carries only the bot's own commands. When the agent
// commands become known afterwards, the contextual set name has not changed at all —
// only the menu content has — and the menu must still be re-registered.
func TestMenuReRegistersWhenAgentCommandsBecomeKnown(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{}
	h.lastDir = "/tmp/some-project" // the session was bound before the restart
	agentStub := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub)

	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	if menuOffers(ft) != 1 {
		t.Fatalf("expected the first registration, got %d", menuOffers(ft))
	}
	for _, c := range ft.lastSetCommands {
		if c.Command == "deploy" {
			t.Fatalf("agent command registered before the agent exposed it")
		}
	}

	// The agent process is up and reports its own command. Nothing about the
	// contextual state changed, so only the resolved menu can drive the decision.
	h.agentCommands = []agent.CommandSpec{{Name: "deploy", Description: "Deploy the service", Kind: "extension", SourcePath: "/tmp/some-project/pi-extensions/deploy/extensions/deploy.ts"}}
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	if menuOffers(ft) != 2 {
		t.Fatalf("expected a second registration once the agent commands became known, got %d", menuOffers(ft))
	}
	if got := registeredNames(ft)["deploy"]; got != "Deploy the service" {
		t.Fatalf("expected the agent command in the re-registered menu, got %q (menu: %v)", got, ft.lastSetCommands)
	}
}

// TestIdenticalMenuIsRegisteredOnce keeps the quiet half of the rule: re-registration
// is driven by the resolved list, so a list that did not change is not sent twice.
func TestIdenticalMenuIsRegisteredOnce(t *testing.T) {
	ft := &fakeTransport{}
	b := menuBot(t, ft, agent.CommandSpec{Name: "deploy", Description: "Deploy the service", Kind: "extension", SourcePath: "/tmp/some-project/pi-extensions/deploy/extensions/deploy.ts"})
	for i := 0; i < 3; i++ {
		if err := b.applyMenuCommands(context.Background(), 42); err != nil {
			t.Fatalf("applyMenuCommands %d: %v", i, err)
		}
	}
	// "Once" counts per scope from the scope rule on (see TestTheMenuIsRegisteredInEveryScopeTheReaderCouldBeReadIn):
	// three identical applies must add no re-registration at all, so the writes are exactly the advertised
	// scopes - one per scope, and nothing for the applies that changed nothing.
	if want := len(telegram.AdvertScopes()); len(ft.setCommands) != want {
		t.Fatalf("expected one registration per advertised scope (%d) for an unchanged menu, got %d", want, len(ft.setCommands))
	}
}

// TestRegisteredMenuStaysInsideTelegramCommandCountLimit: Telegram accepts at most 100
// BotCommand entries per scope and rejects a larger list outright, which would leave the
// bot with no menu at all. The bot's own commands must survive such an agent set.
func TestRegisteredMenuStaysInsideTelegramCommandCountLimit(t *testing.T) {
	ft := &fakeTransport{}
	fromAgent := make([]agent.CommandSpec, 0, 95)
	for i := 0; i < 95; i++ {
		fromAgent = append(fromAgent, agent.CommandSpec{
			Name:        "tool_" + strconv.Itoa(i),
			Description: "agent tool " + strconv.Itoa(i),
			Kind:        "extension",
			SourcePath:  "/tmp/some-project/pi-extensions/tool_/extensions/tool_.ts",
		})
	}
	b := menuBot(t, ft, fromAgent...)
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	registered := registeredNames(ft)
	if len(ft.lastSetCommands) > telegram.MenuCommandsMax {
		t.Fatalf("registered %d commands, Telegram accepts at most %d", len(ft.lastSetCommands), telegram.MenuCommandsMax)
	}
	for _, own := range []string{"start", "help", "new", "project", "info", "logs", "status", "compact", "stop", "detach"} {
		if _, ok := registered[own]; !ok {
			t.Fatalf("the bot's own command /%s was dropped to fit the limit", own)
		}
	}
	if _, ok := registered["tool_0"]; !ok {
		t.Fatalf("expected the agent commands that fit to be registered")
	}
	if _, ok := registered["tool_94"]; ok {
		t.Fatalf("expected the agent commands beyond Telegram's limit to be dropped")
	}
}

// TestMenuWithinTelegramCommandCountLimitIsRegisteredWhole: the cap must not trim a
// menu Telegram would have accepted.
func TestMenuWithinTelegramCommandCountLimitIsRegisteredWhole(t *testing.T) {
	ft := &fakeTransport{}
	fromAgent := make([]agent.CommandSpec, 0, 5)
	for i := 0; i < 5; i++ {
		fromAgent = append(fromAgent, agent.CommandSpec{Name: "fit_" + strconv.Itoa(i), Description: "fits", Kind: "extension", SourcePath: "/tmp/some-project/pi-extensions/fit_/extensions/fit_.ts"})
	}
	b := menuBot(t, ft, fromAgent...)
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	registered := registeredNames(ft)
	for i := 0; i < 5; i++ {
		if _, ok := registered["fit_"+strconv.Itoa(i)]; !ok {
			t.Fatalf("command fit_%d was not registered although the menu fit the limit", i)
		}
	}
}

// TestAcceptedMenuRegistrationRecordsItsComposition is the observability the journal
// lacked: a menu that surfaced no agent command and a menu that surfaced every one of
// them looked identical there.
func TestAcceptedMenuRegistrationRecordsItsComposition(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	ft := &fakeTransport{}
	b := menuBot(t, ft, agent.CommandSpec{Name: "deploy", Description: "Deploy the service", Kind: "extension", SourcePath: "/tmp/some-project/pi-extensions/deploy/extensions/deploy.ts"})
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	recorded := buf.String()
	if !strings.Contains(recorded, "menu registered") {
		t.Fatalf("expected one menu registration record, got %q", recorded)
	}
	// 15 contextual commands plus the agent's one command. The contextual set grew with the restart command,
	// again with /name (row 13.4, the session naming door), again with /reboot (emergency-stop-for-runs row 8,
	// the emergency door), again with /files (files-travel-between-the-chat-and-the-project row 2.1, the
	// reader's door onto his own project's files), and again with /thinking (pibot-selects-its-reasoning-level
	// row 4.1, the reasoning-level door), and the record has to name what it offers.
	if !strings.Contains(recorded, "total=16") || !strings.Contains(recorded, "agent=1") {
		t.Fatalf("expected the record to name the composition (total and agent counts), got %q", recorded)
	}
}

// piCommandsForMenuTest is what the live agent answers for a chat bound to /tmp/some-project, in the
// names the agent itself reports and with the provenance the live get_commands answer carries: the
// commands the reader installed himself are answered under ~/.pi, this project's prompt templates are
// answered under the project, and a skill is named by the source word "skill". Which of them reach the
// reader's menu is the offer rule of command-menu-carries-this-project, and liveMenuCommandNames below
// is the answer this bridge gives for that set today.
func piCommandsForMenuTest() []agent.CommandSpec {
	foreign := []string{
		"blackhole", "blackhole-memory", "blackhole-recall", "blackhole-export",
		"claude-cache", "fusion", "fusion-models", "bg", "tasks", "bg-tasks",
		"bg-clear", "bg-update", "jobs", "kill", "llama", "mcp", "relay",
		"relay-worktree", "worktree",
	}
	templates := []string{
		"opsx-apply", "opsx-archive", "opsx-explore", "opsx-propose", "opsx-sync", "opsx-update",
	}
	skills := []string{
		"log-diagnosis", "openspec-apply-change", "openspec-archive-change",
		"openspec-explore", "openspec-propose", "openspec-sync-specs",
		"openspec-update-change", "relay", "relay-runner",
	}
	commands := make([]agent.CommandSpec, 0, len(foreign)+len(templates)+len(skills))
	for _, name := range foreign {
		commands = append(commands, agent.CommandSpec{
			Name: name, Description: name + " command", Kind: "extension",
			Origin: "package", Scope: "user",
			SourcePath: "/home/brom/.pi/agent/npm/node_modules/pi-menu-fixture/dist/" + name + ".js",
		})
	}
	for _, name := range templates {
		commands = append(commands, agent.CommandSpec{
			Name: name, Description: name + " command", Kind: "prompt",
			Origin: "top-level", Scope: "project",
			SourcePath: agentCommandsTestRoot + "/.pi/prompts/" + name + ".md",
		})
	}
	for _, name := range skills {
		commands = append(commands, agent.CommandSpec{
			Name: "skill:" + name, Description: name + " skill", Kind: "skill",
			Scope:      "project",
			SourcePath: agentCommandsTestRoot + "/.pi/skills/" + name + "/SKILL.md",
		})
	}
	return commands
}

// liveMenuCommandNames are the menu entries this bridge registers for a session chat with the agent
// command set above: this bridge own commands, and the agent commands the offer rule lets through - the
// commands this project ships, spelled the way the transport can spell them. It used to list every name
// the agent reported, foreign packages and skills included; the offer rule of
// command-menu-carries-this-project holds those back on purpose (Master 2026-11-06: «команда должна быть
// простой и короткой, максимум, одна команда и аргумент»), and a command that is no longer offered is
// absent from the menu, not renamed.
func liveMenuCommandNames() []string {
	return []string{
		"start", "help", "new", "project", "info", "logs",
		"status", "compact", "stop", "detach",
		"opsx_apply", "opsx_archive", "opsx_explore", "opsx_propose", "opsx_sync", "opsx_update",
	}
}

func keysOf(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// TestRunStartReRegistersMenuWithAgentCommands is the live shape of the frozen
// menu: the contextual menu is registered once when a session is bound, which is
// typically before any agent process exists, so it carries no agent command. When
// the run starts the agent is there and its commands are known, so starting the
// run has to re-apply the menu — otherwise the resolved-too-early set stays
// registered for the rest of the process's life and the user reads the agent's
// commands as permanently missing.
func TestRunStartReRegistersMenuWithAgentCommands(t *testing.T) {
	ft := &fakeTransport{}
	h := &stubAgent{lastDir: "/tmp/some-project"} // a session is bound: agent commands merge in
	agentStub2 := h
	b := &Bot{cfg: &Settings{WorkingDir: "/tmp"}, tg: ft}
	wireAllPorts(b, agentStub2)
	ctx := context.Background()

	// First application: no agent process yet, so the menu is the contextual one.
	h.agentCommands = nil
	if err := b.applyMenuCommands(ctx, 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	ctxNames := map[string]bool{}
	for _, c := range homeCommands {
		ctxNames[c.Command] = true
	}
	for _, c := range sessionCommands {
		ctxNames[c.Command] = true
	}
	names := registeredNames(ft)
	for name := range names {
		if !ctxNames[name] {
			t.Fatalf("the menu registered before the agent exists must carry no agent command, got %q", name)
		}
	}
	before := menuOffers(ft)

	// The agent comes up: its commands become known, and the run starts.
	h.agentCommands = []agent.CommandSpec{{Name: "deploy", Description: "Deploy the app", Kind: "extension", SourcePath: "/tmp/some-project/pi-extensions/deploy/extensions/deploy.ts"}}
	b.StreamStartHandler(ctx, 42)

	names = registeredNames(ft)
	if _, ok := names["deploy"]; ok {
		return // registered as required
	}
	t.Errorf("starting a run must re-register the menu with the agent's commands: menu stayed %v after %d registration(s) (was %d before)",
		keysOf(names), menuOffers(ft), before)
}
