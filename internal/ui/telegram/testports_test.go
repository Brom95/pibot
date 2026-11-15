package telegram

import (
	"fmt"
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/manager"
)

// The per-port stand-ins a bridge test can be given. The shared record (stubAgent, renamed from the
// bridge's old stubAgent) holds the state a test asserts against; each capability is answered by a
// distinct wrapper type over that record, so a test can hand the bridge exactly the capabilities its
// stub implements and leave a port nil when the point of the test is that the capability is absent -
// which is what row 3.5 exists to make possible, and what the old single god-seam forced every test to
// fake whether it wanted to or not.
type stubPorts struct {
	prompts    manager.PromptRunner
	sessions   manager.ChatSessionBinder
	catalog    manager.SessionCatalogReader
	projects   agent.ProjectSource
	verbosity  manager.VerbositySettings
	statusline manager.StatuslineSettings
	cadence    manager.StreamCadenceSettings
	usage      manager.UsageReader
	commands   manager.CommandWarmer
}

type stubRuns struct{ *stubAgent }
type stubSessions struct{ *stubAgent }
type stubCatalog struct{ *stubAgent }
type stubProjects struct{ *stubAgent }
type stubVerbosity struct{ *stubAgent }
type stubStatusline struct{ *stubAgent }
type stubCadence struct{ *stubAgent }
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
	manager.PromptRunner
	manager.ChatSessionBinder
	manager.SessionCatalogReader
	// agent.SessionCatalog is the core's own session port, which is what the bridge asks a session
	// listing, a single session, and a finished session's exchanges through since row 3.4 closed. It is
	// installed as its own field rather than folded into pi.SessionCatalogReader because the two ask the
	// same centre value with different names: one is the centre's own reader port, the other is the core's.
	agent.SessionCatalog
	manager.SessionNamer
	manager.VerbositySettings
	manager.StatuslineSettings
	manager.UsageReader
	manager.CommandWarmer
	manager.RestartNoticeCarrier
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
	// The delivery-cadence door is not installed here. A stand-in that embeds the allPorts interface is
	// read by Go as answering every capability that interface names, and several dialog stand-ins in this
	// package do exactly that while answering none of them - so installing the cadence door through this
	// one call would put a nil interface where the bridge reads a value. Tests that exercise delivery
	// install the door themselves (inWindowsCadence, stubCadence), and a bridge given no door answers the
	// cadence the centre states for a chat that chose nothing, which is the answer the delivery path
	// gives in production as well.
	b.usage = h
	b.commands = h
	b.notices = h
	if door, ok := h.(manager.DialogDoor); ok {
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
		cadence:    &stubCadence{a},
		usage:      &stubUsage{a},
		commands:   &stubCommands{a},
	}
}

// CadenceMode answers the delivery cadence this chat holds, and SetCadenceMode stores the one the reader
// tapped: the two halves of the door the bridge reads the cadence through and writes it through. The zero
// record answers what a chat that chose nothing gets - each block as a message of its own - so a test of
// the 30-second windows names that cadence instead of relying on an answer it does not care about.
func (f *stubAgent) CadenceMode(chatID int64) manager.Cadence {
	if f.cadenceMode == "" {
		return manager.CadenceDefault
	}
	return f.cadenceMode
}

func (f *stubAgent) SetCadenceMode(chatID int64, mode string) error {
	parsed, ok := manager.ParseCadence(mode)
	if !ok {
		return fmt.Errorf("the cadence stand-in was handed a value that names no cadence: %q", mode)
	}
	f.cadenceMode = parsed
	f.cadenceTaps = append(f.cadenceTaps, mode)
	return nil
}

// windowsCadence is the door a test names when the thing it pins is the 30-second window: it answers that
// one cadence for every chat and stores nothing. A chat that chose nothing gets each block as its own
// message, and in that cadence nothing accumulates in a window at all - which is the whole content of
// rows 3.1 and 3.2, and why a window test that did not say so would be testing a cadence it never chose.
type windowsCadence struct{}

func (windowsCadence) CadenceMode(int64) manager.Cadence  { return manager.CadenceWindows }
func (windowsCadence) SetCadenceMode(int64, string) error { return nil }

func inWindowsCadence(b *Bot) { b.cadence = windowsCadence{} }
