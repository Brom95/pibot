package manager

import (
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// TestTheDeliveryTokenStaysOnTheBridgeSide is row 14.6 after the Master answered it (2026-11-04,
// dialog token 7, option 1): a transport fact stays with the concrete interface side. The test was
// written before that answer as TestTheDeliveryTokenIsQuotedAndNotRead, which required the notice to
// carry contract.DeliveryRef verbatim - the token quoted to the agent but not read by it. The Master
// chose the narrower rule, so the identity now stops at the bridge and the notice says only whether a
// delivery was recorded. The property this test guards is the same one the old name pointed at: the
// composer must not read the value. It is measured the hard way - two tokens that share nothing but
// their position in the request must produce one identical sentence, and neither sentence may contain
// the token. A composer that parsed the value would have to tell them apart, and a composer that
// pasted it would leak it.
func TestTheDeliveryTokenStaysOnTheBridgeSide(t *testing.T) {
	const oddToken = "opaque-thing://not-a-path"
	const numericToken = "13837"
	odd := resumeNotice(agent.ResumeRequest{
		Session:      agent.SessionRef("ref"),
		LastDelivery: contract.DeliveryRef(oddToken),
	})
	numeric := resumeNotice(agent.ResumeRequest{
		Session:      agent.SessionRef("ref"),
		LastDelivery: contract.DeliveryRef(numericToken),
	})

	if odd != numeric {
		t.Fatalf("the composer treated two tokens differently, so it read one of them or carried one into the sentence:\n odd: %q\n numeric: %q", odd, numeric)
	}
	for _, token := range []string{oddToken, numericToken} {
		if strings.Contains(odd, token) {
			t.Fatalf("the notice carried the token %q into text the agent reads: %q", token, odd)
		}
	}
	if !strings.Contains(odd, "delivered message") {
		t.Fatalf("the notice for a chat with a recorded delivery does not say a message was delivered: %q", odd)
	}

	// Nothing delivered is a fact about the bridge, not a token with an empty value.
	nothing := resumeNotice(agent.ResumeRequest{Session: agent.SessionRef("ref")})
	if nothing == odd {
		t.Fatalf("an absent delivery was rendered as a recorded one: %q", nothing)
	}
	if !strings.Contains(nothing, "no record") {
		t.Fatalf("the notice for a chat with no recorded delivery does not say so: %q", nothing)
	}
	if strings.Contains(strings.ToLower(odd+nothing), "telegram") {
		t.Fatalf("the notice names the transport, which is the bridge's business and not the agent's: %q / %q", odd, nothing)
	}
}
