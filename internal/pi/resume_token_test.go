package pi

import (
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// TestTheDeliveryTokenIsQuotedAndNotRead is the opaque-token rule at the point where it can actually
// fail: the sentence the pi adapter composes for a resumed session. agent.ResumeRequest.LastDelivery is a
// contract.DeliveryRef, and contract/identity.go says plainly that a DeliveryRef replaces a transport
// message id rather than explaining one. The adapter may name the token to its agent - that is what the
// token is for - but it must not interpret it: the moment this code converts the value, splits it, or
// branches on its shape, the transport's identity has become the adapter's business.
//
// Two tokens with nothing in common but their position in the request are run through the same composer,
// and the two sentences are required to differ by nothing except the token itself.
func TestTheDeliveryTokenIsQuotedAndNotRead(t *testing.T) {
	odd := resumeNotice(agent.ResumeRequest{
		Session:      agent.SessionRef("ref"),
		LastDelivery: contract.DeliveryRef("opaque-thing://not-a-path"),
	})
	numeric := resumeNotice(agent.ResumeRequest{
		Session:      agent.SessionRef("ref"),
		LastDelivery: contract.DeliveryRef("13837"),
	})

	if !strings.Contains(odd, "opaque-thing://not-a-path") {
		t.Fatalf("the token was not carried verbatim into the notice: %q", odd)
	}
	if !strings.Contains(numeric, "13837") {
		t.Fatalf("the token was not carried verbatim into the notice: %q", numeric)
	}

	// The same sentence for two tokens that share no shape: a composer that read the token would have to
	// say something different about a value it could parse and one it could not.
	if strings.Replace(odd, "opaque-thing://not-a-path", "<token>", 1) != strings.Replace(numeric, "13837", "<token>", 1) {
		t.Fatalf("the composer treated the two tokens differently, so it read one of them:\n odd: %q\n numeric: %q", odd, numeric)
	}

	// Nothing delivered is a fact about the bridge, not a token with an empty value.
	nothing := resumeNotice(agent.ResumeRequest{Session: agent.SessionRef("ref")})
	if strings.Contains(nothing, "<token>") || nothing == odd || nothing == numeric {
		t.Fatalf("an absent delivery was rendered as a token: %q", nothing)
	}
}
