package manager

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestTheWordsTheAgentIsAskedWithNeverReachAChat keeps the exemption the wording guard makes for
// ClosingAsk and RestartNotice honest: a sentence addressed to the agent is only agent-facing while it
// stays out of everything a reader sees. If either name ever appears in the bridge that composes chat
// messages or in the presentation module that words them, the exemption in wording_test.go is a lie.
func TestTheWordsTheAgentIsAskedWithNeverReachAChat(t *testing.T) {
	for _, dir := range []string{"../bot", "../ui", "../ui/telegram"} {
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
			// Whole names only: pi.RestartNoticeCarrier is the door the bridge asks through, not the sentence,
			// and a check that could not tell them apart would report the port for carrying the notice.
			for _, named := range []*regexp.Regexp{regexp.MustCompile(`\bClosingAsk\b`), regexp.MustCompile(`\bRestartNotice\b`)} {
				if named.Match(data) {
					t.Fatalf("%s names %s, a sentence the bridge sends the agent; the reader is not shown what the agent is asked, and the wording guard only exempts it while that stays true", path, named.String())
				}
			}
		}
	}
}
