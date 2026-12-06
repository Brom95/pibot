// Package openspec reads a project's planning state off its own files: which changes are open, how far the
// checklist of each one has come, what its record says about the goal and about the rows that wait on something
// else, and which row is next. It makes no call to the OpenSpec CLI and it knows nothing about the layers that
// read it, so the figures a reader sees and the figures an agent's tool answers come from one reading of the
// same two files.
package openspec

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Goal is the state of a change's goal as its record holds it: active means the work is being carried on,
// blocked means it cannot be carried on from this side, paused means someone with a hand on it chose to stop
// it. An empty State is not a fourth state: it means the change keeps no record of a goal.
//
// SetBy names the hand that set the state - the agent at work, or the reader - and SetAt is the moment it was set,
// to the second. Both matter as facts, not as decoration: the reader's next message clears a state the agent set
// and leaves his own pause alone, so a record that cannot say which hand acted cannot be obeyed; and an age can
// only be read from a moment that carries the time. A record written before those fields existed reads back with
// them empty, which is honest, and no hand or hour is invented for it.
type Goal struct {
	State  string
	Reason string
	Holder string
	SetBy  string
	SetAt  string
	// LeftRow is the row an interruption names as the one it left open. It is empty for every other state, and the
	// row itself is still read from the checklist - this is the agent's own word about where he stopped, which the
	// reader's status line and the work answer both quote (rows 4.1 and 7.4).
	LeftRow string
}

// Block is a row declared blocked: why it waits, and whose hands the thing it waits on is in.
type Block struct {
	Reason string
	Whose  string
}

// Row is one line of a checklist, with its number, its title (the number included, as the file writes it), and
// the Verify line that says what closes it. A Verify line that wraps over lines in the file arrives as one
// sentence: a criterion handed over in pieces cannot be measured.
type Row struct {
	ID     string
	Title  string
	Verify string
	Done   bool
}

// Change is one open change: its counts and their share, the state of its goal, the rows that wait, the rows of
// its checklist in the order the file holds them, and - when its record could not be read - what went wrong in
// the words of the reader that failed.
type Change struct {
	Name string
	// Store is the planning directory this change lives in, named the way the store names itself: the id its own
	// .openspec-store/store.yaml carries, or the directory name when it holds no such file. A project whose
	// OpenSpec stands in the units under it can hold changes of the same name in two stores, and the reader is
	// told which one an answer speaks of.
	Store       string
	Total       int
	Closed      int
	Open        int
	Share       int
	Goal        Goal
	GoalTrail   []Goal
	RecordError string
	Rows        []Row

	blocked map[string]Block
}

// NextOpenRow is the first row of the checklist still open, in the order the file writes its rows. It is the
// row a session would be handed next, and it is the row the reader's status line names when it says where the
// work stands.
func (c Change) NextOpenRow() (Row, bool) {
	for _, r := range c.Rows {
		if !r.Done {
			return r, true
		}
	}
	return Row{}, false
}

// BlockedRows are the rows the record says wait on something, keyed by row number. A record that could not be
// read has no blocked rows, and the change's RecordError says why none is known.
func (c Change) BlockedRows() map[string]Block {
	out := make(map[string]Block, len(c.blocked))
	for id, b := range c.blocked {
		out[id] = b
	}
	return out
}

// Actionable is whether this change holds a row that can be worked now: open rows exist, and not every one of
// them is declared waiting. It is the state the pushing at the settle boundary ends on, and the state a reader
// reads as "nothing can move from this side".
func (c Change) Actionable() bool {
	for _, r := range c.Rows {
		if r.Done {
			continue
		}
		if _, waiting := c.blocked[r.ID]; !waiting {
			return true
		}
	}
	return false
}

// Project is a project directory as read for planning state: the changes that are open in it, in the order
// their directories sort. A directory with no OpenSpec root answers with no changes rather than with an error:
// a chat whose project holds no planning state still has to be drawn.
type Project struct {
	Root    string
	Changes []Change
}

// archiveDir is the directory the CLI moves finished changes into. Its contents are history, not open work: an
// archived change with a row left unticked is not a change the reader is being told still waits on.
const archiveDir = "archive"

