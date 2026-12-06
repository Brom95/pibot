package telegram

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The Master's rule, 2026-11-03: words the bridge injects into an agent session are English, whatever
// language the chat runs in. In this package the injected word is the reason a run record carries,
// read back to the agent on the next contact, while reader-facing wording here is deliberately
// Russian because the reader of this bridge reads Telegram in Russian. Two languages, two sides: the
// agent's record and the chat.

var cyrillicScript = regexp.MustCompile(`\p{Cyrillic}`)

func TestReasonDrivenIntoAnAgentSessionIsNotInTheReadersLanguage(t *testing.T) {
	for _, named := range map[string]string{"drainCutLedgerReason": drainCutLedgerReason} {
		if named == "" {
			continue
		}
		if cyrillicScript.MatchString(named) {
			t.Fatalf("a reason the run record carries is driven into an agent session and carries Cyrillic: %q - the agent reads it back, so it stays English", named)
		}
	}
}

// TestNoInlineCyrillicIsDrivenIntoAnAgentSession guards the drift this list cannot hold: a reason
// written at the call site instead of in a named constant. The scan is deliberately narrow - the call
// that drives a note into a run record, and the literal inside it.
func TestNoInlineCyrillicIsDrivenIntoAnAgentSession(t *testing.T) {
	src, err := os.ReadFile("bot.go")
	if err != nil {
		t.Fatalf("read bot.go: %v", err)
	}
	calls := regexp.MustCompile(`MarkStopNote\(([^)]*)\)`).FindAllStringSubmatch(string(src), -1)
	if len(calls) == 0 {
		t.Fatalf("no MarkStopNote call in bot.go: this guard has gone blind")
	}
	for _, call := range calls {
		for _, arg := range strings.Split(call[1], ",") {
			arg = strings.TrimSpace(arg)
			if !strings.HasPrefix(arg, "\"") || !strings.HasSuffix(arg, "\"") {
				continue
			}
			if cyrillicScript.MatchString(arg) {
				t.Fatalf("a literal reason written at the call site is driven into an agent session in the reader's language: %s", arg)
			}
		}
	}
}
