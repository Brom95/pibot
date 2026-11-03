package manager

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAForeignSectionInTheRecordLeavesTheCentresOwnFieldsCorrect is the scenario "An opaque section is
// carried, not explained" measured on the document the centre owns.
//
// The claim is narrow and easy to lose quietly. A document the centre reads may hold a section belonging to
// somebody else - written by an interface layer over a value the centre only carries, or left behind by an
// older shape of this daemon - and the centre must neither fail on that section nor pretend to understand
// it: it reads its own fields correctly, it writes its own fields correctly, and the foreign section stays
// its owner's business.
//
// The section is planted into a document the centre itself wrote, so the centre's own shape is not guessed
// by this test; what is added is a key the centre has no field for, holding a list and a nested object it
// has no name for.
func TestAForeignSectionInTheRecordLeavesTheCentresOwnFieldsCorrect(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pibot-runs.json")

	store := NewRunLedgerStore(path)
	store.OpenRun(chatConv(4242), "session-ref-1")
	store.RecordDelivery(chatConv(4242), "777")

	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the record the centre wrote: %v", err)
	}
	last := strings.LastIndex(string(written), "}")
	if last < 0 {
		t.Fatalf("the record the centre wrote is not a JSON object this test can extend: %s", written)
	}
	foreign := string(written[:last]) + ",\n  \"someInterfaceLayerSection\": {\"anything\": [1, 2, 3], \"nested\": {\"deeper\": true}}\n}" + string(written[last+1:])
	if err := os.WriteFile(path, []byte(foreign), 0o600); err != nil {
		t.Fatalf("plant the foreign section: %v", err)
	}

	restarted := NewRunLedgerStore(path)
	restarted.Load()
	if got := restarted.LastDelivery(chatConv(4242)); got != "777" {
		t.Fatalf("the centre misread its own delivery in a document holding a foreign section: got %q, want 777\n%s", got, foreign)
	}
	open := restarted.OpenRuns()
	if len(open) != 1 || open[0].SessionRef != "session-ref-1" {
		t.Fatalf("the centre misread its own open runs in a document holding a foreign section: %+v", open)
	}

	// Writing over such a document must work too: the centre keeps what it knows and does not choke on what
	// it does not own.
	restarted.OpenRun(chatConv(99), "session-ref-2")
	again := NewRunLedgerStore(path)
	again.Load()
	if len(again.OpenRuns()) != 2 {
		t.Fatalf("the centre could not write its own record over a document holding a foreign section: %+v", again.OpenRuns())
	}
	if got := again.LastDelivery(chatConv(4242)); got != "777" {
		t.Fatalf("the rewrite lost the delivery the centre already knew: got %q, want 777", got)
	}
}
