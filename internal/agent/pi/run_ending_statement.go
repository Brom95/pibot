package pi

import (
	"math"
	"strings"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// RunEndingEntryType is the customType of the entry the workbench extension appends into the agent's own
// session record when a run closes, spelled exactly as tools/agent-extensions/workbench.ts spells it
// (RUN_ENDING_ENTRY_TYPE). The name is shared vocabulary between two languages and one pipe: it is written
// once in each, and the test row 2.1 of run-ending-policy-belongs-to-the-extension names is what notices
// when the two have parted.
const RunEndingEntryType = "pibot:run-ending"

// RunEndingStatementOf reads one protocol event into the statement the agent side wrote about its own run.
//
// It answers false for every event that is not that statement, and it answers false rather than guessing.
// pi writes `entry_appended` for an entry an extension appended through pi.appendEntry (docs/json.md, the
// queue-and-state events table), and this package already sees other such entries from the same extension -
// pibot:openspec-question and pibot:openspec-question-offer - so the custom type is what decides, and
// reading one of those as an ending would state an ending that never happened.
func RunEndingStatementOf(ev map[string]any) (agent.RunEndingStatement, bool) {
	var st agent.RunEndingStatement
	if ev == nil {
		return st, false
	}
	if t, _ := ev["type"].(string); t != "entry_appended" {
		return st, false
	}
	entry, _ := ev["entry"].(map[string]any)
	if entry == nil {
		return st, false
	}
	if et, _ := entry["type"].(string); et != "custom" {
		return st, false
	}
	if ct, _ := entry["customType"].(string); ct != RunEndingEntryType {
		return st, false
	}
	data, _ := entry["data"].(map[string]any)
	if data == nil {
		// An entry of our own type carrying no data is still the agent side saying something about its
		// ending, so it travels with every field empty - StatedKind included. What a statement that names
		// nothing means is decided by the centre's rule about it, not by this reading.
		data = map[string]any{}
	}
	stated := ""
	if k, ok := data["kind"].(string); ok {
		stated = k
	}
	st.StatedKind = strings.TrimSpace(stated)
	// Only a name this machine owns is carried as Kind. A name it has never heard is a version skew between
	// the extension living in the agent's session and this binary, and it is kept in StatedKind so the skew
	// can be read for what it is; inventing a cause out of an unknown word is the mistake this whole change
	// exists to stop.
	if contract.RunEndingIsKnown(st.StatedKind) {
		st.Kind = st.StatedKind
	}
	if w, ok := data["wroteAnswer"].(bool); ok {
		st.WroteAnswer = w
	}
	if s, ok := data["stopReason"].(string); ok {
		st.StopReason = s
	}
	if n, ok := data["answerRunes"].(float64); ok {
		st.AnswerRunes = int(n)
	}
	if r, ok := data["restartAsked"].(bool); ok {
		st.RestartAsked = r
	}
	// The moment of the statement travels in whichever of the two forms this machine's writers use. The one
	// that states a run's ending fills its own slot from the clock it reads, and that clock is a number:
	// workbench.ts:65 declares "now: () => number" and workbench.ts:190 gives Date.now(), so the JSON number
	// is the shape the live record holds (row 5.4 of run-ending-policy-belongs-to-the-extension, measured
	// 2026-11-18 against the installed copy). The RFC3339 form is what pi stamps its own entries with
	// (docs/session-format.md:164-174) and what the fixtures of rows 2.1-2.3 planted first, so both are read
	// and neither is guessed at. Anything else leaves AtMs at zero, which is what a statement of no known age
	// is: the centre treats a statement whose age it cannot tell as one that is not about the run in front of
	// it, rather than treating it as fresh.
	st.AtMs = statementStamp(data["at"])
	// Reaching this line is itself the fact: some entry of this custom type was read, which is what the
	// centre's honest answer about an ending nobody stated has to rule out first.
	st.Stated = true
	return st, true
}

// statementStamp reads the moment a statement was written out of either form a writer uses for it: the
// RFC3339 string pi stamps its own entries with, or the epoch milliseconds an extension clock gives. A value
// that is neither - a word where a number was expected, a string that is not a moment, a number that is not
// a moment on any clock - answers 0, which the centre reads as "no age known" and never as fresh.
func statementStamp(at any) int64 {
	switch v := at.(type) {
	case string:
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			return parsed.UnixMilli()
		}
	case float64:
		// encoding/json hands every JSON number to this case. Date.now() is whole milliseconds, so a
		// fractional part is a writer meaning something else and is refused, and so is any value outside the
		// range a millisecond clock can mean - a float this big has no date to read back to.
		if v <= 0 || v != math.Trunc(v) || v > 1e15 {
			return 0
		}
		return int64(v)
	case int64:
		if v <= 0 || v > int64(1e15) {
			return 0
		}
		return v
	}
	return 0
}

// statedEndingName answers what the record read names as the ending of a turn once a statement of the agent
// side covers that turn: the name the statement carries, when this machine owns it, and no ending at all
// otherwise. The caller reaches here only for a statement written after the last message entry of the turn,
// which is the position rule design.md decision 6 gives the record read (row 2.3 of
// run-ending-policy-belongs-to-the-extension).
//
// Two shapes answer with the empty string, and both are the agent side having said something, not this side
// having failed to read it. A statement that carries no name is the agent saying its run wrote its answer -
// internal/contract/run_ending.go spells that as no name at all, and RunEndingIsKnown answers false for the
// empty string on purpose. A statement carrying a name this binary has never heard is a version skew
// between the extension in the agent session and this bridge (row 2.1), and the word stays readable in
// StatedKind for whoever answers about that run.
//
// Neither shape falls back on the measurement of the words, which is what the empty kind is often read as
// when the text is a tool call written as text. design.md decision 8 keeps that measurement for a harness
// that states nothing at all, and the delta scenario of run-interruption says the chat is not sent an ending
// composed over the words its run had already written.
func statedEndingName(st agent.RunEndingStatement) string {
	if contract.RunEndingIsKnown(st.StatedKind) {
		return st.StatedKind
	}
	return ""
}
