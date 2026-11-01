package telegram

import "fmt"

// MaxRows is this project's own packing rule for how many rows a menu may carry. It is not a
// Telegram limit and it is deliberately not kept in the transport beside the numbers Telegram
// does impose: core.telegram.org/bots/api and core.telegram.org/api/buttons were read on
// 2026-07-02 and neither states a row count or a per-row button count for an inline keyboard -
// the strings "5 rows" and "10 buttons" appear 0 times in either. A limit Telegram does not
// state cannot be cited to Telegram. It is reported by Assemble rather than enforced, because
// refusing a keyboard over it would remove a menu that delivers today.
const MaxRows = 5

// MaxButtonsPerRow is this project's own per-row button count, for the same reason.
const MaxButtonsPerRow = 10

// Validate checks that a keyboard fits Telegram's 5-row × 10-button limit.
func Validate(rows []Row) error {
	if len(rows) > MaxRows {
		return fmt.Errorf("keyboard has %d rows, exceeds max %d", len(rows), MaxRows)
	}
	for i, row := range rows {
		if len(row) > MaxButtonsPerRow {
			return fmt.Errorf("keyboard row %d has %d buttons, exceeds max %d", i, len(row), MaxButtonsPerRow)
		}
	}
	return nil
}
