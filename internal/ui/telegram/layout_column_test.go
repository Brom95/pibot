package telegram

import (
	"strings"
	"testing"
)

// TestValidateFitsLimit pins a keyboard that sits inside the screen rule: no longer than the budget, and one
// control in every row. The row that held two controls is what the rule no longer accepts (change
// every-menu-redrawn-in-its-message, row 2.1).
func TestValidateFitsLimit(t *testing.T) {
	rows := []Row{
		Row{Button{"A", "a", false}},
		Row{Button{"B", "b", false}},
		Row{Button{"C", "c", false}},
	}
	if err := Validate(rows); err != nil {
		t.Fatalf("a keyboard of %d single-control rows is refused: %v", len(rows), err)
	}
}

func TestValidateTooManyRows(t *testing.T) {
	rows := make([]Row, 0, MaxRows+1)
	for i := 0; i < MaxRows+1; i++ {
		rows = append(rows, Row{Button{"X", "x", false}})
	}
	if err := Validate(rows); err == nil {
		t.Fatalf("expected an error for a keyboard of %d rows over a budget of %d", len(rows), MaxRows)
	}
}

// TestARowCarryingTwoControlsBreaksTheColumnRule: a menu is read top to bottom, so a row of two controls is the
// thing the rule exists to name, not something that slips through because the row count is still small.
func TestARowCarryingTwoControlsBreaksTheColumnRule(t *testing.T) {
	rows := []Row{
		Row{Button{"A", "a", false}},
		Row{Button{"B", "b", false}, Button{"C", "c", false}},
	}
	err := Validate(rows)
	if err == nil {
		t.Fatalf("a row carrying two controls passes the rule that says a row carries one: %v", rows)
	}
	if !strings.Contains(err.Error(), "row 1") || !strings.Contains(err.Error(), "2 controls") {
		t.Fatalf("the report does not name the row and what it carries: %q", err.Error())
	}
}

// TestARowCarryingTwoControlsIsReportedAndStillShown keeps the rule a report rather than a refusal: a keyboard
// the reader is offered is better than a screen that vanishes because its builder packed two controls together.
func TestARowCarryingTwoControlsIsReportedAndStillShown(t *testing.T) {
	rows := []Row{
		Row{Button{"A", "nav:action:a", false}},
		Row{Button{"B", "nav:action:b", false}, Button{"C", "nav:action:c", false}},
	}
	payload, reports := Assemble(rows, testKeyCheck)
	shape := 0
	var reason string
	for _, r := range reports {
		if r.Kind == ReportKeyboardShape {
			shape++
			reason = r.Reason
		}
	}
	if shape != 1 {
		t.Fatalf("a row of two controls produced %d shape reports, want 1: %+v", shape, reports)
	}
	if !strings.Contains(reason, "2 controls") {
		t.Fatalf("the shape report does not say what is wrong with the row: %q", reason)
	}
	keyboard, ok := payload["inline_keyboard"].([][]map[string]any)
	if !ok || len(keyboard) != 2 || len(keyboard[1]) != 2 {
		t.Fatalf("the keyboard the reader is owed was not returned intact: %v", payload)
	}
}
