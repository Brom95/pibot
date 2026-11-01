package telegram

import "testing"

func TestValidateFitsLimit(t *testing.T) {
	rows := []Row{
		Row{Button{"A", "a", false}},
		Row{Button{"B", "b", false}, Button{"C", "c", false}},
		Row{Button{"D", "d", false}},
		Row{Button{"E", "e", false}},
		Row{Button{"F", "f", false}},
	}
	if err := Validate(rows); err != nil {
		t.Fatalf("expected valid, got %v", err)
	}
}

func TestValidateTooManyRows(t *testing.T) {
	rows := make([]Row, 0, 6)
	for i := 0; i < 6; i++ {
		rows = append(rows, Row{Button{"X", "x", false}})
	}
	if err := Validate(rows); err == nil {
		t.Fatal("expected error for too many rows")
	}
}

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
