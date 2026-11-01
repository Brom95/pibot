package telegram

// The budgets Telegram itself imposes, declared once here because this package is the only
// one that speaks to the Bot API. The bridge and the presentation read these values; neither
// declares its own copy. Decision 15 in the design of layered-module-architecture records the
// rule, and TestTelegramImposedBudgetsAreDeclaredHere refuses a copy elsewhere.
const (
	// MessageTextMaxLen is the longest rich text Telegram accepts for one delivered message.
	// The bridge derives its paragraph budget from it.
	MessageTextMaxLen = 4096

	// MessageEntityMaxLen is the longest one message entity may be after entities are parsed.
	// core.telegram.org/bots/api states this ceiling for every entity kind. The renderer must
	// keep each entity under it, not only the whole message.
	MessageEntityMaxLen = 1024

	// CallbackDataMaxBytes is the byte ceiling for one button callback_data.
	CallbackDataMaxBytes = 64

	// MenuCommandsMax is how many BotCommand entries setMyCommands accepts for one command
	// scope before it rejects the whole list.
	MenuCommandsMax = 100

	// CommandDescriptionMaxLen is the longest a command description may be in the menu.
	CommandDescriptionMaxLen = 256
)
