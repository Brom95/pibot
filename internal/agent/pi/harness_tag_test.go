package pi

import (
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
)

// Row 3.4 of work-resumes-on-the-readers-word: a prompt the harness wrote is not the reader's word, and the only
// thing the extension has to tell the two apart is the tag this bridge puts at the start of its own prompts. Measured
// live 2026-11-17 13:12:49: the bridge drove a self-restart wake-up, a fresh host began, and the extension cleared a
// block the agent had set on its own judgement fourteen minutes earlier - "openspec-work-cleared:
// work-resumes-on-the-readers-word - the goal was blocked (...)" - because the drive arrives as a user prompt like any
// other. The extension now reads the tag; so this test's job is to keep the tag true. It was red first as a
// compile failure - "undefined: agent.HarnessPromptTag" - because the name that binds the four literals together did
// not exist until this row.
//
// The space after the tag is part of the contract: the extension asks whether a prompt begins with the tag, and a
// notice that ran its own sentence straight into the tag would read as a different shape of sentence.
func TestEveryPromptThisBridgeWritesNamesItself(t *testing.T) {
	cases := map[string]string{
		"RestartNotice":           RestartNotice,
		"SelfWakeNotice":          SelfWakeNotice,
		"SelfWakeNoticeWithAsk":   SelfWakeNoticeWithAsk("the reader's own words, as the marker held them"),
		"SelfWakeNoticeWithNoAsk": SelfWakeNoticeWithAsk(""),
		// The ordered command of a hand-off (row 4.3 of bridge-doors-and-session-handoff): the fresh process is
		// opened by this bridge, and the only thing saying so is the tag at the start of the frame.
		"StartNextSessionNotice": StartNextSessionNotice("Check what the previous session committed.", "/state/sessions/ordering-record.jsonl"),
	}
	for name, prompt := range cases {
		if !strings.HasPrefix(prompt, agent.HarnessPromptTag) {
			t.Fatalf("%s does not begin with the harness tag %s, so a run this bridge began cannot be told from one the reader began: %q",
				name, agent.HarnessPromptTag, prompt)
		}
		if !strings.HasPrefix(prompt, agent.HarnessPromptTag+" ") {
			t.Fatalf("%s runs its sentence straight into the tag %s, which changes the shape the extension matches: %q",
				name, agent.HarnessPromptTag, prompt)
		}
	}
}
