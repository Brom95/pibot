package telegram

import "testing"

// TestWordingTableSaysWhatTheBridgeUsedToSay pins the exact wording the daemon has been
// sending, so a reword is a deliberate edit in this table and not a side effect of a move.
func TestWordingTableSaysWhatTheBridgeUsedToSay(t *testing.T) {
	want := map[Code]string{
		RunInterrupted:    "⚠️ The run was interrupted before its answer finished. Send your message again to continue.",
		DaemonRestarted:   "⚠️ The daemon restarted while this run was working, so its turn was ended. What the run had already written is above; the rest of that answer is not coming. Send your message again to continue.",
		GenerationStopped: "Generation stopped",
	}
	for code, text := range want {
		if got := Sentence(code); got != text {
			t.Errorf("Sentence(%s) = %q, want the wording the daemon already sends", code, got)
		}
	}
	if got := Sentence(Code("no-such-code")); got != "" {
		t.Errorf("Sentence on an unknown code = %q, want the empty string", got)
	}
}
