package telegram

// Nothing about the run record is decided, built or written here. Task 5.4 of
// layered-module-architecture moved the durable record - the ledger of open runs, the last delivered
// message per chat, the resume budgets, the stop reasons, and the document they are written to - into
// the centre as manager.RunLedgerStore (internal/manager/runledger_store.go), its rules having been
// the centre's in internal/manager/runledger.go before that. The first piece of row 5.2's
// run-ownership slice then moved the last thing this package still built: the store itself and the
// path of its document, which the composition root raises now (internal/app/app.go) and hands over as
// a pointer. Measured before that move, so the piece is not mistaken for a fix of a divergence: one
// store instance ran, and the centre's resume director was handed the same ledger by reference
// (reconcile.go), so there was never a second copy to fall out of step.
//
// What is left in this package is the identity conversion this layer owes every centre call it makes:
// a conversation this layer reaches as a Telegram chat number, named in the centre's identity. No
// rule, no record shape, no writer, no path, and no ladder lives here. The path helper and the store
// constructor this file used to hold survive only where the package's own tests still build a record
// of their own (ledger_helpers_test.go).

import (
	"github.com/brom/pibot/internal/contract"
)

// chatRef names, in the centre's identity, a conversation this layer reaches as a Telegram chat
// number. It is the conversion the boundary owes every centre call this bridge makes.
func chatRef(chatID int64) contract.ConversationID {
	return contract.ConversationIDFromInt64(chatID)
}
