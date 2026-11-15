package manager

import (
	"context"
	"errors"
	"log"
)

// ServiceRestarter is the manager door that the bridge's operator command reaches: it asks
// for the daemon which hosts this bridge to be brought back up on the code it now has.
//
// The door is deliberately absent from everything a run can reach. It is not an agent tool,
// not a command offered to the agent, and not a shell the agent is expected to run: the
// process that owns a run must not be the one that decides when that run dies. A run that
// wants the service brought up on new code says so in its answer, and the operator types
// the command. That is the difference between a bridge that restarts cleanly and a run that
// blocks on killing its own host.
type ServiceRestarter interface {
	RequestServiceRestart(ctx context.Context) error
}

// RestartFunc is how a restart is actually performed. The manager is injected with it by
// whatever composes the daemon, because the manager has no business knowing how a service
// is started -- it only answers requests for it, and a manager with no runner wired reports
// that it cannot restart instead of inventing a way.
type RestartFunc func(ctx context.Context) error

// ErrNoRestartRunner reports that restart was asked for and nothing is wired to perform it.
// It is a named error so the bridge can tell the chat that nothing was issued rather than
// implying something was.
var ErrNoRestartRunner = errors.New("no service restart runner is wired")

// SetRestartFunc wires the runner a restart request is handed to. Passing nil takes the
// capability away again, which is what a bridge built without a deployment expects.
func (m *Manager) SetRestartFunc(f RestartFunc) {
	m.restartMu.Lock()
	defer m.restartMu.Unlock()
	m.restartFunc = f
}

// RequestServiceRestart answers one restart request with the injected runner. It logs the
// request because the request itself is a fact an operator acted on, and it returns the
// runner's failure untouched so the bridge can report it instead of guessing.
func (m *Manager) RequestServiceRestart(ctx context.Context) error {
	m.restartMu.Lock()
	f := m.restartFunc
	m.restartMu.Unlock()
	if f == nil {
		log.Printf("pi: service restart requested, no runner is wired")
		return ErrNoRestartRunner
	}
	log.Printf("pi: service restart requested")
	return f(ctx)
}

var _ ServiceRestarter = (*Manager)(nil)
