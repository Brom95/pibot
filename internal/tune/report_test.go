package tune

import (
	"strings"
	"testing"
)

// Row 2.1 and row 2.2, the reader-facing half. The command has to name which home it resolved, which
// input produced it, and both version numbers with their source files. The text is built here rather
// than in the command entry so the rule is testable and the entry stays one call wide.

func TestIdentityReportNamesTheBranchAndItsInput(t *testing.T) {
	home := AgentHome{Dir: "/home/brom/.pibot/pi", Kind: KindPibotOwned, Source: "/home/brom/.pibot/pi"}
	ver := EngineVersions{
		Installed: "0.5.17", InstalledFrom: "/home/brom/.pibot/pi/npm/node_modules/pi-blackhole/package.json",
		Declared: "0.5.16", DeclaredFrom: "/home/brom/.pibot/pi/settings.json extensionChangelogVersions",
	}
	got := IdentityReport(home, ver)
	for _, want := range []string{
		"/home/brom/.pibot/pi", KindPibotOwned, "pibot-owned",
		"0.5.17", "0.5.16", "package.json", "extensionChangelogVersions",
		home.EngineConfigPath(),
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the report does not name %q:\n%s", want, got)
		}
	}
	if !strings.Contains(got, "branch") || !strings.Contains(got, "from") {
		t.Errorf("the report does not name the branch and the input it came from:\n%s", got)
	}
}

func TestIdentityReportCarriesTheFindingAndNamesTheMissingRecord(t *testing.T) {
	home := AgentHome{Dir: "/home/brom/.pi/agent", Kind: KindDefault, Source: "HOME"}
	finding := IdentityReport(home, EngineVersions{
		Installed: "0.5.17", InstalledFrom: "/home/brom/.pi/agent/npm/node_modules/pi-blackhole/package.json",
		Declared: "0.5.16", DeclaredFrom: "/home/brom/.pi/agent/settings.json extensionChangelogVersions",
	})
	if !strings.Contains(finding, "installed engine package says 0.5.17") {
		t.Errorf("the disagreement finding is not carried:\n%s", finding)
	}
	noRecord := IdentityReport(home, EngineVersions{
		Installed: "0.5.17", InstalledFrom: "/home/brom/.pi/agent/npm/node_modules/pi-blackhole/package.json",
		DeclaredFrom: "/home/brom/.pi/agent/settings.json extensionChangelogVersions",
	})
	if !strings.Contains(noRecord, "no install record") {
		t.Errorf("a missing install record is not named:\n%s", noRecord)
	}
	if strings.Contains(noRecord, "installed engine package says") {
		t.Errorf("a missing record was reported as a version disagreement:\n%s", noRecord)
	}
}
