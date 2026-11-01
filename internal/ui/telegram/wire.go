package telegram

import (
	"errors"
	"fmt"
)

// MaxCallbackBytes is Telegram's own limit on callback_data. research.md §14 records it as a hard
// rule, and it is the reason a key built out of a live directory path can produce a button that does
// nothing at all: the send succeeds and the press never arrives.
const MaxCallbackBytes = 64

// ErrCallbackTooLong is what a key over Telegram's limit is refused with. It is exported so the
// centre can report a refusal rather than discover it as a dead button in chat.
var ErrCallbackTooLong = errors.New("callback data over Telegram's limit")

// CheckCallbackKey refuses a key Telegram will not deliver, naming the key and its byte length. The
// count is in bytes, not runes, because Telegram's limit is in bytes.
func CheckCallbackKey(key string) error {
	if n := len([]byte(key)); n > MaxCallbackBytes {
		return fmt.Errorf("%w: %d bytes for %q, limit %d", ErrCallbackTooLong, n, key, MaxCallbackBytes)
	}
	return nil
}

// AgentCommandCallback mints the key for one of the selected agent's own commands. The spelling lives
// here and nowhere else: today the centre builds it itself and checks the byte limit itself, which is
// the split 4.3 has to end.
func AgentCommandCallback(name string) string { return "agentcmd:" + name }

// DetailLevelCallback mints the key for one detail-level choice on one stream. The levels menu used
// to be assembled by hand in the centre, with this key spelled out beside a Russian label. The
// spelling is the legacy detail scheme rather than the nav: one, and it stays the legacy one here
// because a keyboard already in chat carries it.
func DetailLevelCallback(stream, level string) string { return "detail:" + stream + ":" + level }

// DetailBackCallback mints the key that returns from a detail submenu to the detail menu.
func DetailBackCallback() string { return "detail:menu" }

// ConfirmDeleteCallback mints the key that asks the reader to confirm deleting a project's settled
// sessions. The confirmation dialog used to be assembled in the centre with this key spelled out beside
// two Russian sentences.
func ConfirmDeleteCallback(projectDir string) string { return "confirm-delete:" + projectDir }

// BackToProjectsCallback mints the key that leaves the confirmation dialog and returns to the project
// list. It is the legacy back spelling because a keyboard already in chat carries it; the nav: scheme
// has its own BackCallback.
func BackToProjectsCallback() string { return "back:projects" }

// Report is one thing this interface noticed about a keyboard it is about to show and that the reader
// will not see: a key Telegram will not deliver, or a keyboard wider than this project's own packing
// rule. It is reported rather than swallowed, because both facts were previously invisible.
type Report struct {
	// Kind is "callback_key" for a key over Telegram's byte limit, and "keyboard_shape" for a keyboard
	// over this project's own row limits.
	Kind string
	// Subject is what the report is about — a button label, or a row count.
	Subject string
	Reason  string
}

// ReportCallbackKey is the Kind a key Telegram will not carry is reported with.
const ReportCallbackKey = "callback_key"

// ReportKeyboardShape is the Kind a keyboard over layout.go's row limits is reported with. That limit
// is pibot's own packing rule, not a Telegram limit, which is why it is reported here and not enforced:
// the start menu is wider than MaxRows today, and refusing it would remove a keyboard that works.
const ReportKeyboardShape = "keyboard_shape"

// Assemble is the one funnel every keyboard this interface shows goes through, and it is where both
// limits are looked at. Telegram's own rule — callback_data must fit 64 bytes — is checked for every
// button, and layout.go's validator, which had no caller at all before this, is applied to the shape.
// What it finds is reported. What it does is still show the keyboard: a button whose key is too long
// stays on the keyboard, which is today's behaviour and a known defect — pressing it answers nothing —
// and removing it is the job of the key mapping 4.3 names, which needs the screen state group 5 lands.
// Before this funnel, the byte rule was checked at one build site out of many and the shape rule was
// checked nowhere.
func Assemble(rows []Row) (map[string]any, []Report) {
	return assemble(rows, BuildInlineKeyboard(rows))
}

// Assemble reports what it found beside the payload it built.
func assemble(rows []Row, payload map[string]any) (map[string]any, []Report) {
	return payload, reportsFor(rows)
}

func reportsFor(rows []Row) []Report {
	var reports []Report
	if err := Validate(rows); err != nil {
		reports = append(reports, Report{Kind: ReportKeyboardShape, Subject: fmt.Sprintf("%d rows", len(rows)), Reason: err.Error()})
	}
	for i, row := range rows {
		for j, btn := range row {
			if err := CheckCallbackKey(btn.CallbackData); err != nil {
				label := btn.Text
				if label == "" {
					label = fmt.Sprintf("row %d button %d", i, j)
				}
				reports = append(reports, Report{Kind: ReportCallbackKey, Subject: label, Reason: err.Error()})
			}
		}
	}
	return reports
}
