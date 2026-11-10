package pi

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

// The agent program is named, not located. The product's default is the command name below, and the
// operating system is the one resolver - a path compiled into the binary would answer the question
// "which pi runs" twice, once at build time and once at exec time, and only one of the two can be
// right on a machine the author has never seen.
const DefaultCLIName = "pi"

// ResolveCLI answers, for reporting only, which executable the configured agent CLI names. It changes
// nothing about how the process is started: the adapter still hands the configured value to exec and
// lets the environment resolve a bare name exactly as it always did.
//
// An empty value means nothing was configured, and the adapter's own protocol default is used - the
// same word internal/config carries as its deployment default.
func ResolveCLI(cliPath string) (string, error) {
	name := strings.TrimSpace(cliPath)
	if name == "" {
		name = DefaultCLIName
	}
	resolved, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("the agent CLI %q was not found: %w", name, err)
	}
	return resolved, nil
}

// LogResolvedCLI writes the one journal line that says which executable the runs of this process belong
// to, and returns the resolved path (empty when the search found nothing).
//
// The line exists because a bare command name is untraceable after the fact: two installs on one machine
// resolve differently through a symlink and a PATH, and a reader diagnosing a run months later cannot
// tell them apart without this. When nothing resolves, the line names the search path it looked through,
// because «command not found» without a PATH is a fact the reader cannot act on - a service unit inherits
// a PATH nobody typed, and that is the usual reason for the failure.
//
// A failure is reported and the bridge still comes up: the drain, the restart path and the question
// controls have work to do even when the agent cannot start, and the per-run answer names the same
// failure to the chat.
func LogResolvedCLI(cliPath string) string {
	name := strings.TrimSpace(cliPath)
	if name == "" {
		name = DefaultCLIName
	}
	resolved, err := ResolveCLI(cliPath)
	if err != nil {
		log.Printf("pibot: the agent CLI %q resolves to nothing on this process's search path; agent runs will fail until it does: %v (PATH=%s)",
			name, err, os.Getenv("PATH"))
		return ""
	}
	log.Printf("pibot: the agent CLI %q resolves to %s", name, resolved)
	return resolved
}
