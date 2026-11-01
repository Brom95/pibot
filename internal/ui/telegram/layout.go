package telegram

import "fmt"

// MaxRows is the Telegram inline keyboard row limit.
const MaxRows = 5

// MaxButtonsPerRow is the Telegram inline keyboard button limit per row.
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
