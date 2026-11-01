package agent

// CommandSpec is one command the agent offers for a conversation. The names are the
// agent's own spellings and travel as opaque text: an interface layer may show a
// command and send it back unchanged, but it must not parse it, guess what it does,
// or build a name the agent has not offered.
//
// Only the adapter reads SourcePath, Scope and Origin: they say where a command came
// from in that agent's configuration, which is a fact no other layer may act on.
type CommandSpec struct {
	Name        string
	Description string

	// Kind classifies the command in the agent's own terms. It carries no value
	// declared here, because the classification is the agent's, not ours.
	Kind string

	SourcePath string
	Scope      string
	Origin     string
}
