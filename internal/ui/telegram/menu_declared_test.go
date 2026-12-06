package telegram

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestTheBridgeWritesDownNoCommandNameOfItsOwn is row 4.12 stated mechanically. A command
// name written as a literal inside the bridge is a name the bridge decided on its own, and a
// name the bridge decided on its own is either one no loaded extension ever registered (a
// dead menu entry the reader can tap and the agent cannot serve) or one an extension did
// register and the bridge hardcoded instead of asking about. Every name the menu offers has
// to come from a declaration: the interface's own set, or the agent's answer about what it
// exposes. So the bridge carries no command name at all.
func TestTheBridgeWritesDownNoCommandNameOfItsOwn(t *testing.T) {
	written := bridgeCommandLiterals(t)
	if len(written) == 0 {
		return
	}
	for file, names := range written {
		for _, name := range names {
			t.Errorf("internal/ui/telegram/%s writes the command name %q by hand instead of taking it from a declaration", file, name)
		}
	}
	t.Fatalf("the bridge owns %d command name(s) it should not own", len(written["bot.go"]))
}

// TestADeclaredCommandSurvivesWithoutAnyAgent is the reload half of the row: the declared
// part of the menu has to be registrable with no session, no agent process and no cached
// answer - exactly the state a freshly restarted daemon sits in, which is why the live read
// of this change recorded total=11 bot=11 agent=0.
func TestADeclaredCommandSurvivesWithoutAnyAgent(t *testing.T) {
	ft := &fakeTransport{}
	b := menuBot(t, ft)
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	registered := registeredNames(ft)
	for _, name := range bridgeOfferedNames(t) {
		if _, ok := registered[name]; !ok {
			t.Fatalf("with no agent at all the menu lost the name %q that this daemon has always offered", name)
		}
	}
}

// TestAnExtensionCommandIsOfferedAsAControl names a command that lives in no Go source of
// this repository: /sisyphus belongs to an extension the reader installed himself, registered by
// pi.registerCommand and reported to the bridge only through the agent's get_commands answer
// with the classification "extension". A command no bridge could have written by hand has to
// reach the reader as a control, and a tap on it has to resolve back to the agent's spelling.
func TestAnExtensionCommandIsOfferedAsAControl(t *testing.T) {
	ft := &fakeTransport{}
	b := menuBot(t, ft, piAgentExtensionCommand("sisyphus", "Work a plan in ordered stages"))
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	if _, ok := registeredNames(ft)["sisyphus"]; !ok {
		t.Fatal("an extension command never reached the reader as a control")
	}
	if got := b.agentCommandLookup["sisyphus"]; got != "sisyphus" {
		t.Fatalf("the press resolves back to %q rather than to the agent's own spelling", got)
	}
}

// TestACommandOfAnExtensionThatIsNotLoadedStaysOutOfTheMenu: an extension that is not loaded
// registers nothing and the agent answers without it, so the menu has to carry no trace of it
// either - a name the bridge kept beside its own set would be a control the agent cannot serve.
func TestACommandOfAnExtensionThatIsNotLoadedStaysOutOfTheMenu(t *testing.T) {
	ft := &fakeTransport{}
	b := menuBot(t, ft)
	if err := b.applyMenuCommands(context.Background(), 42); err != nil {
		t.Fatalf("applyMenuCommands: %v", err)
	}
	registered := registeredNames(ft)
	for _, name := range []string{"sisyphus", "goal", "goal_list", "goal_tweak", "blackhole", "codemode_toggle"} {
		if _, ok := registered[name]; ok {
			t.Fatalf("/%s is offered although nothing registered it: the menu carries a dead control", name)
		}
	}
}

var commandLiteralPattern = regexp.MustCompile(`Command:[[:space:]]*"[^"]*"`)

// bridgeCommandLiterals reads the bridge's own non-test Go sources and returns, per file,
// every command name written down as a string literal.
func bridgeCommandLiterals(t *testing.T) map[string][]string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	out := map[string][]string{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		for _, m := range commandLiteralPattern.FindAllString(string(src), -1) {
			first := strings.Index(m, `"`)
			name := strings.Trim(m[first+1:], `"`)
			if name == "" {
				continue
			}
			out[filepath.Base(file)] = append(out[filepath.Base(file)], name)
		}
	}
	return out
}

// bridgeOfferedNames is the set this daemon has offered a reader since before this change,
// spelled here so a declaration that drops one of them is caught rather than admired.
func bridgeOfferedNames(t *testing.T) []string {
	t.Helper()
	return []string{"start", "help", "new", "project", "info", "logs", "status", "compact", "stop", "detach", "restart"}
}