var (
	rowLine   = regexp.MustCompile(`^(\s*)- \[([ xX~\-])\]\s*(.*)$`)
	rowID     = regexp.MustCompile(`^(\d+(?:\.\d+)?)[.)\s]`)
	verifyTag = regexp.MustCompile(`(?i)^verify:\s*`)
	// The evidence a closer writes under a closed row begins with the word it is measured in, and it is not part
	// of what the row demands.
	evidenceTag = regexp.MustCompile(`(?i)\bmeasured\s+\d{4}-`)
	// A box holding only x or X, with any spacing, is done; every other marker - including ~ - reads as open,
	// which is how the CLI itself reads it (measured against openspec show, 2026-11-15).
	doneMarkers = map[string]bool{"x": true, "X": true}
)

// ReadProject reads the planning state of the project rooted at dir. It reads only files: no CLI call, no agent
// question, no guess about a number the checklist does not hold. A project that holds no planning directory of
// its own is read through the directories under it that do - the shape this project's rules name, where OpenSpec
// lives in the units - and every change it answers carries the store it stands in.
func ReadProject(dir string) (Project, error) {
	root := filepath.Clean(dir)
	project := Project{Root: root}
	stores, err := planningRoots(root)
	if err != nil {
		return project, err
	}
	for _, store := range stores {
		changes, err := readStoreChanges(store.dir)
		if err != nil {
			return project, err
		}
		for _, change := range changes {
			change.Store = store.name
			project.Changes = append(project.Changes, change)
		}
	}
	return project, nil
}

// countRows takes the figures of a checklist off its own rows: closed, open, total, and the whole-number share
// the reader is quoted. A change with no rows carries no share, because "0 of 0" is not a figure to act on.
func countRows(change *Change) {
	for _, r := range change.Rows {
		change.Total++
		if r.Done {
			change.Closed++
		} else {
			change.Open++
		}
	}
	if change.Total > 0 {
		change.Share = int(float64(change.Closed) / float64(change.Total) * 100)
	}
}

// attachRecord reads the work record beside a checklist. A change with no record is a state of the work, not an
// error; a record that could not be read says why in the change's own field.
func attachRecord(changeDir string, change *Change) {
	record, err := os.ReadFile(filepath.Join(changeDir, "work.json"))
	switch {
	case os.IsNotExist(err):
		// No record beside the checklist is a state of the work, not an error: the checklist answers alone.
	case err != nil:
		change.RecordError = err.Error()
	default:
		if perr := parseRecord(record, change); perr != nil {
			change.RecordError = perr.Error()
		}
	}
}

// planningStore is one planning directory and the name it calls itself.
type planningStore struct {
	dir  string
	name string
}

// planningRoots lists the planning directories of a project: the directory itself when it holds
// openspec/changes, then its immediate children in the order their names sort. Only one level is walked - this
// project's rules put OpenSpec in the units, and a deeper walk would step into directories that are not units.
// The order is named because the answer is compared as text: a reading whose verdict moved between runs would be
// a defect in the reading, not weather.
func planningRoots(dir string) ([]planningStore, error) {
	stores := make([]planningStore, 0, 4)
	if holdsPlanning(dir) {
		stores = append(stores, planningStore{dir: dir, name: storeNameOf(dir)})
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return stores, nil
		}
		return nil, err
	}
	children := make([]string, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || strings.HasPrefix(name, ".") {
			continue
		}
		children = append(children, name)
	}
	sort.Strings(children)
	for _, name := range children {
		child := filepath.Join(dir, name)
		if holdsPlanning(child) {
			stores = append(stores, planningStore{dir: child, name: storeNameOf(child)})
		}
	}
	return stores, nil
}

// holdsPlanning is whether a directory is a store: it holds openspec/changes as a directory of its own.
func holdsPlanning(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "openspec", "changes"))
	return err == nil && info.IsDir()
}

