package manager

// settings_ask_seam_test.go guards row 1.6 of
// openspec/changes/the-bridge-asks-the-centre-where-it-asks-the-orchestration: how a conversation's run is
// delivered, what its session has spent, the notice that a daemon restart cut its run, and which projects the
// agent side knows are asked of the centre, and the bridge holds no door onto those answers of its own.
//
// The guard is written against the bridge's own sources rather than against a fixture, because the fact it
// guards is a call site: a bridge that reaches back to a port for one of these answers is the failure.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// seamSettingsAsks names each answer row 1.6 moved onto the centre, in the words the bridge asks it with.
var seamSettingsAsks = map[string]string{
	"DeliveryCadence":    "how this conversation's run is delivered: each block, or gathered into windows",
	"SetDeliveryCadence": "the cadence the reader tapped",
	"SessionUsage":       "how much of the model's window the conversation's session has filled",
	"SessionTokenUse":    "how many tokens the conversation's session has spent",
	"NoteCutRun":         "the notice that a daemon restart cut this conversation's run",
	"ProjectList":        "the projects the agent side knows",
	"MergedProjectList":  "the projects the agent's own store holds plus the ones this conversation is bound to",
}

// retiredSettingsAsks names the spellings the bridge must stop asking, because the answer they reach is the
// centre's: a bridge that keeps asking them keeps a second door onto one fact.
var retiredSettingsAsks = []string{
	"CadenceMode",
	"SetCadenceMode",
	"SessionContextUsage",
	"SessionTokenStats",
}

func TestTheSettingsAndRegistryAsksAreAskedOfTheCentre(t *testing.T) {
	bridge, err := readBridgeSources()
	if err != nil {
		t.Fatalf("cannot read the bridge's own sources: %v", err)
	}
	for seamAsk, what := range seamSettingsAsks {
		if !strings.Contains(bridge, "."+seamAsk+"(") {
			t.Errorf("no bridge call site asks the centre for %s (%s): the seam ask %s is absent from internal/ui/telegram", seamAsk, what, seamAsk)
		}
	}
	for _, retired := range retiredSettingsAsks {
		if matched := regexp.MustCompile(`\.` + retired + `\(`).FindString(bridge); matched != "" {
			t.Errorf("the bridge still asks for %s through %s: row 1.6 moved that answer onto the centre, so the old door is a second way to one fact", retired, matched)
		}
	}
	// The centre answers them, and it answers them from the doors it already holds rather than from a copy of
	// the orchestration's state.
	centreSrc, err := os.ReadFile(filepath.Join("centre_settings.go"))
	if err != nil {
		t.Fatalf("the centre declares no answers for the settings and registry asks: %v", err)
	}
	for seamAsk := range seamSettingsAsks {
		if !strings.Contains(string(centreSrc), "func (c *Centre) "+seamAsk+"(") {
			t.Errorf("manager.Centre answers no %s: the ask the bridge makes has nothing behind it", seamAsk)
		}
	}
	// The port the bridge used to be handed for the session figures is gone: a capability nobody asks through
	// is not a boundary.
	ports, err := readPorts("ports.go")
	if err != nil {
		t.Fatalf("cannot read the ports this package declares: %v", err)
	}
	for port, members := range ports {
		for _, member := range members {
			for _, retired := range retiredSettingsAsks {
				if member == retired {
					t.Errorf("%s is still declared on the port %s after row 1.6 moved the ask onto the centre", member, port)
				}
			}
		}
	}
}
