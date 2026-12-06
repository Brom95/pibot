package telegram

import (
	"github.com/brom/pibot/internal/agent"
	"strings"
	"testing"
	"time"
)

func TestSessionLabel(t *testing.T) {
	base := time.Date(2026, 10, 24, 6, 50, 37, 0, time.UTC)

	tests := []struct {
		name string
		e    agent.SessionMeta
		want strings.Builder
	}{
		{
			name: "with first message this year",
			e: agent.SessionMeta{
				FirstPrompt:  "[reader] Test message about a very long description of the session",
				LastActiveAt: base,
			},
		},
		{
			name: "the session a live conversation is on gets the busy marker",
			e: agent.SessionMeta{
				FirstPrompt:  "Hi",
				LastActiveAt: base,
				Current:      true,
			},
		},
		{
			name: "no first message falls back to time only",
			e: agent.SessionMeta{
				LastActiveAt: base,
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
			// The busy marker is present exactly when the core reports this session as the one a
			// conversation is on.
			if tc.e.Current && !strings.Contains(label, "⏳") {
				t.Errorf("label = %q, want ⏳ marker", label)
			}
			if !tc.e.Current && strings.Contains(label, "⏳") {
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

	unnamed := agent.SessionMeta{FirstPrompt: "[reader] the first question", LastActiveAt: base}
	if label := sessionLabel(unnamed); !strings.Contains(label, "the first question") {
		t.Fatalf("label for an unnamed session = %q, want the first message while there is no name", label)
	}

	named := agent.SessionMeta{Name: "Refactor auth module", FirstPrompt: "the first question", LastActiveAt: base}
	label := sessionLabel(named)
	if !strings.Contains(label, "Refactor auth module") {
		t.Fatalf("label for a named session = %q, want the name the agent carries", label)
	}
	if strings.Contains(label, "the first question") {
		t.Fatalf("label = %q, want the name to stand in place of the first message, not beside it", label)
	}

	// A name longer than the label cap still has to fit the button's 64-rune limit.
	long := agent.SessionMeta{Name: strings.Repeat("é", 80), LastActiveAt: base}
	if n := len([]rune(sessionLabel(long))); n > 64 {
		t.Fatalf("label for a long name has %d runes, want <= 64: %q", n, sessionLabel(long))
	}
}
