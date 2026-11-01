package agent

// AgentKind names which agent implementation a centre is talking to. It is a label,
// not a type: nothing may switch behaviour on it except the composition root, which
// is the only place that knows an implementation exists at all.
type AgentKind string

// AgentKindPi names the pi adapter. Today the same spelling lives in internal/pi as
// pi.AgentKindPi; it moves here because the centre keeps a label for the agent it
// drives and must not import the adapter to get one.
const AgentKindPi AgentKind = "pi"

// AgentStatus is what the adapter reports about one conversation's agent process:
// whether it is answering right now or waiting. The centre uses it to decide if a
// prompt would collide with a live run, and the interface layer uses it for the
// status it displays. It says nothing about *why* a run ended; that is StopReason.
type AgentStatus string

const (
	// StatusIdle means the agent is not working on this conversation. The adapter
	// reports it only when the agent itself says it will not continue on its own.
	StatusIdle AgentStatus = "idle"

	// StatusRunning means a run is in flight for this conversation.
	StatusRunning AgentStatus = "running"

	// StatusUnknown means the adapter could not tell. It is a real answer and not a
	// zero value to be treated as idle: a centre that cannot tell must not assume
	// the conversation is free.
	StatusUnknown AgentStatus = "unknown"
)

// Capability is the code the centre carries when an adapter does not implement a
// port. The port itself is discovered once, at wiring time, by asserting for it;
// this is what the centre keeps afterwards so an absent capability can be recorded,
// refused with a reason, and announced once instead of silently doing nothing.
//
// The wording a user sees for a missing capability belongs to the interface layer:
// the centre carries this code, not a sentence.
type Capability string

const (
	// CapabilityRun is the ability to drive a run: RunDriver.
	CapabilityRun Capability = "run"

	// CapabilitySessions is the ability to read and switch the agent's own sessions:
	// SessionCatalog.
	CapabilitySessions Capability = "sessions"

	// CapabilityProjects is the ability to report the directories the agent knows as
	// projects: ProjectSource.
	CapabilityProjects Capability = "projects"

	// CapabilityCommands is the ability to report the commands the agent offers:
	// CommandSource.
	CapabilityCommands Capability = "commands"

	// CapabilityRuntimeFacts is the ability to report live state and figures:
	// RuntimeFacts.
	CapabilityRuntimeFacts Capability = "runtime-facts"

	// CapabilityModels is the ability to report and change models and reasoning
	// levels: ModelCatalog.
	CapabilityModels Capability = "models"

	// CapabilityResume is the ability to return a conversation to a recorded session
	// and tell the agent about it: Resumer.
	CapabilityResume Capability = "resume"
)
