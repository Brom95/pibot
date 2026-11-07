package pi

// The steer frame the agent is handed when a reader's text has to reach a run that is already going
// (rows 2.1-2.3 of reader-text-steers-the-run). These tests hold the wire shape, which is the adapter's
// share of the change: which fields exist, and that the builder itself never makes a command out of the
// text it is given. Which texts may travel this way at all is the centre's rule, and its test is
// TestACommandOfTheReaderIsNeverHandedToSteering in internal/pi.

import "testing"

// TestTheSteerCommandCarriesTheFieldsPiDocuments pins the frame to the documented shape. The kernel reads
// type, message and optional images (docs/rpc-commands.md:46-66), and it answers with
// {"disposition": "queued"|"handled"} - a field this bridge reads with SteerQueued above. A frame with a
// field pi does not read is a field that silently does nothing, and a frame missing one of these three is a
// message that never arrives.
func TestTheSteerCommandCarriesTheFieldsPiDocuments(t *testing.T) {
	withoutImages := SteerCommand("Stop and do this instead", nil)
	if got := withoutImages["type"]; got != "steer" {
		t.Fatalf("the steer frame says type %v, want \"steer\": pi answers an unknown command with success:false", got)
	}
	if got := withoutImages["message"]; got != "Stop and do this instead" {
		t.Fatalf("the reader's text arrived as %v", got)
	}
	if images, ok := withoutImages["images"].([]map[string]any); !ok || len(images) != 0 {
		t.Fatalf("a steer with no images carries images=%#v under the key \"images\"; want the key present and empty, the way PromptCommand writes it", withoutImages["images"])
	}
	for name := range withoutImages {
		switch name {
		case "type", "message", "images":
		default:
			t.Fatalf("the steer frame carries %q, which docs/rpc-commands.md:46-66 does not document for steer", name)
		}
	}

	withImages := SteerCommand("Look at this instead", []ImageContent{
		{Type: "image", Data: "base64-encoded-data", MimeType: "image/png"},
	})
	images, ok := withImages["images"].([]map[string]any)
	if !ok || len(images) != 1 {
		t.Fatalf("the image did not arrive as pi's image payload object: %#v", withImages["images"])
	}
	if images[0]["type"] != "image" || images[0]["data"] != "base64-encoded-data" || images[0]["mimeType"] != "image/png" {
		t.Fatalf("the image payload is spelled %#v, want the type/data/mimeType triple pi documents", images[0])
	}
}

// TestTheSteerCommandCarriesNoExtensionCommandAndNoPromptTemplate holds the builder to writing a frame and
// nothing else. docs/rpc-commands.md:48 states the limit for the agent's own sake: "Skill commands and
// prompt templates are expanded. Extension commands are not allowed (use prompt instead)". So a steer frame
// is never an extension call - no name, no arguments, no template - and it does not expand, wrap or annotate
// what it was handed: whatever expansion happens is pi's, over the reader's own text.
//
// The text here is deliberately the worst case the caller can pass: a command-looking string with the reader
// marker on it. The builder hands it over unchanged, which is what lets the centre's own rule
// (steerableText, tested in internal/pi) be the single place that decides a command never comes here.
func TestTheSteerCommandCarriesNoExtensionCommandAndNoPromptTemplate(t *testing.T) {
	const text = "[reader] /search-config mcp"
	frame := SteerCommand(text, nil)

	if got := frame["type"]; got == "extension" || got == "prompt_template" {
		t.Fatalf("the frame was built as %v; steer is a command of its own and pi refuses the other two inside it", got)
	}
	for _, forbidden := range []string{"name", "command", "args", "extension", "template", "raw", "expand"} {
		if _, ok := frame[forbidden]; ok {
			t.Fatalf("the steer frame carries %q: an extension call is a prompt, never a steer (docs/rpc-commands.md:48)", forbidden)
		}
	}
	if got := frame["message"]; got != text {
		t.Fatalf("the builder rewrote what it was given: %v, want the caller's text byte for byte", got)
	}
}

// TestTheDispositionReadersAnswerOnlyTheAnswerTheyWereGiven keeps the two disposition readers apart, and
// keeps both of them silent about an answer that names no disposition. A prompt answer saying "queued" is not
// a run opened; a steer answer saying "started" is not a queue taken. Both readers have been written to
// trust the field they read, and the cost of the other reading is a reader's text: cleared to the wrong
// ending, or parked behind a run that never was.
func TestTheDispositionReadersAnswerOnlyTheAnswerTheyWereGiven(t *testing.T) {
	queued := &RpcResponse{Command: "steer", Success: true, Data: map[string]any{"disposition": "queued"}}
	handled := &RpcResponse{Command: "steer", Success: true, Data: map[string]any{"disposition": "handled"}}
	started := &RpcResponse{Command: "prompt", Success: true, Data: map[string]any{"disposition": "started"}}
	nothing := &RpcResponse{Command: "steer", Success: true}

	if !queued.SteerQueued() {
		t.Fatal("an answer of disposition=queued is not read as queued: the reader's text would wait in a park the agent never asked it to stand in")
	}
	if handled.SteerQueued() {
		t.Fatal("an answer of disposition=handled is read as queued: the text was consumed by an input handler, and the bridge would say it joined the run")
	}
	if started.SteerQueued() {
		t.Fatal("a prompt answer is not a steering answer: the two dispositions are different questions")
	}
	if nothing.SteerQueued() || nothing.Handled() {
		t.Fatal("an answer naming no disposition is read as one of them; both readers must fall back to the behaviour that predates the field")
	}
	var nilAnswer *RpcResponse
	if nilAnswer.SteerQueued() || nilAnswer.Handled() {
		t.Fatal("no answer at all is read as a fact about the run")
	}
}
