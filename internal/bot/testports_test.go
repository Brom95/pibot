package bot

import (
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/pi"
)

// The per-port stand-ins a bridge test can be given. The shared record (stubAgent, renamed from the
// bridge's old stubAgent) holds the state a test asserts against; each capability is answered by a
// distinct wrapper type over that record, so a test can hand the bridge exactly the capabilities its
// stub implements and leave a port nil when the point of the test is that the capability is absent -
// which is what row 3.5 exists to make possible, and what the old single god-seam forced every test to
// fake whether it wanted to or not.
type stubPorts struct {
	prompts    pi.PromptRunner
	sessions   pi.ChatSessionBinder
	catalog    pi.SessionCatalogReader
	projects   agent.ProjectSource
	verbosity  pi.VerbositySettings
	statusline pi.StatuslineSettings
	usage      pi.UsageReader
	commands   pi.CommandWarmer
}

type stubRuns struct{ *stubAgent }
type stubSessions struct{ *stubAgent }
type stubCatalog struct{ *stubAgent }
type stubProjects struct{ *stubAgent }
type stubVerbosity struct{ *stubAgent }
type stubStatusline struct{ *stubAgent }
type stubUsage struct{ *stubAgent }
type stubCommands struct{ *stubAgent }

// allPorts is any stand-in that answers every capability the bridge declares - the harnesses some
// tests already had, which implemented the whole old seam and now implement its seven ports instead.
// stubAgent carries the centre's restart-notice door (row 12.7) because the bridge asks it through
// pi.RestartNoticeCarrier, and every stand-in the bridge tests run against is given the same answer.
func (f *stubAgent) NoteCutRun(chatID int64, reason string) {
	if f.cutRuns == nil {
		f.cutRuns = map[int64]string{}
	}
	f.cutRuns[chatID] = reason
}

type allPorts interface {
	pi.PromptRunner
	pi.ChatSessionBinder
	pi.SessionCatalogReader
	// agent.SessionCatalog is the core's own session port, which is what the bridge asks a session
	// listing, a single session, and a finished session's exchanges through since row 3.4 closed. It is
	// installed as its own field rather than folded into pi.SessionCatalogReader because the two ask the
	// same centre value with different names: one is the centre's own reader port, the other is the core's.
	agent.SessionCatalog
	pi.SessionNamer
	pi.VerbositySettings
	pi.StatuslineSettings
	pi.UsageReader
	pi.CommandWarmer
	pi.RestartNoticeCarrier
}

// wireAllPorts installs one value across every port. Wiring a bridge through this says the stand-in
// answers everything; a test that wants a capability absent wires the ports it wants by hand and names
// the one it left out, or clears the field after installing. The optional ports are installed only when
// the stand-in answers them, which is a test's way of modelling an adapter that does not implement an
// optional port - the bridge itself never discovers a capability, it reads the field it was given.
func wireAllPorts(b *Bot, h allPorts) {
	b.prompts = h
	b.sessions = h
	b.catalog = h
	b.catalogRead = h
	b.naming = h
	b.verbosity = h
	b.statusline = h
	b.usage = h
	b.commands = h
	b.notices = h
	if door, ok := h.(pi.DialogDoor); ok {
		b.dialogs = door
	}
	if resumer, ok := h.(agent.Resumer); ok {
		b.resumer = resumer
	}
	// The abstraction's project port is installed the same way the optional ports are:
	// a stand-in that answers it is read through it, and one that does not leaves the
	// capability absent, which is a test's way of modelling an adapter without it.
	if source, ok := h.(agent.ProjectSource); ok {
		b.projects = source
	}
	// The core's session port is installed the same way: a stand-in that answers it is read through it,
	// and one that does not leaves the listing capability absent rather than answered by a copy the centre
	// declared for itself (row 3.4).
	if read, ok := h.(agent.SessionCatalog); ok {
		b.catalogRead = read
	}
}

// portsOfStub splits one stub into the seven port values the bridge holds. The wrappers share the
// record, so assertions about "what the agent side saw" stay one object rather than seven copies that
// have to be reconciled.
func portsOfStub(a *stubAgent) stubPorts {
	return stubPorts{
		prompts:    &stubRuns{a},
		sessions:   &stubSessions{a},
		catalog:    &stubCatalog{a},
		projects:   &stubProjects{a},
		verbosity:  &stubVerbosity{a},
		statusline: &stubStatusline{a},
		usage:      &stubUsage{a},
		commands:   &stubCommands{a},
	}
}
