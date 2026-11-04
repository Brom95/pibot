package telegram

import "testing"

// TestSessionExchangePairIsTheLayoutThisInterfaceChooses guards the half of row 3.4 of
// layered-module-architecture that left the centre: the agent's store reports a recorded exchange as two
// values, the centre carries them apart, and the two lines a reader reads when a session is reopened are
// this table's composition. A string built in the centre would be wording a second interface could not
// reword, which is exactly what the row stopped.
func TestSessionExchangePairIsTheLayoutThisInterfaceChooses(t *testing.T) {
	got := SessionExchangePair("second question", "Second answer.")
	want := "Q: second question\nA: Second answer."
	if got != want {
		t.Fatalf("a recorded exchange reads %q, want %q", got, want)
	}
	// Two of them, laid one under the other the way the bridge shows a reopened session.
	pair := SessionExchangePair("a", "b") + "\n\n" + SessionExchangePair("c", "d")
	if pair != "Q: a\nA: b\n\nQ: c\nA: d" {
		t.Fatalf("two exchanges read %q", pair)
	}
}
