package pi

import "testing"

// TestHandledReadsTheDispositionTheAgentGives anchors the reading of the agent's own word to the two answers
// measured live, and to the answers that must not be read as "handled": only the agent's own terminal event ends
// a run it started, and an answer carrying nothing gives the bridge no licence to clear its mark.
func TestHandledReadsTheDispositionTheAgentGives(t *testing.T) {
	// The two answers as the managed release 1.5.0 sent them for the same prompt shape on 2026-11-06.
	started := &RpcResponse{Command: "prompt", Success: true, Data: map[string]any{"disposition": "started"}}
	handled := &RpcResponse{Command: "prompt", Success: true, Data: map[string]any{"disposition": "handled"}}
	// An answer with no disposition is what an older pi, or a reply the bridge cannot read, looks like.
	noField := &RpcResponse{Command: "prompt", Success: true, Data: map[string]any{}}
	// An answer the agent refused outright says nothing about a run opening or not.
	failed := &RpcResponse{Command: "prompt", Success: false, Error: "Agent is already processing."}

	if !handled.Handled() {
		t.Fatal("the agent said it handled the prompt itself and the bridge did not hear it: a prompt the agent " +
			"handled opens no run, so nothing else is coming to clear the mark the bridge raised")
	}
	for name, resp := range map[string]*RpcResponse{
		"a run the agent started":     started,
		"an answer with no field":     noField,
		"an answer the agent refused": failed,
		"a response that is nil":      nil,
	} {
		if resp.Handled() {
			t.Fatalf("%s was read as handled: only the agent's own terminal event ends a run it started, so the "+
				"bridge would clear its mark while that run is going", name)
		}
	}
}
