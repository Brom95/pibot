package main

import (
	"fmt"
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
// finalRow is one row of the final graph: the packages a package may reach, and the reason each edge
// is allowed. 8.1 asks an edge to carry its reason; Decision 18 of layered-module-architecture asks the
// same of a final row, so the reasons are in the table rather than in a comment above it.
type finalRow struct {
	imports []string
	because string
}

var finalArrows = map[string]finalRow{
	"internal/contract": {nil, "the shared vocabulary is a leaf: it names no layer, so it reaches none"},
	"internal/agent":    {[]string{"internal/contract"}, "2.1: the generalized agent speaks only the shared vocabulary"},
	"internal/agent/pi": {[]string{"internal/agent", "internal/contract"}, "3.4: an adapter answers its own abstraction and speaks the shared vocabulary, and names no other side of the boundary"},
	"internal/ui":       {[]string{"internal/contract"}, "4.1: the presentation abstraction speaks only the shared vocabulary"},
	// The translator client of the-readers-side-of-the-bridge-speaks-his-language (2.1, 2.2): a leaf like
	// internal/config. It speaks the HTTP shape of one OpenAI-compatible completion endpoint and names no
	// layer - neither Telegram nor pi nor a model process - so either side could ask it and replacing the
	// service behind it touches no layer. The service itself is installed outside this tree, in its own repository.
	"internal/translate": {imports: nil, because: "2.1: a client of a standalone translation service on the machine; a leaf that names no layer and reaches nothing inside the tree"},
	"internal/manager":   {[]string{"internal/agent", "internal/contract", "internal/ui"}, "5.1 and 16.13: the centre drives the agent port, answers the presentation port and speaks the shared vocabulary - and names no implementation (14.5)"},
	// The one concrete interface side, since row 16.14 (Decision 18) took the bridge into it. Each edge
	// is named with its reason: the transport client is the words this side speaks; the centre is where
	// the capabilities it renders live; the abstraction is the vocabulary of the prompt path, the command
	// vocabulary and the notice door; the shared vocabulary is the events and identities both sides
	// speak; and internal/ui is the presentation port whose notices this side draws. Nothing here lets
	// the interface side name a concrete agent side - that is what 14.3 and 14.5 made impossible, and the
	// row only records the impossibility.
	"internal/ui/telegram": {
		imports: []string{"internal/agent", "internal/contract", "internal/manager", "internal/telegram", "internal/translate", "internal/ui"},
		because: "16.14: internal/telegram is the transport client this side's words travel on, signed by Decision 18; internal/manager is the centre whose ports carry the capabilities this side renders; internal/agent is the generalized agent's vocabulary (16.5, 16.8, 14.3); internal/contract is the shared events and identities; internal/ui is the presentation port whose notices this side draws; internal/translate is the client of the machine's standalone translation service, which the wiring hands in as settings and which names no layer (the-readers-side-of-the-bridge-speaks-his-language 2.2). No concrete agent side, and no settings package - Decision 18 hands the settings in from the wiring",
	},
}

// transitionalArrows is what the tree is allowed to import right now, package by package, with the
// reason written beside each edge rather than left implied. Anything not on this list is refused.
var transitionalArrows = map[string]transitionalRow{
	// The bridge package is gone: row 16.14 of layered-module-architecture (Decision 18)
	// moved it under the concrete interface side, so the code that row signed is now governed by
	// internal/ui/telegram's final row above. What the move did not do is add a reach: the merged package
	// reads the same five packages that row listed, and the settings edge that row also carried is gone -
	// Decision 18 hands the settings in from the wiring, and the bridge stopped reaching the package that
	// reads them in the same step.
	// The transitional harness seam package `internal/pi` is gone: row 16.13 of
	// layered-module-architecture moved its run machinery into the centre, so the code that this row used
	// to sign for is now governed by the centre's own row above. What the merge did not do is move any
	// knowledge: the row for internal/pi listed agent, contract and manager, and the merged package reads
	// those same three plus the presentation port it already took.

	"internal/config": {
		imports: nil,
		because: "configuration is a leaf: it reads a settings file and knows nothing about the layers",
	},
	// The planning reader agent-works-until-the-change-closes (7.1) adds: the open changes of a project, their
	// row counts and share, their goal state and their next open row, read off the files the extension writes.
	// It is a leaf like internal/config - it names no layer and makes no call to the OpenSpec CLI - so the
	// figures a reader reads and the figures an agent's tool answers are one reading of the same two files
	// rather than two derivations that can drift. The centre asks it through a port the wiring fills (8.3), so
	// no row of this table hands it a reach: a leaf reaches nothing, and nothing of the layers lives in it.
	"internal/openspec": {
		imports: nil,
		because: "7.1: the planning reader is a leaf - it reads a project's openspec/ files, names no layer and reaches no package of this module",
	},
	"internal/telegram": {
		imports: nil,
		because: "the transport client is a leaf: it speaks Telegram's HTTP shapes and nothing else",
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
		imports: []string{"internal/agent", "internal/agent/pi", "internal/config", "internal/contract", "internal/manager", "internal/openspec", "internal/telegram", "internal/ui/telegram"},
		because: "the composition root wires what it is given; 5.5 and 9.3 give it the adapters and the centre to wire, and this row shrinks to the abstractions it wires them through. 14.5 opened the first half of that: the root names internal/agent/pi because it is the place that builds the concrete agent side and hands the centre its reading of the agent session records - the shape 14.1 says the wiring holds. 16.10 adds internal/telegram: the root raises the transport client the interface side runs on, because a side that constructs its own transport decides what its own layers are, which is a root's decision and not a side's. 16.14 names internal/ui/telegram in place of the bridge package: the interface side is an adapter now, and naming it is exactly what this row exists for. 8.3 of agent-works-until-the-change-closes adds internal/openspec: the root is the only place allowed to name the planning reader, because it is the only place that maps that reading into the centre's own projection and hands it across the seam - the centre and the bridge name no planning file, and the leaf still reaches nothing",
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
		return final.imports, "final", true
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
	// internal/pi held an exemption here until row 16.5 of layered-module-architecture emptied the last
	// alias to the concrete agent side on 2026-11-15: a centre that speaks only ports names no adapter,
	// and this guard refuses an exemption whose edge is gone, so the exemption went with the edge.
	// The bridge held an exemption here until row 16.14 of layered-module-architecture (Decision 18)
	// moved the bridge under the concrete interface side: the code that composed the interface adapter
	// now lives inside that adapter, which names itself and needs no exemption, and this guard refuses an
	// exemption whose edge is gone. What remains outside the root is nothing: the only package that names
	// an adapter is the composition root itself.
}

// TestTheDissolvedPackagesStayDissolved refuses the three packages this change deleted ever appearing in
// the module graph again: the harness seam, the bridge, and the truncation helpers. The names are held
// apart from the path because the check is about a package being recreated under a name the tree has
// already paid for once; the rows of the change carry the full paths in prose.
func TestTheDissolvedPackagesStayDissolved(t *testing.T) {
	pkgs, err := modulePackages()
	if err != nil {
		t.Fatalf("cannot read the module's packages: %v", err)
	}
	dissolved := []string{"pi", "bot", "format"}
	var found []string
	for _, pkg := range pkgs {
		for _, name := range dissolved {
			if pkg.rel == "internal/"+name {
				found = append(found, pkg.rel)
			}
		}
	}
	if len(found) > 0 {
		t.Fatalf("%d dissolved package(s) are back in the module graph: %s — the change that removed them closed on the packages being gone, not on their code being renamed",
			len(found), strings.Join(found, ", "))
	}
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


// specArrowRequirement is the requirement of the layer-boundaries capability that states the arrows this
// guard checks. The spec's table and the two tables below are one object: this test is what says so, and
// it is the row a reader who deletes an edge from the spec lands on.
const specArrowRequirement = "Every arrow a package may cross is stated in this spec"

// arrowTableHome names the file that carries the arrow table: the capability spec itself once the change
// that moved the facts is archived, or that change's delta while the move still stands in the change. No
// change is named here, so the reading answers on both sides of the archive.
func arrowTableHome() (string, error) {
	places := []string{filepath.Join("openspec", "specs", "layer-boundaries", "spec.md")}
	changesDir := filepath.Join("openspec", "changes")
	entries, err := os.ReadDir(changesDir)
	if err == nil {
		for _, entry := range entries {
			if !entry.IsDir() || entry.Name() == "archive" {
				continue
			}
			places = append(places, filepath.Join(changesDir, entry.Name(), "specs", "layer-boundaries", "spec.md"))
		}
	}
	var missing []string
	for _, place := range places {
		body, err := os.ReadFile(place)
		if err != nil {
			continue
		}
		if strings.Contains(string(body), "### Requirement: "+specArrowRequirement) {
			return place, nil
		}
		missing = append(missing, place)
	}
	return "", fmt.Errorf("no OpenSpec file states the requirement %q - the arrow table has no home in %s",
		specArrowRequirement, strings.Join(missing, ", "))
}

// specArrowRow is one row of the spec's arrow table, as the spec spells it.
type specArrowRow struct {
	pkg     string
	imports []string
	reason  string
}

// readArrowTable reads the fenced table out of the requirement named by specArrowRequirement. The package
// column names the module root the way the tables do - an empty string - and the import column names the
// leaf as "nothing in this module", which is how the guard spells a nil row.
func readArrowTable(path string) ([]specArrowRow, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(body), "\n");
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == "### Requirement: "+specArrowRequirement {
			start = i
			break
		}
	}
	if start < 0 {
		return nil, fmt.Errorf("%s carries no requirement %q", path, specArrowRequirement)
	}
	end := len(lines)
	for i := start + 1; i < end; i++ {
		if strings.HasPrefix(lines[i], "### ") || strings.HasPrefix(lines[i], "## ") {
			end = i
			break
		}
	}
	var out []specArrowRow
	inFence := false
	for i := start + 1; i < end; i++ {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, "```") {
			inFence = !inFence
			continue
		}
		if !inFence || !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		if len(cells) < 3 {
			return nil, fmt.Errorf("%s line %d is not a row of three columns: %s", path, i+1, line)
		}
		pkg := strings.Trim(strings.TrimSpace(cells[0]), "`")
		if pkg == "package" || strings.Trim(pkg, "- ") == "" {
			continue
		}
		importsCell := strings.Trim(strings.TrimSpace(cells[1]), "`")
		reason := strings.TrimSpace(cells[2])
		var imports []string
		if importsCell != "" && importsCell != "nothing in this module" {
			for _, edge := range strings.Split(importsCell, ",") {
				edge = strings.Trim(strings.TrimSpace(edge), "`")
				if edge == "" {
					continue
				}
				imports = append(imports, edge)
			}
		}
		sort.Strings(imports)
		out = append(out, specArrowRow{pkg: specPackageRel(pkg), imports: imports, reason: reason})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s states requirement %q with no table under it", path, specArrowRequirement)
	}
	return out, nil
}

