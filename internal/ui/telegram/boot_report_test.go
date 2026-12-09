package telegram

import (
	"strings"
	"testing"
)

// The boot report the reader named (change the-boot-report-carries-service-version): it carries the
// service version, the working directory and the current project with its path - and nothing else.
// The old report carried the session count, a fixed state line, a hint, and a "Version:" line that
// was the Go toolchain's version (runtime.Version()), measured live in the journal on 2026-12-04:
// "🤖 pibot service online\nVersion: go1.22.2\nSessions: 0 active / 8 max...".

func TestTheBootReportCarriesTheVersionTheWorkingDirAndTheProject(t *testing.T) {
	got := serviceStatusText("1.3.0", "/srv/pibot", "/srv/projects/pibot")
	for _, want := range []string{"1.3.0", "/srv/pibot", "pibot (/srv/projects/pibot)"} {
		if !strings.Contains(got, want) {
			t.Fatalf("the boot report carries no %q: %q", want, got)
		}
	}
	for _, gone := range []string{"Sessions:", "State:", "Hint:", "go1.", "active"} {
		if strings.Contains(got, gone) {
			t.Fatalf("the boot report still carries %q, which the reader retired: %q", gone, got)
		}
	}
}

func TestABootWithNoStampSaysSoAndNamesNoToolchainVersion(t *testing.T) {
	got := serviceStatusText("dev", "/srv/pibot", "")
	if !strings.Contains(got, "unstamped") {
		t.Fatalf("a binary no build stamped does not say it carries no stamp: %q", got)
	}
	if strings.Contains(got, "go1.") {
		t.Fatalf("the toolchain's version stands in a report that names no stamp: %q", got)
	}
}

func TestAChatBoundToNoProjectIsToldNoneAndNoPathIsOffered(t *testing.T) {
	got := serviceStatusText("1.3.0", "/srv/pibot", "")
	if !strings.Contains(got, "Project: none") {
		t.Fatalf("a chat bound to no project is not told none: %q", got)
	}
}
