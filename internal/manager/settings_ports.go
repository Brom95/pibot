package manager

// These are the settings a bridge asks the centre for on a reader's behalf: how much of each run stream
// a conversation shows, what a status line prints and where, and how one chat wants its run delivered.
// They live here because the values they carry - the detail level, the cadence, the status line's parts -
// are the centre's own, and a bridge that asks them through this package names the centre rather than one
// engine behind it (row 16.6 of layered-module-architecture). Row 14.3 lists the settings a bridge should
// ask for in the generalized agent's language with the concrete side translating; these are the first of
// those to be spoken at their home.
// VerbositySettings is what the bridge asks for how much of each run stream this conversation shows.
type VerbositySettings interface {
	DetailLevels(chatID int64) DetailLevels
	SetDetailLevel(chatID int64, stream string, level DetailLevel)
}

// StatuslineSettings is what the bridge asks for the values behind a conversation's status line - whether it shows, which parts of it show, and where each part sits. The words a reader taps with belong to the interface layer; these are the settings behind them.
// ChatWorkReader is how the interface side asks what a chat's project stands on: the change its work is on,
// how far that change's task rows have come, and what its goal says. The answer is read at the moment the
// message is composed - a figure kept from the previous message is a figure the reader was told twice - and an
// interface that gets an error draws the line without the two work elements rather than guessing at a number.
type ChatWorkReader interface {
	WorkForChat(chatID int64) (WorkAnswer, error)
}

type StatuslineSettings interface {
	StatusLineEnabled(chatID int64) bool
	// SetStatusLineEnabled stores the state the statusline switch of the settings menu shows. The port read
	// the state without a way to write it, which is how a switch that named a state ended up unable to change
	// one (change every-menu-redrawn-in-its-message, row 1.4).
	SetStatusLineEnabled(chatID int64, enabled bool) error
	StatusLineVisibility(chatID int64, element string) bool
	SetStatusLineVisibility(chatID int64, element string, visible bool) error
	StatusLinePosition(chatID int64, element string) string
	SetStatusLinePosition(chatID int64, element string, position string) error
}

// StreamCadenceSettings is what the bridge asks for the way one chat wants its run delivered: every
// finalised block as a message of its own, or the blocks gathered into 30-second windows. The words a
// reader taps with belong to the interface layer; these are the values behind them.
type StreamCadenceSettings interface {
	CadenceMode(chatID int64) Cadence
	SetCadenceMode(chatID int64, mode string) error
}
