package main

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// This file is the dependency guard for the whole module: the arrow rules of design.md D1, checked
// against the imports the packages actually declare, in a normal _test.go file so `go test ./...`
// runs it and a boundary violation cannot be shipped by forgetting a separate command.
//
// Two sets of rules live here, and the difference between them is the point of the file. The final
// arrows are what the change is building towards. The transitional arrows are what the tree is today,
// each edge named with the reason it is allowed to exist and with the task that ends it. A guard that
// only encoded the final graph would have had to skip the half the tree still is; a guard that only
// encoded today's graph would accept anything. Both are asserted, and both fail on an import nobody
// signed for.

const modulePrefix = "github.com/brom/pibot/"

// finalArrows is the graph design.md D1 draws, enforced as a ceiling on the packages that already sit
// at their target: an import outside the row is a violation, and so is a row nobody has filled yet —
// the rows are ceilings today, and the tasks that have to fill them are recorded in the change.
var finalArrows = map[string][]string{
	"internal/contract":    nil,
	"internal/agent":       {"internal/contract"},
	"internal/agent/pi":    {"internal/agent", "internal/contract"},
	"internal/ui":          {"internal/contract"},
	"internal/ui/telegram": {"internal/ui", "internal/contract"},
	// The centre, created by 5.1. The row is the ceiling 8.1 asks the guard to assert — the centre may
	// reach the shared vocabulary, the agent port it drives and the presentation port it answers to —
	// and it is a ceiling rather than a description: the package imports none of them yet, because only
	// the idle policy has arrived. The tasks that have to fill it are 5.1 to 5.5.
	"internal/manager": {"internal/agent", "internal/contract", "internal/ui"},
	// The config tuner and its command entry, signed by the change that builds them
	// (blackhole-config-tuner-measured-on-the-model 1.1). Both rows are ceilings: the tuner package is
	// allowed the configuration leaf and nothing else, and the command entry is allowed the tuner
	// package and nothing else. Neither may name an adapter, a centre or a transport, which is why the
	// tuner is a tool the daemon can be pointed at instead of a second centre inside it.
	"internal/tune":  {"internal/config"},
	"cmd/pibot-tune": {"internal/tune"},
}

