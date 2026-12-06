// The work a chat's project stands on, answered by the centre.
//
// The reading of a project's planning directory lives in internal/openspec, a leaf that touches no project
// package. This file is the seam the composition root fills: the centre asks a WorkSource for a project
// directory and answers one chat's work state from it - the change the work stands on, how far its rows have
// come, what its goal says, and whether the session this chat is on is the one holding it. The answer is read
// at the moment it is asked for, never kept: a row closed between two asks has to move the figure the next
// status line carries, and a remembered figure is a number the reader was told twice.
//
// The projection is this package's own rather than the leaf's types, so that the leaf stays a leaf: nothing in
// the centre needs a checklist row or a blocked-row map, and a centre that imported the leaf's shape would
// couple a reader's whole status line to the shape of a file.
package manager

import (
	"context"
	"errors"
	"fmt"
	"log"
	"path"
	"strings"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// WorkChange is one open change of a project, as far as a reader's status line and the /status answer need it:
// the name, the counts and their share, what the goal says, and who holds it.
type WorkChange struct {
	Name string
	// Store is the OpenSpec root the change lives in, named the way that root names itself. A project whose
	// planning stands in the units under its root can hold two changes the reader cannot tell apart without it,
	// and an agent handed a row needs it to name the root to a tool.
	Store string
	// Closed and Total are the rows ticked and the rows there are; Share is the whole-number percentage. When
	// the change holds no checklist at all - a proposal with no tasks.md yet - HasChecklist is false and Total
	// stays zero, and the share is not answered: "0 of 0" is not a figure a reader can act on.
	Closed       int
	Open         int
	Total        int
	Share        int
	HasChecklist bool
	// GoalState is what the change's own record says about its goal: "active", "blocked", "paused", "interrupted",
	// or empty when the change keeps no goal record. Reason and Hands are what the record gives with a goal that does
	// not move on its own: why it waits, and whose hands the thing it waits on is in. BlockedOnRow is the row
	// the record names as the one it waits on. GoalSetBy is the hand that set the state - "agent" or "reader" - which
	// is what tells an agent's block apart from the reader's own block.
	GoalState    string
	GoalReason   string
	GoalSetBy    string
	GoalHands    []string
	BlockedOnRow string
	// GoalSetAt is the moment the record stamps on the goal state, and the zero time means the record carries no
	// stamp at all - a record written before the field existed, or no goal. The age a reader is told is measured from
	// this moment, which is the only age the record can answer for.
	GoalSetAt time.Time
	// GoalLeftRow is the row an interruption names as the one it left open, read out of the record. Every other state
	// leaves it empty, and the reader's answer names no row for a pause or a block that the record did not name.
	GoalLeftRow string
	// Next is the first row of the checklist still open, with the Verify line the row carries and the files and
	// notes the work record attaches to it. A nil Next is the seam saying there is nothing to carry, which is a
	// different fact from a seam that was never asked - and the difference is what the caller writes down.
	Next *WorkRow
	// Holder is the session the record says holds the change, with the kind of holder the record named. An
	// empty Holder is a change nobody has claimed.
	Holder     string
	HolderKind string
}

// WorkRow is one row of a change's checklist as the seam carries it: its number, its title as the checklist file
// writes it, the Verify line that says what closes it, and the context the work record attaches to it. The Verify
// line travels whole and the context travels beside it, because a carry that names only a number hands the session
// a task it cannot begin without reading the checklist again - which is the cost the carry exists to remove.
type WorkRow struct {
	ID     string
	Title  string
	Verify string
	Files  []string
	Notes  []string
}

// WorkSource reads the open changes of a project directory. A directory that is not an OpenSpec project answers
// with no changes and no error, so a chat whose project holds no planning state is drawn without a change
// element rather than as a failure.
type WorkSource interface {
	OpenWork(projectDir string) ([]WorkChange, error)
}

// WorkAnswer is one chat's work state. Exactly one of None, Several, or a Change carries the answer.
type WorkAnswer struct {
	// None: this chat's project holds no open change, or the chat is bound to no project. Nothing is said
	// about work, and no figure is invented.
	None bool
	// Several: the project holds more than one open change and nothing in them names which one the work stands
	// on. Names lists them in the order the project's directory lists them.
	Several bool
	Names   []string
	Change  WorkChange
	// HeldHere and HeldElsewhere answer the record's holder against the session this chat is on. A change held
	// by another session is that session's work: its counts are not presented as this chat's progress.
	HeldHere      bool
	HeldElsewhere bool
}

// CarryText is the block a reader's message carries in front of his own words when this chat's project holds work
// that is being carried on: the change and its counts, the row that is next with its Verify line and its attached
// files and notes, and the goal the work stands under. It answers "" when there is nothing to carry - no project,
// a project holding two changes and naming neither, a goal that is not active, a change whose rows are all
// closed, a change in another session's hands, or a seam that was not given the next row. The words are the
// centre's, not the reader's: his own sentence still stands last, and the agent reads it as his.
func (a WorkAnswer) CarryText() string {
	if a.None || a.Several || a.HeldElsewhere {
		return ""
	}
	c := a.Change
	if c.GoalState != "active" || c.Open <= 0 || c.Next == nil {
		return ""
	}
	row := c.Next
	lines := []string{
		"[The work this conversation's project is carrying on, stated once so this run does not spend its first turns rediscovering it.]",
		carryChangeLine(c),
		"the task to work now is row " + row.ID + ": " + row.Title,
	}
	if row.Verify != "" {
		lines = append(lines, "  Verify: "+strings.Join(strings.Fields(row.Verify), " "))
	} else {
		lines = append(lines, "  this row carries no Verify line, so no measurement closes it: openspec_work { action: \"ready\", change: "+fmt.Sprintf("%q", c.Name)+" } names the rows that cannot be shut")
	}
	if len(row.Files) > 0 {
		lines = append(lines, "  files: "+strings.Join(row.Files, ", "))
	}
	if len(row.Notes) > 0 {
		lines = append(lines, "  notes: "+strings.Join(row.Notes, " | "))
	}
	if c.GoalReason != "" {
		lines = append(lines, "goal: active - "+c.GoalReason)
	}
	closeCall := "openspec_close { change: " + fmt.Sprintf("%q", c.Name) + ", row: " + fmt.Sprintf("%q", row.ID)
	if c.Store != "" {
		closeCall += ", store: " + fmt.Sprintf("%q", c.Store)
	}
	lines = append(lines, "To close the row when it is measured: "+closeCall+", evidence: \"<what you measured>\" }.")
	return strings.Join(lines, "\n")
}

// carryChangeLine words the change the work stands on, naming the store it lives in when the reading knows one.
func carryChangeLine(c WorkChange) string {
	if c.Store != "" {
		return fmt.Sprintf("change: %s (store %s) - %d/%d (%d%%) closed, %d open.", c.Name, c.Store, c.Closed, c.Total, c.Share, c.Open)
	}
	return fmt.Sprintf("change: %s - %d/%d (%d%%) closed, %d open.", c.Name, c.Closed, c.Total, c.Share, c.Open)
}

// SetWorkSource hands this centre the reader of a project's planning state. Without it the work ask refuses by
// name, which is what makes a status line that lost its change element diagnosable from the log rather than a
// quiet accident.
func (m *Manager) SetWorkSource(src WorkSource) {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	m.workSource = src
}

// OpenWork is the centre's door onto that reader (Doors.Work). "Nobody handed me a planning reader" and "this
// project has nothing open" are different facts, so an unwired centre refuses instead of answering that a
// project is quiet - the same rule the session-record door follows with errNoSessionRecords.
func (m *Manager) OpenWork(projectDir string) ([]WorkChange, error) {
	m.stateMu.Lock()
	src := m.workSource
	m.stateMu.Unlock()
	if src == nil {
		return nil, errNoWorkSource
	}
	return src.OpenWork(projectDir)
}

// WorkForChat answers the same work state for a chat the interface side is drawing - the status line and the
// /status answer read it through the ChatWorkReader port, at the moment the message is composed. It is the
// same decision as the centre's ask (workAnswerFor), over the same source and the same bindings: one rule,
// two doors, because the bridge draws a message while the centre answers an ask.
func (m *Manager) WorkForChat(chatID int64) (WorkAnswer, error) {
	m.stateMu.Lock()
	state := m.bindings.Get(chatID)
	m.stateMu.Unlock()
	if state == nil {
		return WorkAnswer{None: true}, nil
	}
	dir := state.BoundDir()
	if dir == "" {
		return WorkAnswer{None: true}, nil
	}
	changes, err := m.OpenWork(dir)
	if err != nil {
		return WorkAnswer{None: true}, fmt.Errorf("the planning work source could not read the project %s this chat is bound to: %w", dir, err)
	}
	return workAnswerFor(dir, state.BoundSession(), changes), nil
}

// carryWork puts the row that is next in front of the words a reader wrote. It is read at the moment the prompt
// leaves, so a row closed since his last message is not carried again, and it is composed once per message: the
// boundary between runs carries a row of its own, and a session told the same row twice reads it as two tasks.
//
// A tapped command is not a message the reader wrote in prose: it travels through this same door with its leading
// slash, and the agent's command parser reads the slash, so a block of prose pushed in front of it would change
// what the command is. Only prose is met with the carry.
func (m *Manager) carryWork(chatID int64, text string) string {
	if strings.HasPrefix(strings.TrimSpace(text), "/") {
		return text
	}
	answer, err := m.WorkForChat(chatID)
	if err != nil {
		// The message still travels. A project this centre cannot read is a fact for the log, not a reason to
		// hold the reader's own words back from his agent.
		log.Printf("pibot: a reader's message could not be met with the row that is next: %v", err)
		return text
	}
	carry := answer.CarryText()
	if carry == "" {
		return text
	}
	return carry + "\n\n" + text
}

// errNoWorkSource names the seam that was left open, so the refusal says which one.
var errNoWorkSource = errors.New("no planning work source was handed to this centre (Manager.SetWorkSource)")

// ChatWork answers the work state of the project a conversation is bound to. The answer is read from the
// source on every ask.
func (c *Centre) ChatWork(ctx context.Context, conv contract.ConversationID) (WorkAnswer, error) {
	chatID, ok := conv.Int64()
	if !ok {
		return WorkAnswer{None: true}, c.refuse("ChatWork", "the conversation identity handed to this centre does not carry a chat the bindings are keyed by", "whoever produced this conversation handed over an identity this centre cannot key a reader's chat by")
	}
	c.mu.Lock()
	source := c.doors.Work
	state := c.bindings.Get(chatID)
	c.mu.Unlock()
	if state == nil {
		return WorkAnswer{None: true}, nil
	}
	dir := state.BoundDir()
	if dir == "" {
		// A chat with no project has no work to describe, and there is no directory to ask a reader about.
		return WorkAnswer{None: true}, nil
	}
	if source == nil {
		return WorkAnswer{None: true}, c.refuse("ChatWork", errNoWorkSource.Error()+", so this centre cannot say what a project's work stands on", "the composition root hands the centre the reader of a project's planning state (internal/openspec reads the checklist and the work record); a chat drawn without it carries no change element")
	}
	changes, err := source.OpenWork(dir)
	if err != nil {
		// The reader's own words, carried up: a project whose planning directory could not be read is a
		// different fact from a project with nothing open, and the two must not arrive as the same answer.
		return WorkAnswer{None: true}, fmt.Errorf("the planning work source could not read the project %s this chat is bound to: %w", dir, err)
	}
	return workAnswerFor(dir, state.BoundSession(), changes), nil
}

// workAnswerFor is the whole of the decision, kept apart from both ask paths so the centre's answer and the
// bridge's cannot drift: one open change is that change; several are answered as several unless exactly one
// carries an active goal; none is nothing; and the record's holder is read against the session the chat is on.
func workAnswerFor(dir, session string, changes []WorkChange) WorkAnswer {
	if dir == "" || len(changes) == 0 {
		return WorkAnswer{None: true}
	}
	chosen := changes[0]
	if len(changes) > 1 {
		// A goal that is active in exactly one change is what names which change the work stands on. Two
		// changes with nothing naming one are answered as two: picking by sort order or by who last touched a
		// file would be a claim about work that is not happening.
		var active []WorkChange
		for _, ch := range changes {
			if ch.GoalState == "active" {
				active = append(active, ch)
			}
		}
		if len(active) == 1 {
			chosen = active[0]
		} else {
			names := make([]string, 0, len(changes))
			for _, ch := range changes {
				// A change of a named store is named with it: two stores can hold changes of the same name,
				// and a list of two identical words is not a list a reader can act on.
				if ch.Store != "" {
					names = append(names, ch.Store+"/"+ch.Name)
					continue
				}
				names = append(names, ch.Name)
			}
			return WorkAnswer{Several: true, Names: names}
		}
	}
	answer := WorkAnswer{Change: chosen}
	if chosen.Holder != "" {
		// The record names a session by the agent's own session id; the chat's document holds the session file,
		// whose name carries that id. This is the whole of the comparison: a holder that is not the id in this
		// chat's session file is somebody else's hands, and that is said plainly.
		if session != "" && strings.Contains(path.Base(session), chosen.Holder) {
			answer.HeldHere = true
		} else {
			answer.HeldElsewhere = true
		}
	}
	return answer
}
