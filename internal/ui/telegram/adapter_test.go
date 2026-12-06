package telegram

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// What this file holds is the interface adapter's report rule: a keyboard is checked at the one place it
// is put together, and a refused key is reported instead of dropped. The byte rule itself no longer
// lives here - Decision 15 moved it to the transport beside the budget it enforces, and the bridge
// hands the check in as a parameter. The fixtures below mirror the transport rule so the presentation
// test can prove the funnel reports without naming a Telegram number of its own.

// TestAssembleRefusesAnOverLongCallbackKey is the byte-limit test. Telegram counts callback_data in
// bytes, not runes, and a key over the limit is not a shorter button but a button that answers nothing.
func TestAssembleRefusesAnOverLongCallbackKey(t *testing.T) {
	long := AgentCommandCallback(strings.Repeat("x", testCallbackLimit)) // one byte over the limit
	if n := len([]byte(long)); n <= testCallbackLimit {
		t.Fatalf("the test is not building an over-long key: %d bytes", n)
	}
	// Each control sits on its own row, because that is what a menu row carries now (row 2.1). The byte rule is
	// what this test measures, and a shape report from a two-control row would bury it.
	payload, refused := Assemble([]Row{
		{Button{Text: "Good", CallbackData: PageCallback(ScreenProjects, "x", 1)}},
		{Button{Text: "TooLong", CallbackData: long}},
	}, testKeyCheck)
	if len(refused) != 1 {
		t.Fatalf("an over-long key produced %d reports, want 1: %v", len(refused), refused)
	}
	if refused[0].Kind != ReportCallbackKey {
		t.Fatalf("the report is filed under %q, want %q", refused[0].Kind, ReportCallbackKey)
	}
	if refused[0].Subject != "TooLong" {
		t.Fatalf("the report names the wrong button: %+v", refused[0])
	}
	wantBytes := strconv.Itoa(len([]byte(long)))
	if !strings.Contains(refused[0].Reason, strconv.Itoa(testCallbackLimit)) || !strings.Contains(refused[0].Reason, wantBytes) {
		t.Fatalf("the report does not name the limit %d and the key's %s bytes: %s", testCallbackLimit, wantBytes, refused[0].Reason)
	}
	// Today the over-long key is still shown, because that is what the tree does until the key mapping
	// lands. The test pins both halves: the defect is reported, and it is not silently dropped.
	rows, ok := payload["inline_keyboard"].([][]map[string]any)
	if !ok || len(rows) != 2 || len(rows[1]) != 1 {
		t.Fatalf("the keyboard is not the one the rows describe: %v", payload)
	}
}

// TestAssembleCarriesNoRefusalForAKeyboardWithinTheLimit keeps the funnel from removing what Telegram
// accepts. The keyboard-shape limit in layout.go is pibot's own packing rule, so a keyboard over it is
// still a keyboard Telegram accepts and must not be truncated here.
func TestAssembleCarriesNoRefusalForAKeyboardWithinTheLimit(t *testing.T) {
	rows := []Row{
		{Button{Text: "Open", CallbackData: SessionActionCallback("sess-1")}},
		{Button{Text: "Levels", CallbackData: DetailLevelCallback("thinking", "full")}},
		{Button{Text: "Cancel", CallbackData: BackToProjectsCallback()}},
	}
	payload, refused := Assemble(rows, testKeyCheck)
	if len(refused) != 0 {
		t.Fatalf("buttons Telegram accepts were reported: %+v", refused)
	}
	keyboard, ok := payload["inline_keyboard"].([][]map[string]any)
	if !ok || len(keyboard) != 3 {
		t.Fatalf("payload is not the keyboard the rows describe: %v", payload)
	}
	if _, ok := keyboard[0][0]["callback_data"].(string); !ok {
		t.Fatalf("button carries no callback_data: %v", keyboard[0][0])
	}
}

// TestLayoutValidatorIsNotATelegramLimit records the distinction the funnel rests on. layout.go's
// MaxRows by MaxButtonsPerRow is this project's own packing rule — Telegram publishes no such limit —
// so Assemble does not enforce it, and a keyboard over it is refused by nobody but the menu that built
// it. Wiring Validate as a hard refusal would have dropped the start menu, which is wider than MaxRows
// today.
func TestLayoutValidatorIsNotATelegramLimit(t *testing.T) {
	over := make([]Row, MaxRows+1)
	for i := range over {
		over[i] = Row{Button{Text: "b", CallbackData: PageCallback(ScreenProjects, "p", i+1)}}
	}
	if err := Validate(over); err == nil {
		t.Fatalf("Validate accepts %d rows while it declares a limit of %d", len(over), MaxRows)
	}
	payload, reports := Assemble(over, testKeyCheck)
	shape := 0
	for _, r := range reports {
		if r.Kind == ReportKeyboardShape {
			shape++
		}
	}
	if shape != 1 {
		t.Fatalf("a keyboard over pibot's own row limit produced %d shape reports, want 1: %+v", shape, reports)
	}
	rows, ok := payload["inline_keyboard"].([][]map[string]any)
	if !ok || len(rows) != len(over) {
		t.Fatalf("Assemble truncated a keyboard Telegram accepts: %d rows of %d", len(rows), len(over))
	}
}

// TestTheCentreBuildsNoTelegramKeyboardOrKey is 4.3's other half. Before this move the centre spelled
// "inline_keyboard" and "callback_data" out by hand in four places, carried a second keyboard formatter
// of its own beside the one here, and minted two key prefixes itself.
func TestTheCentreBuildsNoTelegramKeyboardOrKey(t *testing.T) {
	// Row 16.14 (Decision 18) moved the bridge under this package, so the scan that used to read the
	// bridge's sources from here now reads the centre's: the half this guard holds is that the side which
	// is not the interface never spells the interface's wire shape.
	dir := filepath.Join("..", "..", "manager")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read the centre package to check its wire shape: %v", err)
	}
	forbidden := []string{
		`"inline_keyboard"`, `"callback_data"`, `"agentcmd:`, `"confirm-delete:`,
		`"back:projects"`, `"detail:"`,
	}
	var found []string
	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), "_test.go") || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatalf("cannot read %s: %v", entry.Name(), err)
		}
		for lineNo, line := range strings.Split(string(src), "\n") {
			for _, needle := range forbidden {
				if strings.Contains(line, needle) {
					found = append(found, entry.Name()+":"+strconv.Itoa(lineNo+1)+": "+strings.TrimSpace(line))
				}
			}
		}
	}
	if len(found) > 0 {
		t.Fatalf("the bridge builds Telegram keyboards or mints callback keys itself in %d place(s) — that is this package's job:\n%s",
			len(found), strings.Join(found, "\n"))
	}
}

// testCallbackLimit and testKeyCheck stand in for the transport rule. The presentation must not
// name a Telegram budget of its own, so the test supplies one and the presentation only calls it.
const testCallbackLimit = 64

func testKeyCheck(key string) error {
	if n := len([]byte(key)); n > testCallbackLimit {
		return fmt.Errorf("callback data over Telegram's limit: %d bytes for %q, limit %d", n, key, testCallbackLimit)
	}
	return nil
}
