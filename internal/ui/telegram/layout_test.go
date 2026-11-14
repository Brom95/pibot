package telegram

import "testing"

// TestValidateFitsLimit, TestValidateTooManyRows and the column rule of row 2.1 live in layout_column_test.go,
// where the one-control-per-row rule is stated next to the budget it rests on.

func TestValidateTooManyButtons(t *testing.T) {
	btns := make(Row, 0, 11)
	for i := 0; i < 11; i++ {
		btns = append(btns, Button{"X", "x", false})
	}
	rows := []Row{btns}
	if err := Validate(rows); err == nil {
		t.Fatal("expected error for too many buttons")
	}
}
