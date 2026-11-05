package tune

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// The engine package identity. Two numbers exist for one thing on this machine, and they disagree
// (measured 2026-11-05: the installed package says 0.5.17, the settings install record says 0.5.16).
// The tuner keeps both, names both sources, and keys its result sets on the installed number - the
// one the code that actually runs carries.

const enginePackage = "pi-blackhole"
const engineSourceName = "npm:pi-blackhole"

// changelogKey builds the settings record key the live file uses. Measured 13:01 UTC on
// ~/.pi/agent/settings.json: the record lives in extensionChangelogVersions under a key that is
// itself a JSON object written as a string, {"source":"npm:pi-blackhole","scope":"user"}. The shape
// comes from the file, not from a guess about what a package key looks like.
func changelogKey(source string) string {
	return fmt.Sprintf(`{"source":%q,"scope":"user"}`, source)
}

type EngineVersions struct {
	Installed     string
	InstalledFrom string
	Declared      string
	DeclaredFrom  string
}

// ReadEngineVersions reads both numbers for one engine package: the version the installed package
// declares, and the version the settings install record declares. A missing installed package is a
// refusal named with the file the tuner could not read, because a result key built on a version that
// cannot be read would be a lie.
func ReadEngineVersions(agentHome string) (EngineVersions, error) {
	out := EngineVersions{}
	pkgPath := filepath.Join(agentHome, "npm", "node_modules", enginePackage, "package.json")
	data, err := os.ReadFile(pkgPath)
	if err != nil {
		return out, fmt.Errorf("cannot read the installed engine package at %s: %w", pkgPath, err)
	}
	var pkg struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return out, fmt.Errorf("cannot parse the installed engine package at %s: %w", pkgPath, err)
	}
	out.Installed = pkg.Version
	out.InstalledFrom = pkgPath
	if pkg.Name != "" && pkg.Name != enginePackage {
		return out, fmt.Errorf("%s declares the package name %q, which is not the engine package %q", pkgPath, pkg.Name, enginePackage)
	}
	setPath := filepath.Join(agentHome, "settings.json")
	out.DeclaredFrom = setPath + " extensionChangelogVersions"
	setRaw, err := os.ReadFile(setPath)
	if err != nil {
		return out, nil // no settings file today: the report says there is no install record
	}
	var settings struct {
		ExtensionChangelogVersions map[string]string `json:"extensionChangelogVersions"`
	}
	if err := json.Unmarshal(setRaw, &settings); err != nil {
		return out, fmt.Errorf("cannot parse %s: %w", setPath, err)
	}
	for key, version := range settings.ExtensionChangelogVersions {
		var record struct {
			Source string `json:"source"`
			Scope  string `json:"scope"`
		}
		if err := json.Unmarshal([]byte(key), &record); err != nil {
			continue // a key that is not the shaped record this reader is built for
		}
		if record.Source == engineSourceName {
			out.Declared = version
			break
		}
	}
	return out, nil
}

// Disagreement returns the finding a reader has to see, or an empty string when the two numbers match.
// A missing record is named as missing rather than treated as agreement with anything.
func (v EngineVersions) Disagreement() string {
	if v.Declared == "" {
		return fmt.Sprintf("no install record for %s in %s, so only the installed package version %s is known", engineSourceName, v.DeclaredFrom, v.Installed)
	}
	if v.Declared == v.Installed {
		return ""
	}
	return fmt.Sprintf("the installed engine package says %s in %s, and the settings install record says %s in %s; the result key uses the installed number and the disagreement is kept as a finding", v.Installed, v.InstalledFrom, v.Declared, v.DeclaredFrom)
}

// StaleKeyReason names why a stored result set may not be reused for this engine. Row 7.2 applies it.
func (v EngineVersions) StaleKeyReason(storedInstalled string) string {
	if storedInstalled == "" {
		return "the stored result set records no installed engine version"
	}
	if storedInstalled != v.Installed {
		return fmt.Sprintf("the stored result set was measured on engine %s and this engine is %s (%s)", storedInstalled, v.Installed, v.InstalledFrom)
	}
	return ""
}
