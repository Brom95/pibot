// The same reading, run over this repository's own planning state: the checklist of the change that asked for
// the reading, parsed by the reading itself. A seam proven only over a fixture of my own choosing proves the
// parser agrees with the fixture; this proves it agrees with the file the reader is actually working through,
// whose criteria wrap because they were written for a human eye.
package openspec_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	openspec "github.com/brom/pibot/internal/openspec"
)

// thisChange is the change whose rows ask for all of this: its own checklist is the biggest real one the
// reader's side will read, and its Verify lines wrap over lines the way the repository writes them.
const thisChange = "agent-works-until-the-change-closes"

func repositoryRoot(t *testing.T) string {
	t.Helper()
	// The test binary runs in its own package directory; the module root is two levels up.
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve the module root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "openspec", "changes", thisChange, "tasks.md")); err == nil {
		return root
	}
	// The change has been archived since these lines were written, and archiving is the normal end of a change,
	// not an accident: the live check may not die with it. The checklist is still this repository's own file -
	// the same rows, the same criteria wrapped where a human eye wrapped them - so the archived copy is staged
	// under its own name in a root the public reading accepts, and the reading runs over the real text. This is
	// not a fixture of my own choosing: the bytes are the ones the change left behind.
	archived, err := filepath.Glob(filepath.Join(root, "openspec", "changes", "archive", "*"+thisChange))
	if err != nil || len(archived) == 0 {
		t.Fatalf("this repository holds neither an open checklist for %s nor an archived copy of it: %v", thisChange, err)
	}
	body, err := os.ReadFile(filepath.Join(archived[len(archived)-1], "tasks.md"))
	if err != nil {
		t.Fatalf("read the archived checklist of %s: %v", thisChange, err)
	}
	staged := t.TempDir()
	dir := filepath.Join(staged, "openspec", "changes", thisChange)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("stage the archived checklist: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tasks.md"), body, 0o644); err != nil {
		t.Fatalf("stage the archived checklist: %v", err)
	}
	t.Logf("%s is archived at %s: its own checklist is read there, staged under its own name where the public reading reaches it", thisChange, filepath.Base(archived[len(archived)-1]))
	return staged
}

func TestThisChangesOwnChecklistAnswersEveryRowWithItsOwnVerifyLine(t *testing.T) {
	root := repositoryRoot(t)
	project, err := openspec.ReadProject(root)
	if err != nil {
		t.Fatalf("ReadProject over this repository: %v", err)
	}
	var change openspec.Change
	found := false
	for _, c := range project.Changes {
		if c.Name == thisChange {
			change = c
			found = true
		}
	}
	if !found {
		t.Fatalf("the change that asked for this reading is not among the open changes of its own repository: %+v", project.Changes)
	}
	// The parser neither drops a row nor invents one: the count it answers is the count the file itself holds.
	body, err := os.ReadFile(filepath.Join(root, "openspec", "changes", thisChange, "tasks.md"))
	if err != nil {
		t.Fatalf("read the checklist: %v", err)
	}
	inFile := regexp.MustCompile(`(?m)^- \[[ xX~\-]\] \d+\.\d+ `).FindAllString(string(body), -1)
	if len(change.Rows) != len(inFile) {
		t.Errorf("the file holds %d rows and the reading answers %d: no row may be dropped or invented", len(inFile), len(change.Rows))
	}
	t.Logf("this change: %d rows read, %d closed, %d open, share %d%%", change.Total, change.Closed, change.Open, change.Share)
	if change.Total != len(inFile) || change.Closed+change.Open != change.Total {
		t.Errorf("counts do not add up: %+v", change)
	}
	missing := []string{}
	for _, r := range change.Rows {
		if strings.TrimSpace(r.Verify) == "" {
			missing = append(missing, r.ID)
		}
		if strings.Contains(r.Verify, "\n") {
			t.Errorf("row %s arrives with its criterion broken across lines: %q", r.ID, r.Verify)
		}
		if strings.Contains(r.Verify, "  ") {
			t.Errorf("row %s arrives with a fold closed by more than one space: %q", r.ID, r.Verify)
		}
	}
	if len(missing) > 0 {
		t.Errorf("rows answered with no criterion, so nobody could close them: %v", missing)
	}
	// Two of the wrapped criteria are named here in the words the file breaks across lines, so the fold closing
	// is checked against the file and not against a fixture written to agree with it.
	byID := map[string]openspec.Row{}
	for _, r := range change.Rows {
		byID[r.ID] = r
	}
	for id, wantEnd := range map[string]string{
		// "Verify: a test that reaches the boundary twice with / nothing closed in between gets the continuation
		// twice, and the second entry carries the same counts as the first."
		"4.4": "and the second entry carries the same counts as the first",
		// "Verify: `node --test tools/agent-extensions/`, `node --test / tools/agent-skills/`, `go test ./...` and ..."
		"11.5": "`go test ./...`",
	} {
		row, ok := byID[id]
		if !ok {
			t.Errorf("row %s of this change is not answered at all", id)
			continue
		}
		if !strings.Contains(row.Verify, wantEnd) {
			t.Errorf("row %s's wrapped criterion arrived short of %q: %q", id, wantEnd, row.Verify)
		}
		if !strings.Contains(row.Verify, "test") && !strings.Contains(row.Verify, "go test") {
			t.Errorf("row %s's criterion does not name a measurement: %q", id, row.Verify)
		}
	}
	// Every row of this change carries its number in its title, as the repository writes them.
	for _, r := range change.Rows {
		if !strings.HasPrefix(r.Title, r.ID+" ") {
			t.Errorf("row %s's title does not carry its own number the way the file writes it: %q", r.ID, r.Title)
		}
	}
}

// The next open row of this change is the row the pushing would hand its session, read off the same file the
// reader's own status line is drawn from: one reading, one number, at the moment the question is asked.
func TestThisChangesNextOpenRowIsTheFirstOpenRowOfItsOwnChecklist(t *testing.T) {
	root := repositoryRoot(t)
	project, err := openspec.ReadProject(root)
	if err != nil {
		t.Fatalf("ReadProject: %v", err)
	}
	var change openspec.Change
	for _, c := range project.Changes {
		if c.Name == thisChange {
			change = c
		}
	}
	row, hasNext := change.NextOpenRow()
	if change.Open == 0 {
		if hasNext {
			t.Errorf("the checklist says nothing is open, and the reading hands %q anyway", row.ID)
		}
		t.Logf("every row of %s is closed: no next row to hand, and no row invented", thisChange)
		return
	}
	if !hasNext {
		t.Fatalf("%d rows are open and the reading answers no next row", change.Open)
	}
	for _, r := range change.Rows {
		if r.Done {
			continue
		}
		if r.ID != row.ID {
			t.Errorf("the first open row of the file is %s and the reading hands %q", r.ID, row.ID)
		}
		break
	}
	t.Logf("next open row of %s: %s - %s", thisChange, row.ID, row.Title)
}
