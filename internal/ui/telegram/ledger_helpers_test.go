package telegram

// The two helpers the production file ledger.go used to hold. They survive here and only here: this
// package's tests build a run record of their own, in a temporary directory, rather than reaching the
// one the daemon writes. Production builds no store in this layer at all - the composition root raises
// it and hands it to New (internal/app/app.go, row 5.2's run-ownership slice) - so a helper that builds
// one would otherwise sit in a production file claiming a job the root has taken.

import (
	"path/filepath"

	"github.com/brom/pibot/internal/manager"
)

// runLedgerFile is the path a test's own run record sits at, named after the deployment path the root
// now raises: the state directory, the file named pibot-runs.json. Tests that restart a record across a
// bridge need the name to be the one the bridge would have used.
func (b *Bot) runLedgerFile() string {
	return filepath.Join(filepath.Dir(b.cfg.StateFile), "pibot-runs.json")
}

// newRunLedger wires a run record store over one document path, for a test that wants its own.
func newRunLedger(path string) *manager.RunLedgerStore {
	return manager.NewRunLedgerStore(path)
}