// specPackageRel spells the spec's name for a package the way the guard's tables spell it. The spec names
// the module root in words, because a table row cannot hold an empty cell and keep its meaning.
func specPackageRel(pkg string) string {
	clean := strings.TrimSpace(pkg)
	if strings.HasPrefix(clean, "(") {
		return ""
	}
	return clean
}

// TestTheSpecTableNamesEveryEdgeTheGuardCarries is the fold holding: the arrow rules live in the
// capability spec, and this file is the guard that checks them, so the two have to be the same table.
// An edge the spec states and the guard does not carry is a rule with no teeth; an edge the guard carries
// and the spec does not state is a rule with no home. Both fail here, in both directions.
func TestTheSpecTableNamesEveryEdgeTheGuardCarries(t *testing.T) {
	home, err := arrowTableHome()
	if err != nil {
		t.Fatal(err)
	}
	rows, err := readArrowTable(home)
	if err != nil {
		t.Fatalf("the arrow table stated in %s cannot be read: %v", home, err)
	}
	guarded := map[string][]string{}
	for pkg, row := range finalArrows {
		guarded[pkg] = row.imports
	}
	for pkg, row := range transitionalArrows {
		if _, both := guarded[pkg]; both {
			t.Errorf("package %q is governed by the final table and the transitional table at once - rulesFor answers the first one it finds", pkg)
		}
		guarded[pkg] = row.imports
	}
	seen := map[string]bool{}
	var problems []string
	for _, row := range rows {
		seen[row.pkg] = true
		allowed, ok := guarded[row.pkg]
		if !ok {
			problems = append(problems, fmt.Sprintf("%s states a row for %q, which neither guard table governs", home, row.pkg))
			continue
		}
		if row.reason == "" {
			problems = append(problems, fmt.Sprintf("%s states the row for %q with no reason beside it", home, row.pkg))
		}
		for _, edge := range allowed {
			if !contains(row.imports, edge) {
				problems = append(problems, fmt.Sprintf("the guard lets %q import %q; the spec's row for %q does not name that edge", row.pkg, edge, row.pkg))
			}
		}
		for _, edge := range row.imports {
			if !contains(allowed, edge) {
				problems = append(problems, fmt.Sprintf("the spec states %q may import %q; no guard table carries it - the edge the spec promises has nothing enforcing it", row.pkg, edge))
			}
		}
	}
	for pkg := range guarded {
		if !seen[pkg] {
			problems = append(problems, fmt.Sprintf("the guard governs %q and the spec's table carries no row for it", pkg))
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		t.Fatalf("the arrows this spec states and the arrows the guard checks are not one table (%s):\n%s",
			home, strings.Join(problems, "\n"))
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
		{"interface side naming the agent adapter", "internal/ui/telegram", []string{"internal/agent/pi"}, "TestPackageDependencyArrows"},
		{"centre naming a foreign transport from the abstraction side", "internal/agent", []string{"internal/telegram"}, "TestPackageDependencyArrows"},
		{"adapter importing across the boundary", "internal/agent/pi", []string{"internal/ui/telegram"}, "TestPackageDependencyArrows"},
		{"the transport importing the interface side", "internal/telegram", []string{"internal/ui/telegram"}, "TestPackageDependencyArrows"},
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
		}
		// Same shape as the guard itself: an import outside the row is reported, not tolerated.
		if !rejectsImport(allowed, tc.imports) {
			t.Errorf("%s: %s does not report %v as a violation, so %s cannot catch it", tc.name, tc.pkg, tc.imports, tc.ruleName)
		}
	}
	// And the file-level path, end to end: a file that declares a forbidden import is refused by the
	// same reader the guard uses, in a temporary directory that is gone when the test returns.
	dir := t.TempDir()
	body := "package telegram\n\nimport (\n\t\"github.com/brom/pibot/internal/agent/pi\"\n)\n\nvar _ = pi.Harness(nil)\n"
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
	if rejectsImport(finalArrows["internal/ui/telegram"].imports, violating) {
		return
	}
	t.Fatal("a file importing internal/agent/pi from the centre was not refused by the guard's own reader")
}

// rejectsImport is the rule TestPackageDependencyArrows applies, factored out so the teeth can be
// proven against imports that do not exist in the tree yet. The package whose row is being applied is the
// caller's to name in its failure; this reader only answers yes or no.
func rejectsImport(allowed []string, imports []string) bool {
	for _, imp := range imports {
		if !contains(allowed, imp) {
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
	dirs := []string{"."}
	if err := filepath.Walk("internal", func(path string, info os.FileInfo, err error) error {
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
