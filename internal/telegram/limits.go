package telegram

import "unicode/utf8"

// The budgets Telegram itself imposes, each one taken from core.telegram.org/bots/api and
// declared once here because this package is the only one that speaks to the Bot API. The bridge
// and the presentation read these values; neither declares its own copy. Decision 15 in the
// design of layered-module-architecture records the rule, and TestTelegramImposedBudgetsAreDeclaredHere
// refuses a copy elsewhere. A number that is ours rather than Telegram's is not here: the bridge's
// 32-character command name and its layout ceilings are stated where they are chosen.
const (
	// MessageTextMaxLen is the longest message text Telegram accepts. The API states
	// "Text of the message to be sent, 1-4096 characters after entities parsing". It counts
	// characters in the text as Telegram sees it after the entities are parsed, not bytes and not
	// the markup we send, so a byte count over the rendered markup is the stricter side.
	MessageTextMaxLen = 4096

	// CallbackDataMaxBytes is the byte ceiling for one button callback_data. The API states
	// "Data to be sent in a callback query to the bot when the button is pressed, 1-64 bytes".
	// The unit is bytes, not characters.
	CallbackDataMaxBytes = 64

	// MenuCommandsMax is how many commands setMyCommands accepts. The API states
	// "At most 100 commands can be specified", and a longer list is rejected outright.
	MenuCommandsMax = 100

	// CommandNameMaxLen is the length ceiling for one BotCommand name. The API states
	// "Text of the command; 1-32 characters. Can contain only lowercase English letters,
	// digits and underscores".
	CommandNameMaxLen = 32

	// CommandDescriptionMaxLen is the longest a menu command description may be. The API states
	// "Description of the command; 1-256 characters".
	CommandDescriptionMaxLen = 256

	// MenuDescriptionTotalMax is the most a single setMyCommands call may carry in
	// descriptions added together. This one is not in the API text - it was measured
	// against the Bot API on 2026-11-03, on this machine, with a command list scoped to
	// a language no reader has so nobody's menu moved: twenty commands carrying 250
	// characters of description each - five thousand in all - were accepted, and the same
	// list with one more character somewhere (five thousand and one) was refused with
	// BOT_COMMANDS_TOO_MUCH. It is separate from MenuCommandsMax: 100 commands with short
	// descriptions are accepted, and 49 commands carrying this project's real agent
	// descriptions (5206 characters in all) were not.
	MenuDescriptionTotalMax = 5000
)

// Characters counts a string the way the Bot API counts its lengths: Unicode code
// points. Measured on 2026-11-03 rather than inferred - the same five-thousand-character
// description budget was filled with Cyrillic text (one byte more per character than
// ASCII, so ten thousand bytes) and with emoji (two UTF-16 units and four bytes per
// character, so twenty thousand bytes), and both were accepted, while five thousand and
// one characters were refused either way. Counting bytes, as some of this package once
// did, refuses advertisements Telegram would happily take.
func Characters(s string) int {
	return utf8.RuneCountInString(s)
}
