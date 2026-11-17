package manager

import (
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
)

// Row 3.4 of work-resumes-on-the-readers-word, the second end of the contract: the resume prompt is written by the
// bridge, not by the reader, and the extension decides whose hand opened a run by reading the tag at its start. The
// tag used to be spelled out separately here and in internal/agent/pi, in four literals, so a fifth notice written
// without it would have arrived as the reader's own words - which is the shape of the bug the live reading of
// 13:12:49 caught, only on a different prompt.
func TestTheResumeNoticeNamesTheHarness(t *testing.T) {
	for _, req := range []agent.ResumeRequest{{}, {LastDelivery: "draft-7"}} {
		got := resumeNotice(req)
		if !strings.HasPrefix(got, agent.HarnessPromptTag+" ") {
			t.Fatalf("the resume prompt does not begin with the harness tag %s, so a run this bridge began reads as the reader's word: %q",
				agent.HarnessPromptTag, got)
		}
	}
}
