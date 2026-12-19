package app

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// TestTheCoreSpeaksOnlyGeneralizedEntities is the check rows 14.1-14.3 of layered-module-architecture ask
// for. The Master named both the constraint and the shape (2026-11-03 evening). The constraint: «we cannot
// build the architecture with a binding to telegram or with a binding to pi; everything is built on them now, but this
// can change at any moment». The shape: «we have a core of three elements: a generalized ui, a generalized
// agent and a manager; the manager talks only with the generalized entities; a concrete ui translates itself into the language of
// the generalized ui, and a concrete agent into the language of the generalized agent».
//
// So every package under internal/ belongs to one of four groups, and the table below is that claim made
// checkable: the core (generalized agent, generalized UI, the manager, the shared vocabulary it explains, and
// the plain formatting and settings it needs), the concrete agent side (pi and the pi adapter, whose whole job
// is translating pi into the generalized agent language), the concrete interface side (the transport client,
// the Telegram interface module and the bridge, whose job is translating Telegram into the generalized UI
// language), and the wiring, which is the only place allowed to name a concrete side at all.
//
// Two edges are refused. The core naming a concrete side: a manager or a generalized port that knows it is
// talking to pi or to Telegram has to be rewritten when either is replaced, which is what the Master said must
// stay possible at any moment. One concrete side reaching the other directly: when the interface side calls
// the agent side past the core, the translation each side owes the core is skipped, and the two implementations
// become load-bearing for each other. Both carry recorded debt only while a row of this change owns its removal,
// and a debt entry whose edge has gone away fails the test as loudly as an unrecorded edge - removed debt has to
// be taken out of the list, not admired from a distance.
func TestTheCoreSpeaksOnlyGeneralizedEntities(t *testing.T) {
	root := filepath.Join("..", "..")
	const module = "github.com/brom/pibot/"

	const core = "core"
	const agentSide = "concrete agent side"
	const uiSide = "concrete interface side"
	const centre = "the centre"
	const wiring = "the wiring"
	// The groups are the Master's three elements plus the wiring, and one grouping decided by measurement rather
	// than by hope: internal/pi is classified as the centre, not with the concrete agent side, because what it
	// holds is the orchestration (the chat-to-session registry, run state, the doors a reader is given) even though
	// the pi-specific translation lives in the same package today. Putting it on the concrete side would have let
	// that entanglement pass as design; row 14.5 is the split it owes.
	side := map[string]string{
		// The core: the generalized agent, the generalized UI, the manager, and the vocabulary they explain.
		"internal/agent":    core,
		"internal/ui":       core,
		"internal/manager":  core,
		"internal/contract": core,
		"internal/config":   core,
		// The build stamp of the-boot-report-carries-service-version: a leaf like internal/config -
		// the version the binary was built from, named by the report and stamped by the build sites.
		"internal/build": core,
		// The mermaid renderer of the diagram change: a leaf that turns a flowchart the agent wrote into
		// box-drawing art. It belongs with the core because it names no layer and reaches no concrete side -
		// replacing Telegram or pi would not touch it - even though the interface side is the one that reaches
		// for it to draw a fence.
		"internal/mermaid": core,
		// The planning reader of 7.1: a leaf that reads a project's OpenSpec files. It belongs with the core
		// because the figures it answers belong to no side - the centre reads it through a port, the interface
		// side renders what the centre answers, and the reader's own status line is drawn from both.
		"internal/openspec": core,
		// The centre: orchestration. It may use the core; it may not reach into an implementation.
		// The concrete agent side: translates pi into the generalized agent language.
		"internal/agent/pi": agentSide,
		// The concrete interface side: translates Telegram into the generalized UI language. Since 16.14
		// (Decision 18) it is one package: the transport shapes, the screens and the update loop that used
		// to be the bridge.
		"internal/telegram":    uiSide,
		"internal/ui/telegram": uiSide,
		// The wiring: the only group that may name a concrete side at all.
		"internal/app": wiring,
	}
	debt := map[string]string{
		// Row 14.3 of layered-module-architecture: the bridge reaches the concrete agent side directly today, on
		// twelve engine symbols (pi.AgentCommand, pi.SessionEntry, pi.ImageContent, pi.DetailLevel, pi.DetailSummary,
		// pi.DetailFull, manager.VerbositySettings, pi.UsageReader, pi.Trace, manager.StatuslineSettings, pi.SessionNamer,
		// pi.SessionCatalogReader). The capability each one stands for has to exist in the core - a generalized agent
		// the bridge can ask - before the import can go, and that is the row 14.3 work, not a rename.
		// "internal/pi|internal/agent/pi" left this table with row 16.5 of layered-module-architecture on
		// 2026-11-15: the centre speaks the generalized agent's ports and the composition root hands it the
		// bundle that raises one, so the edge row 14.5 recorded as debt is paid and removed debt has to be
		// taken out. Row 14.5 itself closes when the pi-specific translation leaves the package too.
	}

	reported := map[string]bool{}
	edges := map[string]bool{}
	walkErr := filepath.WalkDir(filepath.Join(root, "internal"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		if len(parts) < 2 {
			return nil
		}
		from := strings.Join(parts[:len(parts)-1], "/")
		parsed, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if parseErr != nil {
			return parseErr
		}
		for _, imp := range parsed.Imports {
			importPath := strings.Trim(imp.Path.Value, "\"")
			if !strings.HasPrefix(importPath, module) {
				continue
			}
			to := strings.TrimPrefix(importPath, module)
			if to == from {
				continue
			}
			fromSide, known := side[from]
			if !known {
				if !reported[from] {
					reported[from] = true
					t.Errorf("%s is imported by nobody of the classified groups: a new package has to be placed in the core, one concrete side, or the wiring before it can carry imports", from)
				}
				continue
			}
			toSide, known := side[to]
			if !known {
				if !reported[to] {
					reported[to] = true
					t.Errorf("%s names %s, which no group of this table holds: a new package has to be classified before the tree can be checked", from, to)
				}
				continue
			}
			key := from + "|" + to
			edges[key] = true
			if fromSide == wiring {
				continue
			}
			why := ""
			if fromSide == core && (toSide == agentSide || toSide == uiSide || toSide == centre) {
				why = "the core names a concrete side: a generalized agent, a generalized UI or the manager that knows which implementation it holds has to be rewritten the moment that implementation is replaced"
			}
			if fromSide == centre && (toSide == agentSide || toSide == uiSide) {
				why = "the centre reaches into an implementation instead of asking the generalized agent or the generalized UI: the split the Master named is what this edge exists to keep open"
			}
			if (fromSide == uiSide && toSide == agentSide) || (fromSide == agentSide && toSide == uiSide) {
				why = "one concrete side reaches the other past the core: the translation each side owes the generalized vocabulary is skipped, and the two implementations become load-bearing for each other"
			}
			if why == "" || debt[key] != "" {
				continue
			}
			if !reported[key] {
				reported[key] = true
				t.Errorf("%s (%s) imports %s (%s): %s", from, fromSide, to, toSide, why)
			}
		}
		return nil
	})
	if walkErr != nil {
		t.Fatalf("walking internal/: %v", walkErr)
	}
	for key, note := range debt {
		if !edges[key] {
			t.Errorf("the debt entry %q (%s) no longer names a real import edge: removed debt has to be taken out of the list rather than admired", key, note)
		}
	}
}
