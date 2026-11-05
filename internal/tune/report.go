package tune

import (
	"strings"
)

// IdentityReport is the text the command prints for the identity half of a tuning run: the one home it
// read, the branch that resolved it, the input that produced that branch, and both engine version
// records with the file each one came from. It lives in the package rather than in the command entry
// so the rule a reader depends on - that a disagreement is printed as a disagreement - is testable.
func IdentityReport(home AgentHome, versions EngineVersions) string {
	lines := []string{
		"pi home: " + home.Dir,
		"  branch: " + home.Kind + ", from " + home.Source,
		"engine config: " + home.EngineConfigPath(),
		"engine package installed: " + versions.Installed + " (read from " + versions.InstalledFrom + ")",
	}
	if versions.Declared == "" {
		lines = append(lines, "engine package install record: none ("+versions.DeclaredFrom+")")
	} else {
		lines = append(lines, "engine package install record: "+versions.Declared+" (read from "+versions.DeclaredFrom+")")
	}
	if finding := versions.Disagreement(); finding != "" {
		lines = append(lines, "finding: "+finding)
	}
	return strings.Join(lines, "\n")
}
