package pi

import (
	"strings"
	"testing"
)

// The adapter keeps the sentence: the bridge hands over data and never composes the
// words the agent reads.
func TestTheAdapterOwnsTheNoticeSentence(t *testing.T) {
	notice := restartNotice(RestartNotice{ChatID: 1, SessionRef: "ref", LastDelivery: "13837"})
	if !strings.Contains(notice, "restarted") {
		t.Fatalf("the notice does not state the restart: %q", notice)
	}
	if !strings.Contains(notice, "13837") {
		t.Fatalf("the notice does not name the last delivered message: %q", notice)
	}
	// One fact, no instruction about how to resume and no claim about a result.
	for _, banned := range []string{"continue", "resume", "retry", "re-send", "call", "use", "answer", "result"} {
		if strings.Contains(strings.ToLower(notice), banned) {
			t.Fatalf("the notice instructs or claims (%q): %q", banned, notice)
		}
	}
}

// With nothing delivered yet, the notice states only what the bridge knows about itself.
func TestTheNoticeClaimsNoMoreThanTheBridgeKnows(t *testing.T) {
	notice := restartNotice(RestartNotice{ChatID: 1, SessionRef: "ref"})
	if !strings.Contains(notice, "no record") {
		t.Fatalf("the notice claims a fact the bridge does not hold: %q", notice)
	}
}
