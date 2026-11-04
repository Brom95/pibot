package manager

import (
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// Row 5.4 of layered-module-architecture, the last named item of the run bookkeeping that still
// lived in the bridge. The draft a run streamed into reaches the ledger as a delivery identity, and
// the ledger keeps every delivery identity opaque (it stores and returns it, and never parses it).
// A format the record invents belongs to the record: while the prefix was spelled out in
// internal/bot, a second transport would have had to spell the same private format of another
// layer to write into its ledger at all.
func TestTheLedgerNamesItsOwnDeliveryIdentities(t *testing.T) {
	if got := DraftDelivery("42"); got != contract.DeliveryRef("draft:42") {
		t.Fatalf("DraftDelivery named the delivery %q, want the identity the ledger carries", got)
	}

	// A run that streamed into nothing has no draft to name, and the ledger is not handed an
	// identity made out of an empty reference.
	if got := DraftDelivery(""); got != "" {
		t.Fatalf("DraftDelivery named a delivery %q for a run with no draft, want none", got)
	}
}
