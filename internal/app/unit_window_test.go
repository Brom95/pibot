package app

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/manager"
)

// The unit systemd runs the daemon under is written by a shell script, and the relationship a drain
// depends on lives in that script rather than in Go: the stop deadline must outlast the drain window
// the same installer hands the process. That is why a test in this package reads install.sh - the two
// numbers drift silently otherwise, and the drift was measured live on 2026-11-02 (tasks.md 6.9): the
// loaded unit was measured at TimeoutStopUSec=5min against a 4m0s window, a drain that spent its whole
// window held the stop job 264 s of those 300 s, and the process systemd SIGKILLed at the deadline was
// ripwire - not a run, and not a child the bridge had closed.

func installerSource(t *testing.T) []string {
	t.Helper()
	path := filepath.Join("..", "..", "install.sh")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the installer at %s: %v", path, err)
	}
	return strings.Split(string(src), "\n")
}

// declaredValue reads a value the installer declares at the top of the file, where the unit's deadline
// and the window it exports are calculated from the same names.
func declaredValue(t *testing.T, lines []string, name string) string {
	t.Helper()
	for _, line := range lines {
		if strings.HasPrefix(line, name+"=") {
			return strings.TrimPrefix(line, name+"=")
		}
	}
	t.Fatalf("%s is not declared in install.sh, so the stop deadline and the drain window are not one calculation", name)
	return ""
}

// unitBody returns the lines of the unit heredoc the installer writes, so a check cannot pass against a
// comment or against a declaration that never reaches the unit.
func unitBody(t *testing.T, lines []string) []string {
	t.Helper()
	start := -1
	for i, line := range lines {
		if strings.Contains(line, "<<EOF") {
			start = i
			break
		}
	}
	if start < 0 {
		t.Fatalf("install.sh no longer writes the unit through a heredoc this test can read")
	}
	body := []string{}
	for _, line := range lines[start+1:] {
		if strings.TrimSpace(line) == "EOF" {
			return body
		}
		body = append(body, line)
	}
	t.Fatalf("the unit heredoc has no closing EOF")
	return nil
}

// lookupLine finds a directive in the unit body, or refuses with the line it was looking for.
func lookupLine(t *testing.T, body []string, directive string) string {
	t.Helper()
	for _, line := range body {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, directive) {
			return trimmed
		}
	}
	t.Fatalf("the unit this installer writes has no %s line", directive)
	return ""
}

// TestTheInstallerDerivesTheStopDeadlineFromTheWindowItExports is 6.9's decision landed: the window a
// daemon drains under and the deadline it is SIGKILLed at are one calculation, made in the one place
// that writes both. A unit carrying its own literal deadline is the drift this task measured - it can be
// edited without touching the window, and the drain only finds out by being killed.
func TestTheInstallerDerivesTheStopDeadlineFromTheWindowItExports(t *testing.T) {
	lines := installerSource(t)

	windowRaw := declaredValue(t, lines, "DRAIN_WINDOW_SECONDS")
	marginRaw := declaredValue(t, lines, "DRAIN_STOP_MARGIN_SECONDS")
	windowSec, err := strconv.Atoi(windowRaw)
	if err != nil {
		t.Fatalf("DRAIN_WINDOW_SECONDS = %q is not a number of seconds", windowRaw)
	}
	marginSec, err := strconv.Atoi(marginRaw)
	if err != nil {
		t.Fatalf("DRAIN_STOP_MARGIN_SECONDS = %q is not a number of seconds", marginRaw)
	}

	// The deadline is calculated out of the two declared numbers, not written as a third number.
	if got := declaredValue(t, lines, "DRAIN_STOP_TIMEOUT_SEC"); got != "$((DRAIN_WINDOW_SECONDS + DRAIN_STOP_MARGIN_SECONDS))" {
		t.Fatalf("DRAIN_STOP_TIMEOUT_SEC is %q, want the window plus the margin it was declared from", got)
	}

	body := unitBody(t, lines)

	stop := lookupLine(t, body, "TimeoutStopSec=")
	if stop != "TimeoutStopSec="+DOLLAR+"{DRAIN_STOP_TIMEOUT_SEC}" {
		t.Fatalf("the unit writes %q: the stop deadline must be the number derived from the drain window this installer exports", stop)
	}
	seen := 0
	for _, line := range body {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "TimeoutStopSec=") {
			seen++
		}
	}
	if seen != 1 {
		t.Fatalf("the unit declares %d TimeoutStopSec lines: one number becomes two, which is how the drain gets killed mid-wait", seen)
	}

	// The window reaches the daemon under exactly the name the root reads it under. A renamed environment
	// variable is a window nobody reads: the centre falls back to its own default while the unit keeps a
	// deadline calculated from a different number.
	want := "Environment=" + drainWindowEnvVar + "=" + DQUOTE + DOLLAR + "{DRAIN_WINDOW_SECONDS}" + DQUOTE
	if got := lookupLine(t, body, "Environment="+drainWindowEnvVar); got != want {
		t.Fatalf("the unit exports the drain window as %q, want %q (the root reads %s)", got, want, drainWindowEnvVar)
	}

	window := time.Duration(windowSec) * time.Second
	deadline := time.Duration(windowSec+marginSec) * time.Second

	// A unit that exports less patience than the centre's own default is a trap: a drain whose window was
	// left unset resolves to that default, and the deadline arrives before the window ends.
	if window < manager.DefaultDrainTotal {
		t.Fatalf("the exported drain window is %v, shorter than the centre's default of %v: a drain left to the defaults outruns the unit that hosts it", window, manager.DefaultDrainTotal)
	}
	// The slack has to be real work, not a rounding margin. The measured case spent 264 s of a 300 s
	// deadline - 36 s left, and everything inside that slack was the bridge closing the sessions it owns
	// and delivering the line that told the chat its answer was cut short.
	if marginSec < 30 {
		t.Fatalf("the margin between the drain window and the stop deadline is %ds: closing the sessions the bridge owns and delivering the give-up line needs at least 30s", marginSec)
	}
	if deadline <= window {
		t.Fatalf("stop deadline %v does not outlast the drain window %v", deadline, window)
	}
	// A daemon that holds a restart past its window by more than a quarter of an hour is not operable:
	// the person who asked for the restart is the one waiting for it.
	if deadline > 15*time.Minute {
		t.Fatalf("the derived stop deadline is %v, too long to hold a restart the operator asked for", deadline)
	}

	// The kill procedure the whole order depends on: the main process is asked to drain, the rest of the
	// control group is SIGKILLed at the deadline. KillMode=control-group would signal the agent's own
	// processes too and cut the run before the drain could finish (systemd.kill(5), systemd.unit(5)).
	if got := lookupLine(t, body, "KillMode="); got != "KillMode=mixed" {
		t.Fatalf("the unit writes %q: a stop would signal the agent's processes instead of asking the bridge to drain", got)
	}
	if got := lookupLine(t, body, "KillSignal="); got != "KillSignal=SIGTERM" {
		t.Fatalf("the unit writes %q: the bridge would not be asked to drain", got)
	}

	t.Logf("drain window %v, stop deadline %v, slack %v, exported as %s", window, deadline, deadline-window, drainWindowEnvVar)
	t.Logf("one number declared in install.sh: %s seconds of window, %s seconds of slack", windowRaw, marginRaw)
}

const (
	DOLLAR = "$"
	DQUOTE = "\""
)
