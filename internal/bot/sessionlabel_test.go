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
