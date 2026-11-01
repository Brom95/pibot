package pi

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestRPCTimeoutExceedsLegacyDefault guards against regression of the agent
// run timeout: the pi rpc client used to bound a single call at 30s, which is far
// too tight for long prompt generations (reasoning + tool loops). A prompt that
// took longer than the ceiling made Send fail with ErrRPCTimeout and the manager
// silently queued the prompt instead of running it.
func TestRPCTimeoutExceedsLegacyDefault(t *testing.T) {
	if rpcTimeout <= 30*time.Second {
		t.Fatalf("rpcTimeout = %v, want greater than the legacy 30s default", rpcTimeout)
	}
}

// TestPiCommandCarriesModeRpcBeforeCallerArgs pins the command line the adapter
// starts pi with, including the ordering the protocol depends on: mode-rpc comes
// first and the caller's own arguments follow it. A .js cliPath is run through
// node with the script first, and the working directory is the project the
// conversation works in.
func TestPiCommandCarriesModeRpcBeforeCallerArgs(t *testing.T) {
	cmd := piCommand(context.Background(), "pi", []string{"--no-session"}, "/tmp/project")
	if cmd.Args[0] != "pi" {
		t.Fatalf("argv[0] = %q, want the invoked program name", cmd.Args[0])
	}
	if got := cmd.Args[1:3]; len(got) < 2 || got[0] != "--mode" || got[1] != "rpc" {
		t.Fatalf("argv[1:3] = %v, want [--mode rpc] before any caller argument", got)
	}
	if cmd.Args[3] != "--no-session" {
		t.Fatalf("argv[3] = %q, want the caller argument after mode-rpc", cmd.Args[3])
	}
	if cmd.Dir != "/tmp/project" {
		t.Fatalf("cmd.Dir = %q, want the conversation's project directory", cmd.Dir)
	}

	js := piCommand(context.Background(), "/opt/pi/cli.js", nil, "/tmp/project")
	if !strings.HasSuffix(js.Args[0], "/node") {
		t.Fatalf("argv[0] = %q, want node resolved for a .js cliPath", js.Args[0])
	}
	if js.Args[1] != "/opt/pi/cli.js" || js.Args[2] != "--mode" || js.Args[3] != "rpc" {
		t.Fatalf("argv = %v, want [node /opt/pi/cli.js --mode rpc]", js.Args)
	}
}
