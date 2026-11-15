package telegram

// The bridge no longer keeps a run record. Task 5.4 of layered-module-architecture moved
// the whole durable record -- the ledger of open runs, the last delivered message per chat,
// the resume budgets, the stop reasons, and the document they are written to -- into the
// centre as manager.RunLedgerStore (internal/manager/runledger_store.go). The rules were
// already the centre's in internal/manager/runledger.go; what used to stay here was the
// file, and that is the part a storage move had to carry.
//
// What is left in this package is only the plumbing this layer needs in order to reach the
// centre's record at all: where the document sits in this deployment's state directory, and
// how a conversation this layer holds as a Telegram chat number is named in the centre's
// identity. No rule, no record shape, no writer, and no ladder lives here any more -- the
// golden document test and the ledger assertions moved with the record to internal/manager.

import (
	"path/filepath"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// runLedgerFile returns the path the centre's run record is read from and written to: beside
// the poll offset and the chat state file, in the same state directory, with the same
// privacy. Where state lives is this deployment's choice; what the file holds and how it is
// written is the centre's.
func (b *Bot) runLedgerFile() string {
	return filepath.Join(filepath.Dir(b.cfg.StateFile), "pibot-runs.json")
}

// newRunLedger wires the centre's run record store for this bridge. The name is the name
// this package's tests build a record with; the record itself is the centre's, and this
// bridge holds a pointer to it and nothing else.
func newRunLedger(path string) *manager.RunLedgerStore {
	return manager.NewRunLedgerStore(path)
}

// chatRef names, in the centre's identity, a conversation this layer reaches as a Telegram
// chat number. It is the conversion the boundary owes every centre call this bridge makes.
func chatRef(chatID int64) contract.ConversationID {
	return contract.ConversationIDFromInt64(chatID)
}
