package telegram

// Button represents a Telegram inline keyboard button.
type Button struct {
	Text         string
	CallbackData string
	StylePrimary bool
}

// Row represents a row of buttons in a Telegram inline keyboard.
type Row []Button

// KeyboardBuilder assembles inline keyboards consistently.
type KeyboardBuilder struct{}

// BuildInlineKeyboard assembles rows into the Telegram inline_keyboard format.
func BuildInlineKeyboard(rows []Row) map[string]any {
	keyboard := [][]map[string]any{}
	for _, row := range rows {
		telegramRow := make([]map[string]any, 0, len(row))
		for _, btn := range row {
			telegramRow = append(telegramRow, map[string]any{
				"text":          btn.Text,
				"callback_data": btn.CallbackData,
			})
		}
		if len(telegramRow) == 0 {
			continue
		}
		keyboard = append(keyboard, telegramRow)
	}
	return map[string]any{"inline_keyboard": keyboard}
}

// EmptyKeyboard returns an inline keyboard with no rows.
func EmptyKeyboard() map[string]any {
	return map[string]any{"inline_keyboard": [][]map[string]any{}}
}

// RichTextButton represents a Telegram rich-text button with a callback.
type RichTextButton struct {
	Text         string
	CallbackData string
}

// BuildRichButtons assembles rows into the Telegram rich-button format.
// Each button is a {"rich_text_button": {"text": ..., "callback_data": ...}} entry.
func BuildRichButtons(rows []Row) []map[string]any {
	buttons := []map[string]any{}
	for _, row := range rows {
		for _, btn := range row {
			buttons = append(buttons, map[string]any{
				"rich_text_button": map[string]any{
					"text":          btn.Text,
					"callback_data": btn.CallbackData,
					"style":         "primary",
				},
			})
		}
	}
	return buttons
}

// ClearInlineKeyboard is the markup that takes the controls away from a message. An edit that carries no
// reply_markup at all leaves the old keyboard hanging on the message, so the daemon hands an empty one
// instead: a question that was answered must not go on inviting a tap that can answer nothing.
func ClearInlineKeyboard() map[string]any {
	return map[string]any{"inline_keyboard": [][]map[string]any{}}
}
