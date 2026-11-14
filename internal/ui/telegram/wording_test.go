package telegram

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// TestUserFacingSentencesAreNotWrittenInTheCentre is the guard for task 4.6: the words a
// reader of Telegram reads live in this package, keyed by code. A sentence written in the
// centre or in an agent adapter cannot be reworded or checked against what a user actually
// sees without touching the code that decides what happens.
//
// The scan is deliberately narrow and honest: it reports a top-level const or var whose whole
// value is one double-quoted string on one line, long enough to be a sentence, holding a space
// and a capital letter. A marker, a key prefix or a format pattern is not a sentence and is
// not reported. A sentence assembled at runtime is outside what a source scan can see.
func TestUserFacingSentencesAreNotWrittenInTheCentre(t *testing.T) {
	decl := regexp.MustCompile(`^(const|var)\s+(\w+)\s*=\s*"(.*)"$`)
	// agentFacing names the sentences that are not a reader's: they are what the bridge says to the agent,
	// and the design puts pi-facing words in the agent adapter (row 3.3). They are listed rather than
	// ignored - and TestTheWordsTheAgentIsAskedWithNeverReachAChat below is what keeps them out of a chat.
	agentFacing := map[string]string{
		"ClosingAsk":                  "row 12.6: the ask the bridge sends the agent for the answer a run left unwritten",
		"RestartNotice":               "row 12.7: the notice the bridge carries into a session whose run a restart cut",
		"RebootNotice":                "row 12.9: the notice the bridge speaks to the agent at the wake-up of the last working session of a chat",
		"SelfWakeNotice":              "section 8 of the-agent-restarts-its-own-host: the prompt the bridge wakes a self-restarted host's own session with, spoken to the agent and never to the reader - the reader's line for the same act is ReportSelfRestartWakeUp in this package's table",
		"ClosingAskForUnexecutedCall": "row 3.1 of carry-agent-questions-to-the-interface: the ask the bridge sends the agent when its tool call was written as text and never executed",
		"closingAskUnexecutedHead":    "openspec change the-run-reached-for-a-tool-it-was-not-given: the head of the agent-facing ask, spoken to the agent and never to the reader",
	}
	dirs := []string{"../../bot", "../../agent", "../../agent/pi", "../../format"}
	var found []string
	for _, dir := range dirs {
		matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatalf("glob %s: %v", dir, err)
		}
		for _, path := range matches {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
			for n, line := range strings.Split(string(data), "\n") {
				m := decl.FindStringSubmatch(strings.TrimRight(line, " "))
				if m == nil {
					continue
				}
				value := m[3]
				if len(value) < 18 || !strings.Contains(value, " ") {
					continue
				}
				if !strings.ContainsFunc(value, unicode.IsUpper) {
					continue
				}
				if why, exempt := agentFacing[m[2]]; exempt {
					_ = why
					continue
				}
				found = append(found, path+":"+strconv.Itoa(n+1)+" declares "+m[2])
			}
		}
	}
	if len(found) != 0 {
		t.Fatalf("%d user-facing sentence(s) are written outside the presentation:\n  %s", len(found), strings.Join(found, "\n  "))
	}
}
