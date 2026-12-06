// A project that holds its OpenSpec roots in the directories under it: the reader's question about the work
// is answered over every root the project directory actually holds, and each change carries the store it stands
// in. The reader's word of 2026-11-28 is that work planned in another store shows in this bridge's status.
package openspec_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	openspec "github.com/brom/pibot/internal/openspec"
)

// unitTasks is one checklist with a closed row and an open row - the shape a store's change carries.
const unitTasks = `# Tasks

## 1. A group

- [x] 1.1 A closed row
  - Verify: the closed row's own measurement.
- [ ] 1.2 An open row
  - Verify: a test that cannot pass without the work.
`

// unitStoreYaml writes the file a store names itself in: the same id --store takes.
func unitStoreYaml(id string) string {
	return `version: 1
id: ` + id
}

// unitChange mints one store under a project root: its own name file, and one change with a checklist.
func unitChange(t *testing.T, root, unit, storeID, change string) {
	t.Helper()
	write(t, filepath.Join(root, unit, "openspec", "changes", change, "tasks.md"), unitTasks)
	if storeID != "" {
		write(t, filepath.Join(root, unit, ".openspec-store", "store.yaml"), unitStoreYaml(storeID))
	}
}

// storesFixture is this project's own shape: a root holding no openspec/ of its own, with two units under it
// that each hold one.
func storesFixture(t *testing.T) string {
	root := t.TempDir()
	unitChange(t, root, "pi-workbench", "pi-workbench", "bench-change")
	unitChange(t, root, "pibot", "pibot", "bridge-change")
	return root
}

// changeNamesWithStores spells each answer as store/change, so a failure says what the reader would read.
func changeNamesWithStores(project openspec.Project) []string {
	out := make([]string, 0, len(project.Changes))
	for _, c := range project.Changes {
		out = append(out, c.Store+"/"+c.Name)
	}
	return out
}

// TestAProjectOfTwoUnitsAnswersTheWorkOfBothStores is the reader's ask in its plainest form: a project whose
// planning lives in its units is read through both of them, in the order the unit directories sort.
func TestAProjectOfTwoUnitsAnswersTheWorkOfBothStores(t *testing.T) {
	project, err := openspec.ReadProject(storesFixture(t))
	if err != nil {
		t.Fatalf("ReadProject: %v", err)
	}
	got := changeNamesWithStores(project)
	want := []string{"pi-workbench/bench-change", "pibot/bridge-change"}
	if len(got) != len(want) {
		t.Fatalf("the project answers %d changes %q, want the two its units hold %q", len(got), got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("the answer reads %q in the %d place, want %q - the units are read in the order their directories sort", got, i, want[i])
		}
	}
	for _, c := range project.Changes {
		if c.Total != 2 || c.Open != 1 || c.Closed != 1 {
			t.Errorf("the change %s of store %s answers %d closed of %d: its own checklist says 1 of 2", c.Name, c.Store, c.Closed, c.Total)
		}
	}
}

// TestAStoreNamesItselfFromItsOwnFile pins where the name the reader is given comes from.
func TestAStoreNamesItselfFromItsOwnFile(t *testing.T) {
	root := t.TempDir()
	unitChange(t, root, "bridge-unit", "the-bridge-store", "bridge-change")
	project, err := openspec.ReadProject(root)
	if err != nil {
		t.Fatalf("ReadProject: %v", err)
	}
	if len(project.Changes) != 1 {
		t.Fatalf("the project answers %d changes, want the one its unit holds", len(project.Changes))
	}
	if got := project.Changes[0].Store; got != "the-bridge-store" {
		t.Errorf("the change is named under store %q, want the id its own store.yaml carries: the-bridge-store", got)
	}
}

// TestAStoreWithoutItsOwnFileIsNamedByItsDirectory keeps the fallback honest: a root that predates the name
// file is named by the directory the reader can see.
func TestAStoreWithoutItsOwnFileIsNamedByItsDirectory(t *testing.T) {
	root := t.TempDir()
	unitChange(t, root, "plain-unit", "", "plain-change")
	project, err := openspec.ReadProject(root)
	if err != nil {
		t.Fatalf("ReadProject: %v", err)
	}
	if len(project.Changes) != 1 {
		t.Fatalf("the project answers %d changes, want the one its unit holds", len(project.Changes))
	}
	if got := project.Changes[0].Store; got != "plain-unit" {
		t.Errorf("the change is named under store %q, want the unit's own directory name: plain-unit", got)
	}
}

// TestAStoreOutsideTheProjectIsNotRead is the guard against the machine's own registry: the answer is built
// from the project's own directories and from nothing else.
func TestAStoreOutsideTheProjectIsNotRead(t *testing.T) {
	projectRoot := t.TempDir()
	unitChange(t, projectRoot, "held-unit", "held-store", "held-change")
	sibling, err := os.MkdirTemp(filepath.Dir(projectRoot), "outside-")
	if err != nil {
		t.Fatalf("mktemp sibling: %v", err)
	}
	unitChange(t, sibling, "outside-unit", "outside-store", "outside-change")
	project, err := openspec.ReadProject(projectRoot)
	if err != nil {
		t.Fatalf("ReadProject: %v", err)
	}
	names := changeNamesWithStores(project)
	if len(names) != 1 || names[0] != "held-store/held-change" {
		t.Fatalf("the answer reads %q, want only the store the project directory holds; %s stands outside it",
			strings.Join(names, ", "), sibling)
	}
}

// Row 1.1 of the-status-line-names-a-change-that-holds-no-checklist. Measured 2026-11-29: a queued change - a
// proposal with no checklist written yet - reached the reader's status line as nothing at all, because the
// reading of a store skipped a change directory whose tasks.md is not written.
func TestAChangeWithNoChecklistIsStillReported(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "pi-workbench", "openspec", "changes", "queued-change", "proposal.md"), `# Proposal

## Why

Queued work.
`)
	write(t, filepath.Join(root, "pi-workbench", ".openspec-store", "store.yaml"), unitStoreYaml("pi-workbench"))
	project, err := openspec.ReadProject(root)
	if err != nil {
		t.Fatalf("ReadProject: %v", err)
	}
	if len(project.Changes) != 1 {
		t.Fatalf("the reading answered %d change(s) over a store holding one queued change, want it named", len(project.Changes))
	}
	change := project.Changes[0]
	if change.Name != "queued-change" {
		t.Fatalf("the change is named %q, want the directory's own name", change.Name)
	}
	if change.Total != 0 || change.Closed != 0 || change.Open != 0 {
		t.Fatalf("a change with no checklist was answered counts: total %d closed %d open %d", change.Total, change.Closed, change.Open)
	}
}
