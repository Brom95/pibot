package telegram

import "testing"

func TestBuildInlineKeyboardProducesCorrectStructure(t *testing.T) {
	rows := []Row{
		Row{Button{"A", "a", false}, Button{"B", "b", false}},
		Row{Button{"C", "c", false}},
	}
	kb := BuildInlineKeyboard(rows)
	inline, ok := kb["inline_keyboard"]
	if !ok {
		t.Fatal("expected inline_keyboard key")
	}
	rowsArr, ok := inline.([][]map[string]any)
	if !ok {
		t.Fatal("expected [][]map[string]any")
	}
	if len(rowsArr) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rowsArr))
	}
	if len(rowsArr[0]) != 2 {
		t.Fatalf("expected 2 buttons in row 0, got %d", len(rowsArr[0]))
	}
	if rowsArr[0][0]["text"] != "A" || rowsArr[0][0]["callback_data"] != "a" {
		t.Fatalf("unexpected button: %v", rowsArr[0][0])
	}
}

func TestEmptyKeyboardProducesEmptyRows(t *testing.T) {
	kb := EmptyKeyboard()
	inline, ok := kb["inline_keyboard"]
	if !ok {
		t.Fatal("expected inline_keyboard key")
	}
	if _, ok := inline.([][]map[string]any); !ok {
		t.Fatal("expected empty rows as [][]map[string]any")
	}
}

// TestBuildInlineKeyboardRejectsInvalidFields ensures inline keyboard buttons
// only contain Telegram-supported fields (text, callback_data, url, switch_inline_*).
// This catches regressions like accidentally adding "style" (which is only valid
// for rich-text keyboardButton, not inline_keyboard buttons).
func TestBuildInlineKeyboardRejectsInvalidFields(t *testing.T) {
	rows := []Row{
		Row{Button{"A", "a", false}, Button{"B", "b", true}},
	}
	kb := BuildInlineKeyboard(rows)
	inline, ok := kb["inline_keyboard"]
	if !ok {
		t.Fatal("expected inline_keyboard key")
	}
	rowsArr, ok := inline.([][]map[string]any)
	if !ok {
		t.Fatal("expected [][]map[string]any")
	}
	allowed := map[string]bool{
		"text":                         true,
		"callback_data":                true,
		"url":                          true,
		"switch_inline_callback":       true,
		"switch_inline_callback_query": true,
	}
	for _, r := range rowsArr {
		for _, btn := range r {
			for key := range btn {
				if !allowed[key] {
					t.Fatalf("inline keyboard button has invalid field %q (only text/callback_data/url/switch_inline_* allowed)", key)
				}
			}
		}
	}
}
