package manager

import (
	"regexp"
	"testing"

	agentpi "github.com/brom/pibot/internal/agent/pi"
)

// The Master's rule, 2026-11-03: a sentence the bridge injects into an agent session is English,
// whatever language the chat runs in. A session is the agent's own working space, and words written
// into it are read back by an agent that answers in it too - letting a reader's language into the
// agent's record is how a session ends up quoting its own instructions as its own speech. Reader
// facing wording is a separate decision and stays in the reader's language.

var cyrillic = regexp.MustCompile(`\p{Cyrillic}`)

// agentFacingSentences names what this guard covers: the sentences the bridge sends through the agent
// door. A new one means a new row here.
var agentFacingSentences = map[string]string{
	"ClosingAsk":    agentpi.ClosingAsk,
	"RestartNotice": agentpi.RestartNotice,
}

func TestWordsInjectedIntoAnAgentSessionAreNotInTheReadersLanguage(t *testing.T) {
	for name, sentence := range agentFacingSentences {
		if sentence == "" {
			t.Fatalf("%s is empty: an agent was sent nothing to read", name)
		}
		if cyrillic.MatchString(sentence) {
			t.Fatalf("%s carries Cyrillic script and reads %q: a sentence written into an agent session stays English whatever the chat speaks", name, sentence)
		}
	}
}