// storeNameOf answers the name a store calls itself: the id its own .openspec-store/store.yaml carries, which is
// the name --store takes and the name the agent's tools take, or the directory name when the file is absent.
func storeNameOf(dir string) string {
	body, err := os.ReadFile(filepath.Join(dir, ".openspec-store", "store.yaml"))
	if err == nil {
		for _, line := range strings.Split(string(body), "\n") {
			line = strings.TrimSpace(line)
			id, ok := strings.CutPrefix(line, "id:")
			if !ok {
				continue
			}
			if v := strings.TrimSpace(id); v != "" {
				return v
			}
		}
	}
	return filepath.Base(dir)
}

// readStoreChanges reads the open changes of one store, in the order its change directories sort.
func readStoreChanges(storeDir string) ([]Change, error) {
	changesDir := filepath.Join(storeDir, "openspec", "changes")
	entries, err := os.ReadDir(changesDir)
	if err != nil {
		// No planning directory at all is an answer: this store holds no open change.
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || name == archiveDir || strings.HasPrefix(name, ".") {
			continue
		}
		names = append(names, name)
	}
	out := make([]Change, 0, len(names))
	for _, name := range names {
		changeDir := filepath.Join(changesDir, name)
		tasks, err := os.ReadFile(filepath.Join(changeDir, "tasks.md"))
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		if err != nil {
			// Row 1.1 of the-status-line-names-a-change-that-holds-no-checklist. Measured 2026-11-29: a project
			// whose only open change holds a proposal and no checklist reached the reader's status line as nothing
			// at all. A change that has not been broken into work yet is still the change the work stands on: it is
			// read with no rows, and the line drawn from it says "no tasks written yet" rather than staying silent.
			tasks = nil
		}
		change := Change{Name: name, Rows: parseTasks(string(tasks))}
		countRows(&change)
		change.blocked = map[string]Block{}
		attachRecord(changeDir, &change)
		out = append(out, change)
	}
	return out, nil
}

// parseTasks reads a checklist into rows, in the order the file writes them, and it reads a row the way this
// repository writes one: the row line begins the row, the indented lines that follow continue it, and the
// criterion arrives in either of the two shapes the repository and the tools use - "Verify:" at the end of the
// row's own text with the sentence wrapping over the lines below it, or a "- Verify:" note line under the row.
// The evidence a closer writes under a closed row ("Measured ...") is not part of the criterion, and a row with
// no criterion is answered with none rather than with the row's own prose read back as one.
func parseTasks(text string) []Row {
	lines := strings.Split(text, "\n")
	var rows []Row
	for i := 0; i < len(lines); i++ {
		m := rowLine.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		parts := []string{strings.TrimSpace(m[3])}
		j := i + 1
		for ; j < len(lines); j++ {
			next := lines[j]
			if rowLine.MatchString(next) {
				break
			}
			if strings.TrimSpace(next) == "" {
				// A blank line belongs to the row only while the next non-blank line is still indented under it.
				k := j + 1
				for k < len(lines) && strings.TrimSpace(lines[k]) == "" {
					k++
				}
				if k >= len(lines) || (strings.TrimSpace(lines[k]) != "" && !strings.HasPrefix(lines[k], " ") && !strings.HasPrefix(lines[k], "\t")) {
					break
				}
				j = k - 1
				continue
			}
			if !strings.HasPrefix(next, " ") && !strings.HasPrefix(next, "\t") {
				break
			}
			parts = append(parts, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(next), "-")))
		}
		rows = append(rows, splitRow(m[2], parts))
	}
	return rows
}

