package pi

import (
	"log"
	"os/exec"
	"strings"
)

// The harnesses this bridge can run under, as data: one entry per harness, and adding the next one
// is adding one entry here and nothing else - the resolution, the refusal and the detection below
// all read this table (the reader's word of 2026-12-06: the manager may know that under it there is
// pi or omp, and the layered architecture keeps the next harness a one-line addition).
type harnessSpec struct {
	// name is the word the reader writes in the settings - harness, PIBOT_HARNESS, the menu row.
	name string
	// cliName is the command the operating system resolves on the process's search path.
	cliName string
}

var knownHarnesses = []harnessSpec{
	{name: "pi", cliName: "pi"},
	{name: "omp", cliName: "omp"}, // oh-my-pi, a fork of pi whose binary speaks the same RPC protocol
}

// ResolveAgentCLI answers which CLI command name the daemon starts for the reader's harness
// selection and the configured CLI path, in this order:
//
//   - a configured CLI path that is not any harness's own command name is the operator's explicit
//     choice and outranks the selection;
//   - otherwise a selection this bridge knows names the CLI;
//   - otherwise a configured path that is a harness's own command name stands as the recorded
//     choice (a runtime file whose piCliPath names omp with no harness field says omp);
//   - otherwise the default harness answers, and an unknown selection is named in the journal on
//     the way, the way an unusable recorded path is.
func ResolveAgentCLI(harness, cliPath string) string {
	configured := strings.TrimSpace(cliPath)
	selection := strings.TrimSpace(harness)
	if configured != "" && !isHarnessCLIName(configured) {
		if selection != "" && !isKnownHarness(selection) {
			log.Printf("pibot: the configured harness %q is not one this bridge knows; the CLI %q is started instead", selection, configured)
		}
		return configured
	}
	if selection != "" {
		if isKnownHarness(selection) {
			return harnessCLIName(selection)
		}
		if configured != "" {
			log.Printf("pibot: the configured harness %q is not one this bridge knows; the CLI %q is started instead", selection, configured)
			return configured
		}
		log.Printf("pibot: the configured harness %q is not one this bridge knows; the %q harness is started instead", selection, DefaultCLIName)
	}
	if configured != "" {
		return configured
	}
	return DefaultCLIName
}

// InstalledHarnesses answers the harnesses this machine has, in the table's own order: a harness
// whose CLI the search path resolves is one the settings side may offer.
func InstalledHarnesses() []string {
	var out []string
	for _, h := range knownHarnesses {
		if _, err := exec.LookPath(h.cliName); err == nil {
			out = append(out, h.name)
		}
	}
	return out
}

func isKnownHarness(name string) bool {
	for _, h := range knownHarnesses {
		if h.name == name {
			return true
		}
	}
	return false
}

// isHarnessCLIName says whether a configured CLI path is the command name a harness starts by
// default - the spelling a deployment's own default leaves behind, carrying no explicit choice.
func isHarnessCLIName(name string) bool {
	for _, h := range knownHarnesses {
		if h.cliName == name {
			return true
		}
	}
	return false
}

// harnessCLIName is the CLI command name a harness selection starts: the entry's own for a known
// harness, and the default harness's for an unknown or unstated one.
func harnessCLIName(harness string) string {
	for _, h := range knownHarnesses {
		if h.name == harness {
			return h.cliName
		}
	}
	return DefaultCLIName
}
