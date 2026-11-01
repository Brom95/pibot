package bot

import (
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/pi"
)

func TestSessionLabel(t *testing.T) {
	base := time.Date(2026, 10, 24, 6, 50, 37, 0, time.UTC)

	tests := []struct {
		name string
		e    pi.SessionEntry
		want strings.Builder
	}{
		{
			name: "with first message this year",
			e: pi.SessionEntry{
				FirstMsg:    "[telegram] Тестовое сообщение о очень длинном описании сессии",
				LastMsgTime: base,
			},
		},
		{
			name: "active gets busy marker",
			e: pi.SessionEntry{
				FirstMsg:    "Привет",
				LastMsgTime: base,
				Active:      true,
			},
		},
		{
			name: "no first message falls back to time only",
			e: pi.SessionEntry{
				LastMsgTime: base,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			label := sessionLabel(tc.e)
			// Always starts with the clock emoji.
			if !strings.HasPrefix(label, "🕐 ") {
				t.Errorf("label = %q, want prefix 🕐 ", label)
			}
			// Busy marker present iff active.
			if tc.e.Active && !strings.Contains(label, "⏳") {
				t.Errorf("label = %q, want ⏳ marker", label)
			}
			if !tc.e.Active && strings.Contains(label, "⏳") {
				t.Errorf("label = %q, do not want ⏳ marker", label)
			}
			// Telegram inline-button text must fit in 64 runes.
			if n := len([]rune(label)); n > 64 {
				t.Errorf("label has %d runes, want <= 64: %q", n, label)
			}
		})
	}
}

func TestSessionTimeLabelYearBoundaries(t *testing.T) {
	now := time.Now().UTC()
	thisYear := time.Date(now.Year(), now.Month(), now.Day(), 6, 50, 0, 0, time.UTC)
	lastYear := time.Date(now.Year()-1, now.Month(), now.Day(), 6, 50, 0, 0, time.UTC)

	thisYearStr := sessionTimeLabel(thisYear)
	lastYearStr := sessionTimeLabel(lastYear)

	// Current-year label omits the year; a prior-year label includes it.
	if strings.Contains(thisYearStr, lastYear.Format("2006")) {
		t.Errorf("this-year label %q should not include the year", thisYearStr)
	}
	if !strings.Contains(lastYearStr, lastYear.Format("2006")) {
		t.Errorf("last-year label %q should include the year %q", lastYearStr, lastYear.Format("2006"))
	}
}

// TestSessionLabelShowsTheAgentsOwnName says what a session the person named is labelled
// by. pi records a name for a session and shows that name in its own picker instead of the
// first message; the bridge shows the same thing rather than a first line it reconstructed.
func TestSessionLabelShowsTheAgentsOwnName(t *testing.T) {
	base := time.Date(2026, 10, 24, 6, 50, 37, 0, time.UTC)

	unnamed := pi.SessionEntry{FirstMsg: "[telegram] первый вопрос", LastMsgTime: base}
	if label := sessionLabel(unnamed); !strings.Contains(label, "первый вопрос") {
		t.Fatalf("label for an unnamed session = %q, want the first message while there is no name", label)
	}

	named := pi.SessionEntry{Name: "Refactor auth module", FirstMsg: "первый вопрос", LastMsgTime: base}
	label := sessionLabel(named)
	if !strings.Contains(label, "Refactor auth module") {
		t.Fatalf("label for a named session = %q, want the name the agent carries", label)
	}
	if strings.Contains(label, "первый вопрос") {
		t.Fatalf("label = %q, want the name to stand in place of the first message, not beside it", label)
	}

	// A name longer than the label cap still has to fit the button's 64-rune limit.
	long := pi.SessionEntry{Name: strings.Repeat("и", 80), LastMsgTime: base}
	if n := len([]rune(sessionLabel(long))); n > 64 {
		t.Fatalf("label for a long name has %d runes, want <= 64: %q", n, sessionLabel(long))
	}
}
