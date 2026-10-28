package pi

import (
	"testing"
	"time"
)

// TestRPCTimeoutExceedsLegacyDefault guards against regression of the agent
// run timeout: the pi rpc client used to bound a single call at 30s, which is far
// too tight for long prompt generations (reasoning + tool loops). A prompt that
// took longer than the ceiling made Send fail with errRPCTimeout and the manager
// silently queued the prompt instead of running it.
func TestRPCTimeoutExceedsLegacyDefault(t *testing.T) {
	if rpcTimeout <= 30*time.Second {
		t.Fatalf("rpcTimeout = %v, want greater than the legacy 30s default", rpcTimeout)
	}
}
