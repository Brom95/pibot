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

// DirectoryMaxRows is the row budget of a screen that lists a directory tree - the project picker, a file
// listing, the projects screen - as opposed to a menu of actions. Row 1.2 of
// the-directory-picker-walks-deeper-and-names-where-it-is gives it a longer column than a menu, on the reader's
// word of 2026-11-20 that a page of the picker was too small («размер страницы в пагинации слишком маленький»):
// a directory like /, 18 entries wide, paginated at 4 directories and never showed media on the page he was
// given. A row is one control in either budget; only the number of rows changes, and the keyboard shape report
// reads the budget of the screen that draws the keyboard (wire.go's Assemble takes it as an argument).
const DirectoryMaxRows = 30

// Validate reports what breaks the screen rule: a keyboard longer than the budget, or a row that carries
// something other than one control. The budget is the one the screen that draws this keyboard states - MaxRows
// for a menu, DirectoryMaxRows for a directory screen (row 1.2 of
// the-directory-picker-walks-deeper-and-names-where-it-is) - so a longer column is not reported as a broken
// screen, and a screen that really runs over is named with the budget it ran over.
func Validate(rows []Row, budget ...int) error {
	limit := MaxRows
	if len(budget) > 0 {
		limit = budget[0]
	}
	if len(rows) > limit {
		return fmt.Errorf("keyboard has %d rows, exceeds the %d-row budget of this screen", len(rows), limit)
	}
	for i, row := range rows {
		if len(row) > MaxButtonsPerRow {
			return fmt.Errorf("keyboard row %d carries %d controls, a menu row carries %d", i, len(row), MaxButtonsPerRow)
		}
	}
	return nil
}
