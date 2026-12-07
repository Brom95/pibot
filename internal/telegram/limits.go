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

	// The three budgets Telegram puts on one rich message, taken from the page this checkout keeps at
	// reference/telegram/core_telegram_org_bots_api_rich_messages.md lines 19 to 21 (read 2026-11-16). Decision
	// 12 of render-agent-markdown-whole-in-telegram puts them here because the send path counts its own payload
	// against the first two and splits a message that would not fit instead of offering the transport one it
	// will refuse; the nesting budget is the depth a nested list is capped at (Decision 4 of the same design).
	//
	// Two more budgets sit on that page and are deliberately not declared here: "Up to **50 media attachments**
	// in total", which the bridge cannot reach because it mints no media block (Decision 6: an image link
	// renders as text), and "Up to **20 columns** in a table", which has no guard yet because no measurement of
	// a real answer over twenty columns exists to write one from.

	// RichMessageMaxChars is the longest rich message text Telegram accepts. The page states "Up to 32768 UTF-8
	// characters in the rich message text, including custom emoji alternative text and formula source", so the
	// count is of characters the reader is shown, formula source included, not of the markup the bridge sends.
	RichMessageMaxChars = 32768

	// RichMessageMaxBlocks is how many blocks one rich message may carry. The page states "Up to 500 blocks,
	// including nested blocks, list items, ordered list items, table rows, quotation blocks, and details
	// blocks", so a payload counted only at its top level under-reads what Telegram counts.
	RichMessageMaxBlocks = 500

	// RichMessageNestingMaxLevels is how deep nesting may go in one rich message. The page states "Up to 16
	// levels of nested formatting and blocks", and a list deeper than that is carried inside the deepest block
	// Telegram takes with its marker written out in front of its text.
	RichMessageNestingMaxLevels = 16

	// The three file budgets, each quoted from core.telegram.org/bots/api read 2026-11-19. They are declared here
	// for the same reason as the budgets above - Decision 15 of layered-module-architecture refuses a copy of a
	// number Telegram imposes anywhere else - and the bridge needs them before it offers a file: a send it knows
	// cannot land is refused with the file's size and the budget in front of the reader, not attempted and read
	// back later as an API status.
	//
	// Telegram writes MB without saying whether it counts 1000 or 1024. These take the 1024 reading, the larger of
	// the two and the one the transport's own read cap already used (Client.DownloadFile). The reading is stated,
	// not measured: no run here put a file at the boundary through the API. If Telegram counts decimal megabytes,
	// a send of a file between 50,000,000 and 52,428,800 bytes reaches the API and is refused there, where the
	// requirement Log Telegram API errors logs the status it answers with.

	// DocumentSendMaxBytes is the largest document a bot may upload. The API states "Bots can currently send
	// files of any type of up to 50 MB in size" at #senddocument, and holds a photo to 10 MB.
	DocumentSendMaxBytes = 50 * 1024 * 1024

	// FileDownloadMaxBytes is the largest file getFile serves to a bot: "The maximum file size to download is
	// 20 MB", stated on the File object at #file. A document the reader sends above it is unreachable through
	// api.telegram.org whatever the chat interface offers, so the bridge names it as lost instead of trying.
	FileDownloadMaxBytes = 20 * 1024 * 1024

	// SendViaURLMaxBytes is the largest file a bot may hand over as an HTTP URL for Telegram to fetch. The
	// Sending files section states "5 MB max size for photos and 20 MB max for other types of content". The
	// bridge sends no file by URL today; the number is declared so a change that starts to has one place to read.
	SendViaURLMaxBytes = 20 * 1024 * 1024

	// DocumentCaptionMaxLen is the longest caption Telegram carries on one document. The API states "Caption
	// of the file for bots, 0-1024 characters after entities parsing" at #senddocument. The count is of
	// characters, the unit Characters counts (row 3.3 of agent-sends-a-file-to-the-chat: a caption over it is
	// refused before any byte is uploaded, with both numbers in front of the reader).
	DocumentCaptionMaxLen = 1024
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