// splitRow puts the folded text of a row into its number, its title, its criterion and its evidence. The
// criterion begins at the first "Verify:" anywhere in the row's text - the row line itself, or a note line
// under it - and ends where a "Measured" line begins, which is the closer's evidence rather than the row's
// demand. Text before the criterion is the title, its number included, because that is how the file writes it.
func splitRow(marker string, parts []string) Row {
	full := parts
	joined := ""
	for _, p := range full {
		joined = joinFold(joined, p)
	}
	id := joined
	if hit := rowID.FindStringSubmatch(joined); hit != nil {
		id = hit[1]
	}
	row := Row{ID: id, Title: joined, Done: doneMarkers[marker]}
	lower := strings.ToLower(joined)
	at := strings.Index(lower, "verify:")
	if at < 0 {
		// No criterion in the row's own text: a note line written as its own part may still carry one.
		for _, p := range full[1:] {
			if verifyTag.MatchString(p) {
				at = strings.Index(lower, strings.ToLower(p))
				break
			}
		}
	}
	if at < 0 {
		return row
	}
	criterion := strings.TrimSpace(joined[at:])
	criterion = strings.TrimSpace(verifyTag.ReplaceAllString(criterion, ""))
	title := strings.TrimSpace(joined[:at])
	// The closer writes its evidence as a separate line, and the row's prose can run into it when the criterion
	// wrapped: cut the criterion where an evidence sentence begins, and keep the title as the file wrote it.
	if cut := evidenceTag.FindStringIndex(criterion); cut != nil {
		criterion = strings.TrimSpace(criterion[:cut[0]])
	}
	row.Title = title
	row.Verify = criterion
	return row
}

// joinFold closes a line fold: the checklist wraps a long criterion over lines for a human reader, and the
// measurement it asks for is one sentence.
func joinFold(head, tail string) string {
	switch {
	case head == "":
		return tail
	case tail == "":
		return head
	default:
		return head + " " + tail
	}
}

// goalEntry is one goal state as the record writes it: the state, its reason, the day its entry was written, the
// moment the state was set, the hand that set it, and the session holding it. The same shape serves the state now
// held and the states cleared before it, because the trail of a cleared state is the same fact one step older.
type goalEntry struct {
	State   string `json:"state"`
	Reason  string `json:"reason"`
	At      string `json:"at"`
	SetAt   string `json:"set_at"`
	SetBy   string `json:"set_by"`
	LeftRow string `json:"left_row"`
	Holder  string `json:"holder"`
}

// recordShape is the file the extension writes beside the checklist: the goal, and per row the files it touches,
// the notes about it, and any block with its reason and whose hands it is in. Only the shape this reader needs
// is decoded; the rest is left where it is.
type recordShape struct {
	Goal *struct {
		goalEntry
		History []goalEntry `json:"history"`
	} `json:"goal"`
	Tasks map[string]struct {
		Block *struct {
			Reason string `json:"reason"`
			Whose  string `json:"whose"`
		} `json:"block"`
	} `json:"tasks"`
}

// asGoal turns one decoded entry of the record into the state the rest of the program reads. Trimming is done
// here and nowhere else, so a field that arrived as spaces reads as the empty string it is.
func asGoal(e goalEntry) Goal {
	return Goal{
		State:   strings.TrimSpace(e.State),
		Reason:  strings.TrimSpace(e.Reason),
		Holder:  strings.TrimSpace(e.Holder),
		SetBy:   strings.TrimSpace(e.SetBy),
		SetAt:   strings.TrimSpace(e.SetAt),
		LeftRow: strings.TrimSpace(e.LeftRow),
	}
}

func parseRecord(body []byte, change *Change) error {
	var shape recordShape
	if err := json.Unmarshal(body, &shape); err != nil {
		return err
	}
	if shape.Goal != nil {
		change.Goal = asGoal(shape.Goal.goalEntry)
		// The trail is kept in the order the record writes it, oldest state first: a cleared state is a fact about
		// the work, and the answer that reports a goal the agent set needs to be able to say what it replaced.
		for _, h := range shape.Goal.History {
			change.GoalTrail = append(change.GoalTrail, asGoal(h))
		}
	}
	for id, entry := range shape.Tasks {
		if entry.Block == nil {
			continue
		}
		change.blocked[strings.TrimSpace(id)] = Block{Reason: strings.TrimSpace(entry.Block.Reason), Whose: strings.TrimSpace(entry.Block.Whose)}
	}
	return nil
}

// ShareText is the share of a change's tasks that are closed, as the reader's status line says it. The
// spoken word is tasks, because the checklist the reader is shown is tasks.md; a line of that file stays a
// row in the code, where the line itself is what is meant.
func (c Change) ShareText() string {
	if c.Total == 0 {
		return "no tasks"
	}
	return strconv.Itoa(c.Closed) + "/" + strconv.Itoa(c.Total) + " (" + strconv.Itoa(c.Share) + "%)"
}