// transitionalArrows is what the tree is allowed to import right now, package by package, with the
// reason written beside each edge rather than left implied. Anything not on this list is refused.
var transitionalArrows = map[string]transitionalRow{
	// The bridge. It may talk to the transport client and to the transitional harness, and to the
	// shared vocabulary; it may not name the agent adapter, which is the point of
	// TestOnlyTheCompositionRootNamesAConcreteAdapter. 5.x moves it to internal/manager and its row
	// shrinks to contract, agent and ui.
	"internal/bot": {
		imports: []string{"internal/agent", "internal/config", "internal/contract", "internal/format", "internal/manager", "internal/pi", "internal/telegram", "internal/ui/telegram"},
		because: "the bridge is still the transitional centre: it holds the Telegram transport, the harness seam, the draft/buffer formatting and the state file, all of which group 5 hands to the centre and group 6 to the transport. It points at the centre for the run-ledger facts and the resume rules: 5.1 moved the records and the ladder, while the document that holds them and the atomic write are still written here, so this edge exists until the ledger storage moves too. And since 6.2 it points at the abstraction: the resume orchestration lives in the centre, which drives the adapter's capability through agent.Resumer, and the bridge discovers that capability instead of declaring a seam of its own (pi.Resumer and pi.RestartNotice were deleted in the same step). The edge is the one the final row already allows; 9.1 deletes this package and the edge with it",
	},
	// The transitional harness seam. It names the concrete agent adapter because it *is* today's
	// wiring point for it, which is the one exception 8.3 needs and which is therefore declared,
	// bounded and re-checked below. 9.3 deletes this package.
	"internal/pi": {
		imports: []string{"internal/agent", "internal/agent/pi", "internal/contract", "internal/format", "internal/manager"},
		because: "the harness seam is the package that talks to the concrete agent client today; it is dissolved by 9.3, and the composition root takes the wiring then. It also asks the centre for the idle  It now also asks the shared formatting leaf for the one truncation utility: 9.1 removed the seam's own truncate40 and its own truncateRunes, which were two spellings of the same shortening with two different budgets.window it applies: 5.1 moved the rule, and the loop that runs the timer is still here, so the seam points at the centre until the loop moves too",
	},
	"internal/config": {
		imports: nil,
		because: "configuration is a leaf: it reads a settings file and knows nothing about the layers",
	},
	"internal/telegram": {
		imports: nil,
		because: "the transport client is a leaf: it speaks Telegram's HTTP shapes and nothing else",
	},
	"internal/format": {
		imports: nil,
		because: "the inherited formatting helpers are transitional and dissolved by 9.3",
	},
	// The launcher. Since 7.2 it is configuration plus one call into the composition root, and it names
	// no adapter, no bridge, no centre and no transport: a launcher that decided these things would be a
	// second root.
	"": {
		imports: []string{"internal/app", "internal/config"},
		because: "7.2 reduced the launcher to configuration plus one call; the decisions it used to make live in internal/app",
	},
	// The composition root, created by 7.1. It owns the decisions no layer may make about itself: whether
	// this process can be brought back up on a rebuilt binary at all, the window a drain is given, the
	// signal handling, and the unit-escape mechanism that can rebuild the service — which lives here and
	// nowhere else, and reaches the bridge only as agent.RestartDoor.
	"internal/app": {
		imports: []string{"internal/agent", "internal/agent/pi", "internal/bot", "internal/config", "internal/contract", "internal/manager"},
		because: "the composition root wires what it is given; 5.5 and 9.3 give it the adapters and the centre to wire, and this row shrinks to the abstractions it wires them through. 14.5 opened the first half of that: the root names internal/agent/pi because it is the place that builds the concrete agent side and hands the centre its reading of the agent session records - the shape 14.1 says the wiring holds. The bridge still names the agent adapter for the client half, which 14.5 has not moved",
	},
}

type transitionalRow struct {
	imports []string
	because string
}

// rulesFor picks the table a package is governed by. A package already at its target position is
// governed by the final arrows; everything else by the transitional table, with its reason attached.
func rulesFor(pkg string) (allowed []string, kind string, ok bool) {
	if final, isFinal := finalArrows[pkg]; isFinal {
		return final, "final", true
	}
	if row, isTransitional := transitionalArrows[pkg]; isTransitional {
		return row.imports, "transitional", true
	}
	return nil, "", false
}

// concreteAdapters are the packages that implement an abstraction and may therefore be named only by
// the composition root (plus the exception table below, which is audited).
var concreteAdapters = []string{"internal/agent/pi", "internal/ui/telegram"}

// compositionRoots are the packages this guard treats as the root: internal/app is the one 7.1 created
// and 7.2 left the launcher above it, and the launcher keeps its own row only because it imports the
// root and configuration. Both are audited here rather than assumed: a package added to this map without
// owning the decisions the root owns is the second root the rule exists to prevent.
var compositionRoots = map[string]string{
	"":             "the launcher: configuration plus one call (7.2), which names no adapter today",
	"internal/app": "the composition root (7.1): configuration, drain window, restartability, signals",
}

// adapterExceptions are the non-root packages that may still name a concrete adapter, each with the
// reason and the task that ends it. The guard refuses an exception that is no longer exercised, so an
// exemption cannot outlive the edge it excuses.
var adapterExceptions = map[string]string{
	"internal/pi": "the harness seam wires the agent client today; 9.3 dissolves it",
	// The bridge composes the interface adapter directly, because 4.3 moved the Telegram wire shape
	// there and the bridge is the only thing that shows a keyboard until 5.1 creates internal/manager.
	// 5.5 moves this wiring to the composition root and 9.3 dissolves the bridge; until then the
	// exemption is declared here rather than smuggled into the arrow table.
	"internal/bot": "the transitional centre renders the keyboards the reader presses today; 5.1 moves the centre and 5.5 moves this wiring to the composition root",
}

