package app

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTheCoreSpeaksOnlyGeneralizedEntities is the check rows 14.1-14.3 of layered-module-architecture ask
// for. The Master named both the constraint and the shape (2026-11-03 evening). The constraint: «мы не можем
// строить архитектуру ни с привязкой к телеграму, ни с привязкой к pi. сейчас все построенно на них, но это
// может быть изменено в любой момент». The shape: «у нас есть ядро из трех элементов, обобщенный ui, обобщенный
// агент и менеджер. менеджер общается только с обобщенными сущностями. конкретный ui перекладывает себя на язык
// обобщенного ui, а конкретный агент на язык обобщенного агента».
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
	// The fifth group, added by blackhole-config-tuner-measured-on-the-model 1.1 for the reason the
	// first landing of the tuner made measurable: a package that measures the machine and is never part
	// of the running process is neither core, nor a concrete side, nor the centre, nor wiring. Putting it
	// in the core would claim it is part of the generalized vocabulary, which it is not. Leaving it out of
	// the table made the guard refuse the tree outright (measured 13:22:05 UTC: "internal/tune is imported
	// by nobody of the classified groups"). A tool may read the core and nothing else, and no group of the
	// running process may import a tool.
	const tool = "a tool"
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
		"internal/format":   core,
		"internal/config":   core,
		// The centre: orchestration. It may use the core; it may not reach into an implementation.
		"internal/pi": centre,
		// The concrete agent side: translates pi into the generalized agent language.
		"internal/agent/pi": agentSide,
		// The concrete interface side: translates Telegram into the generalized UI language.
		"internal/telegram":    uiSide,
		"internal/ui/telegram": uiSide,
		"internal/bot":         uiSide,
		// The wiring: the only group that may name a concrete side at all.
		"internal/app": wiring,
		// The tuner package and its command entry, classified as the tool group. The command entry is named
		// here as well as in the arrow guard because this check is the one that classifies what a package IS,
		// and a second main() in cmd/ has to carry a group like every other package.
		"internal/tune":  tool,
		"cmd/pibot-tune": tool,
	}
	debt := map[string]string{
		// Row 14.3 of layered-module-architecture: the bridge reaches the concrete agent side directly today, on
		// twelve engine symbols (pi.AgentCommand, pi.SessionEntry, pi.ImageContent, pi.DetailLevel, pi.DetailSummary,
		// pi.DetailFull, pi.VerbositySettings, pi.UsageReader, pi.Trace, pi.StatuslineSettings, pi.SessionNamer,
		// pi.SessionCatalogReader). The capability each one stands for has to exist in the core - a generalized agent
		// the bridge can ask - before the import can go, and that is the row 14.3 work, not a rename.
		"internal/pi|internal/agent/pi": "row 14.5: the centre reaches the concrete agent side directly, because the orchestration and the pi-specific translation share the package internal/pi today",
	}

	reported := map[string]bool{}
	edges := map[string]bool{}
	visit := func(path string, entry fs.DirEntry, err error) error {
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
			if fromSide == tool && (toSide == agentSide || toSide == uiSide || toSide == centre) {
				why = "a tool reaches an implementation or the centre: the tuner measures the machine from outside the running process, and an edge into a layer would make it part of that process"
			}
			if fromSide != tool && toSide == tool {
				why = "a package of the running process imports an offline tool: the tool is pointed at the machine and never runs inside the daemon, so no layer may depend on it"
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
	}
	// Both layer roots are read: internal/ holds the groups the Master named, and cmd/ holds the
	// command entries that must carry a group too rather than sit outside the check.
	var walkErr error
	for _, groupRoot := range []string{"internal", "cmd"} {
		groupPath := filepath.Join(root, groupRoot)
		if _, statErr := os.Stat(groupPath); statErr != nil {
			continue // a module with no cmd directory has no command entry to classify
		}
		if walkErr = filepath.WalkDir(groupPath, visit); walkErr != nil {
			break
		}
	}
	if walkErr != nil {
		t.Fatalf("walking internal/ and cmd/: %v", walkErr)
	}
	for key, note := range debt {
		if !edges[key] {
			t.Errorf("the debt entry %q (%s) no longer names a real import edge: removed debt has to be taken out of the list rather than admired", key, note)
		}
	}
}
