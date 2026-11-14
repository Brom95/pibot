package telegram

import "fmt"

// MaxRows is this project's own screen rule: how many controls a menu may carry before the screen stops being
// read at a glance. It is not a Telegram limit and it is deliberately not kept in the transport beside the
// numbers Telegram does impose. The InlineKeyboardMarkup type page (core.telegram.org/bots/api/types/
// inlinekeyboardmarkup.md, read 2026-11-14) carries one field, `inline_keyboard`, described as "array of button
// rows, each represented by an Array of InlineKeyboardButton": no row count, no per-row count. A search of the
// Bot API pages for a stated button total returned nothing, and the strings "5 rows" and "10 buttons" appear 0
// times in the two pages read on 2026-07-02. A limit Telegram does not state cannot be cited to Telegram. It is
// reported by Assemble rather than enforced, because refusing a keyboard over it would remove a menu that
// delivers today.
//
// It was five while a row could hold several controls. A menu is a column now, one control per row, so the same
// screen needs a longer column: the budget is spent by the screen's own controls first, and a list gets the rows
// that are left (change every-menu-redrawn-in-its-message, decision 4).
const MaxRows = 10

// MaxButtonsPerRow is how many controls a row of a menu may carry: one. A second control in a row is how the
// detail-level submenu used to read - four clipped words on one line - and the reader chose the column over it.
// The number is reported, not enforced, for the same reason MaxRows is.
const MaxButtonsPerRow = 1

// Validate reports what breaks the screen rule: a keyboard longer than the budget, or a row that carries
// something other than one control.
func Validate(rows []Row) error {
	if len(rows) > MaxRows {
		return fmt.Errorf("keyboard has %d rows, exceeds max %d", len(rows), MaxRows)
	}
	for i, row := range rows {
		if len(row) > MaxButtonsPerRow {
			return fmt.Errorf("keyboard row %d carries %d controls, a menu row carries %d", i, len(row), MaxButtonsPerRow)
		}
	}
	return nil
}