// TestPackageDependencyArrows asserts the arrow rules for every package in the module.
func TestPackageDependencyArrows(t *testing.T) {
	pkgs, err := modulePackages()
	if err != nil {
		t.Fatalf("cannot read the module's packages: %v", err)
	}
	if len(pkgs) == 0 {
		t.Fatal("the guard found no packages to check")
	}
	var checked int
	for _, pkg := range pkgs {
		allowed, kind, ok := rulesFor(pkg.rel)
		if !ok {
			t.Fatalf("package %q is in neither the final table nor the transitional table — a new package has to be signed for before it can import anything", pkg.rel)
		}
		for _, imp := range pkg.internalImports() {
			if !contains(allowed, imp) {
				if pkg.rel == "internal/pi" && imp == "internal/agent/pi" {
					continue // the declared exception, audited below
				}
				t.Errorf("%s imports %s, which %s rules do not allow\n  %s rules allow: %s\n  the package declares imports: %s",
					pkg.rel, imp, kind, kind, strings.Join(allowed, ", "), strings.Join(pkg.internalImports(), ", "))
			}
		}
		checked++
	}
	if checked != len(pkgs) {
		t.Fatalf("the guard checked %d of %d packages", checked, len(pkgs))
	}
}

// TestTransitionalEdgesAreStillTheOnesSignedFor keeps the transitional table honest in both
// directions: an edge that exists without being signed for fails TestPackageDependencyArrows, and an
// edge signed for that no longer exists fails here, because a table of stale exemptions reads like
// progress while it is just an uncleaned allowance.
func TestTransitionalEdgesAreStillTheOnesSignedFor(t *testing.T) {
	pkgs, err := modulePackages()
	if err != nil {
		t.Fatalf("cannot read the module's packages: %v", err)
	}
	seen := map[string][]string{}
	for _, pkg := range pkgs {
		seen[pkg.rel] = pkg.internalImports()
	}
	for pkg, row := range transitionalArrows {
		if len(row.imports) == 0 {
			continue
		}
		if row.because == "" {
			t.Errorf("%s has transitional imports with no reason recorded", pkg)
		}
		for _, signed := range row.imports {
			if !contains(seen[pkg], signed) {
				t.Errorf("%s signed an import of %s that the package no longer declares — remove it from the table, and the row it excuses from: %s",
					pkg, signed, row.because)
			}
		}
	}
	for pkg, reason := range adapterExceptions {
		found := false
		for _, adapter := range concreteAdapters {
			if contains(seen[pkg], adapter) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s is exempted from the adapter rule (%s) but names no concrete adapter any more — remove the exemption", pkg, reason)
		}
	}
}

// TestOnlyTheCompositionRootNamesAConcreteAdapter is 8.3. A package that names an adapter is a package
// that cannot swap the agent out, which is the whole point of the change, so only the composition root
// may do it — with the exemptions above declared, bounded and audited.
func TestOnlyTheCompositionRootNamesAConcreteAdapter(t *testing.T) {
	pkgs, err := modulePackages()
	if err != nil {
		t.Fatalf("cannot read the module's packages: %v", err)
	}
	var offenders []string
	for _, pkg := range pkgs {
		if _, isRoot := compositionRoots[pkg.rel]; isRoot {
			continue // the root may name an adapter, and says which root it is
		}
		for _, adapter := range concreteAdapters {
			if pkg.rel == adapter {
				continue // a package names itself
			}
			if contains(pkg.internalImports(), adapter) {
				if _, exempt := adapterExceptions[pkg.rel]; exempt {
					continue
				}
				offenders = append(offenders, pkg.rel+" names "+adapter)
			}
		}
	}
	if len(offenders) > 0 {
		sort.Strings(offenders)
		t.Fatalf("%d package(s) name a concrete adapter outside the composition root:\n%s\nThe composition root wires adapters; every other package asks an abstraction.",
			len(offenders), strings.Join(offenders, "\n"))
	}
}

