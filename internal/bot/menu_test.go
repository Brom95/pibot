package bot

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/pi"
)

// These tests pin the command-menu contract with Telegram: the names and
// descriptions the bot derives must be the ones Telegram accepts, a collision
// must not silently drop an agent command, and a registration Telegram rejected
// must not be remembered as applied.

var commandNameRe = regexp.MustCompile(`^[a-z0-9_]+$`)

func menuBot(t *testing.T, ft *fakeTransport, commands ...pi.AgentCommand) *Bot {
	t.Helper()
	h := &fakeHarness{agentCommands: commands}
	// Agent commands are only merged while a session is bound.
	h.lastDir = "/tmp/some-project"
	return &Bot{cfg: &config.Config{WorkingDir: "/tmp"}, tg: ft, pi: h}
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
	agentCommands := make([]pi.AgentCommand, 0, len(cases)+1)
	for _, c := range cases {
		agentCommands = append(agentCommands, pi.AgentCommand{Name: c.agentName, Description: c.agentName + " description", Source: "extension"})
	}
	agentCommands = append(agentCommands, pi.AgentCommand{
		Name: "very_long_agent_command_name_that_exceeds_thirty_two_characters", Description: "long", Source: "extension",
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
	b := menuBot(t, ft, pi.AgentCommand{Name: "!!!", Description: "no usable characters", Source: "extension"})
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
// to the same name must both reach the menu, each resolving to its own command.
func TestCollidingAgentCommandNamesStayDistinct(t *testing.T) {
	first := pi.AgentCommand{Name: "My Tool: run", Description: "first tool", Source: "extension"}
	second := pi.AgentCommand{Name: "My Tool/run", Description: "second tool", Source: "skill"}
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
	long := strings.Repeat("полезное ", 60) + "𝔐" // Cyrillic plus an astral character
	ft := &fakeTransport{}
	b := menuBot(t, ft, pi.AgentCommand{Name: "verbose", Description: long, Source: "extension"})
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

// TestMenuRegistrationFailureIsNotCached: a set Telegram rejected has to be tried
// again, not remembered as applied.
func TestMenuRegistrationFailureIsNotCached(t *testing.T) {
	ft := &fakeTransport{setCommandsErr: errors.New("can't parse BotCommand: Can't find field \"command\"")}
	b := menuBot(t, ft, pi.AgentCommand{Name: "deploy", Description: "Deploy the service", Source: "extension"})
	ctx := context.Background()
	if err := b.applyMenuCommands(ctx, 42); err == nil {
		t.Fatalf("a failed registration must be reported to the caller")
	}
	if len(ft.setCommands) != 1 {
		t.Fatalf("expected the failed registration to be attempted once, got %d", len(ft.setCommands))
	}

	ft.setCommandsErr = nil
	if err := b.applyMenuCommands(ctx, 42); err != nil {
		t.Fatalf("applyMenuCommands after the failure: %v", err)
	}
	if len(ft.setCommands) != 2 {
		t.Fatalf("a rejected command set was recorded as applied: %d registration(s) sent for %d menu states", len(ft.setCommands), 1)
	}
}

// TestLiveMenuNamesAreNotRenamed pins the menu the bot has registered live, so
// tightening the name rules cannot move a command the user already uses.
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
	for name := range names {
		if len(name) > 32 {
			t.Fatalf("registered name %q exceeds Telegram's 32 character limit", name)
		}
	}
}

// piCommandsForMenuTest is the agent command set the live bot exposes today, in
// the names the agent itself reports.
func piCommandsForMenuTest() []pi.AgentCommand {
	core := []string{
		"blackhole", "blackhole-memory", "blackhole-recall", "blackhole-export",
		"claude-cache", "fusion", "fusion-models", "bg", "tasks", "bg-tasks",
		"bg-clear", "bg-update", "jobs", "kill", "llama", "mcp", "relay",
		"relay-worktree", "worktree", "opsx-apply", "opsx-archive", "opsx-explore",
		"opsx-propose", "opsx-sync", "opsx-update",
	}
	skills := []string{
		"log-diagnosis", "openspec-apply-change", "openspec-archive-change",
		"openspec-explore", "openspec-propose", "openspec-sync-specs",
		"openspec-update-change", "relay", "relay-runner",
	}
	commands := make([]pi.AgentCommand, 0, len(core)+len(skills))
	for _, name := range core {
		commands = append(commands, pi.AgentCommand{Name: name, Description: name + " command", Source: "core"})
	}
	for _, name := range skills {
		commands = append(commands, pi.AgentCommand{Name: "skill:" + name, Description: name + " skill", Source: "skill"})
	}
	return commands
}

// liveMenuCommandNames are the commands the bot currently has registered in
// Telegram, read from the live menu.
func liveMenuCommandNames() []string {
	return []string{
		"start", "help", "new", "project", "info", "logs",
		"status", "compact", "stop", "detach",
		"blackhole", "blackhole_memory", "blackhole_recall", "blackhole_export",
		"claude_cache", "fusion", "fusion_models", "bg", "tasks", "bg_tasks",
		"bg_clear", "bg_update", "jobs", "kill", "llama", "mcp",
		"opsx_apply", "opsx_archive", "opsx_explore", "opsx_propose", "opsx_sync", "opsx_update",
		"relay", "relay_worktree", "worktree",
		"skill_log_diagnosis", "skill_openspec_apply_change", "skill_openspec_archive_change",
		"skill_openspec_explore", "skill_openspec_propose", "skill_openspec_sync_specs",
		"skill_openspec_update_change", "skill_relay", "skill_relay_runner",
	}
}

func keysOf(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