// TestDependencyGuardRejectsAViolatingImport proves the guard has teeth, structurally, without leaving
// a scratch file in the tree while a suite runs. The violations are the two the task names: a violating
// import added to the centre, and one added across adapters.
func TestDependencyGuardRejectsAViolatingImport(t *testing.T) {
	cases := []struct {
		name     string
		pkg      string
		imports  []string
		ruleName string
	}{
		{"centre naming the agent adapter", "internal/bot", []string{"internal/agent/pi"}, "TestPackageDependencyArrows"},
		{"centre naming a foreign transport from the abstraction side", "internal/agent", []string{"internal/telegram"}, "TestPackageDependencyArrows"},
		{"adapter importing across the boundary", "internal/agent/pi", []string{"internal/ui/telegram"}, "TestPackageDependencyArrows"},
		{"transport importing the centre", "internal/telegram", []string{"internal/bot"}, "TestPackageDependencyArrows"},
		{"tuner package naming the harness seam", "internal/tune", []string{"internal/pi"}, "TestPackageDependencyArrows"},
		{"tuner package naming the bridge", "internal/tune", []string{"internal/bot"}, "TestPackageDependencyArrows"},
		{"command entry naming the harness seam", "cmd/pibot-tune", []string{"internal/pi"}, "TestPackageDependencyArrows"},
	}
	for _, tc := range cases {
		allowed, _, ok := rulesFor(tc.pkg)
		if !ok {
			t.Fatalf("%s: %s is in neither table", tc.name, tc.pkg)
		}
		for _, imp := range tc.imports {
			if contains(allowed, imp) {
				t.Errorf("%s: %s allows %s, so this case tests nothing — pick an import the rules actually refuse", tc.name, tc.pkg, imp)
			}
			if tc.pkg == "internal/pi" && imp == "internal/agent/pi" {
				t.Errorf("%s: that import is the declared exception, not a violation", tc.name)
			}
		}
		// Same shape as the guard itself: an import outside the row is reported, not tolerated.
		if !rejectsImport(allowed, tc.pkg, tc.imports) {
			t.Errorf("%s: %s does not report %v as a violation, so %s cannot catch it", tc.name, tc.pkg, tc.imports, tc.ruleName)
		}
	}
	// And the file-level path, end to end: a file that declares a forbidden import is refused by the
	// same reader the guard uses, in a temporary directory that is gone when the test returns.
	dir := t.TempDir()
	body := "package bot\n\nimport (\n\t\"github.com/brom/pibot/internal/agent/pi\"\n)\n\nvar _ = pi.Harness(nil)\n"
	if err := os.WriteFile(filepath.Join(dir, "temp_violation.go"), []byte(body), 0o644); err != nil {
		t.Fatalf("cannot write the temporary violating file: %v", err)
	}
	imports, err := fileImports(filepath.Join(dir, "temp_violation.go"))
	if err != nil {
		t.Fatalf("cannot read imports from the temporary file: %v", err)
	}
	violating := make([]string, 0, len(imports))
	for _, imp := range imports {
		violating = append(violating, strings.TrimPrefix(imp, modulePrefix))
	}
	if !contains(violating, "internal/agent/pi") {
		t.Fatalf("the import reader did not find the violating import: %v", imports)
	}
	if rejectsImport(transitionalArrows["internal/bot"].imports, "internal/bot", violating) {
		return
	}
	t.Fatal("a file importing internal/agent/pi from the centre was not refused by the guard's own reader")
}

// TestCommandEntryIsInsideTheGuard proves the widened walker actually reads the command entry, so a
// second main() cannot sit outside the tables the rest of the module is checked against.
func TestCommandEntryIsInsideTheGuard(t *testing.T) {
	pkgs, err := modulePackages()
	if err != nil {
		t.Fatalf("cannot read the module's packages: %v", err)
	}
	found := false
	for _, pkg := range pkgs {
		if pkg.rel == "cmd/pibot-tune" {
			found = true
			if !contains(pkg.internalImports(), "internal/tune") {
				t.Errorf("cmd/pibot-tune does not import internal/tune: %v", pkg.internalImports())
			}
		}
	}
	if !found {
		t.Fatal("the guard walker does not read cmd/, so a command entry there would be unchecked")
	}
	allowed, kind, ok := rulesFor("cmd/pibot-tune")
	if !ok {
		t.Fatal("cmd/pibot-tune is in neither table")
	}
	if kind != "final" {
		t.Errorf("the command entry is signed as %s, and its row should be a ceiling", kind)
	}
	if !rejectsImport(allowed, "cmd/pibot-tune", []string{"internal/pi"}) {
		t.Errorf("the command entry may import %v, which is wider than one call into the tuner", allowed)
	}
}

// rejectsImport is the rule TestPackageDependencyArrows applies, factored out so the teeth can be
// proven against imports that do not exist in the tree yet.
func rejectsImport(allowed []string, pkg string, imports []string) bool {
	for _, imp := range imports {
		if !contains(allowed, imp) {
			if pkg == "internal/pi" && imp == "internal/agent/pi" {
				continue
			}
			return true
		}
	}
	return false
}

type packageInfo struct {
	rel     string
	imports []string
}

// internalImports are the in-module packages this package's production files import.
func (p packageInfo) internalImports() []string {
	out := make([]string, 0, len(p.imports))
	for _, imp := range p.imports {
		if !strings.HasPrefix(imp, modulePrefix) {
			continue
		}
		out = append(out, strings.TrimPrefix(imp, modulePrefix))
	}
	sort.Strings(out)
	return out
}

// modulePackages reads every package directory in the module and the imports of its non-test files.
// Test files are excluded because they are where a package is allowed to reach further than the
// package itself does — an adapter's own tests may build the adapter.
func modulePackages() ([]packageInfo, error) {
	var out []packageInfo
	// The module root is read as the root package only; internal and cmd are walked recursively, each
	// skipped when the module has no such directory. Walking "." itself would make every directory in
	// the tree a package, which is not what the tables name.
	dirs := []string{"."}
	for _, root := range []string{"internal", "cmd"} {
		if _, statErr := os.Stat(root); statErr != nil {
			continue // a module without a cmd directory is not a guard failure: that root has no packages to check
		}
		if err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				dirs = append(dirs, path)
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		var imports []string
		seen := map[string]bool{}
		var hasGoFile bool
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
				continue
			}
			hasGoFile = true
			fileImports, err := fileImports(filepath.Join(dir, entry.Name()))
			if err != nil {
				return nil, err
			}
			for _, imp := range fileImports {
				if !strings.HasPrefix(imp, modulePrefix) || seen[imp] {
					continue
				}
				seen[imp] = true
				imports = append(imports, imp)
			}
		}
		if !hasGoFile {
			continue
		}
		out = append(out, packageInfo{rel: normalizeRel(dir), imports: imports})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].rel < out[j].rel })
	return out, nil
}

func fileImports(path string) ([]string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, imp := range file.Imports {
		value, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}

// normalizeRel names the module root the way the tables name it: an empty string, so the composition
// root is a row like any other package and not a special case that the lookup misses.
func normalizeRel(dir string) string {
	clean := filepath.Clean(dir)
	if clean == "." {
		return ""
	}
	return clean
}

func contains(hay []string, needle string) bool {
	for _, s := range hay {
		if s == needle {
			return true
		}
	}
	return false
}
