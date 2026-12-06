package pi

import (
	"context"
	"testing"

	"github.com/brom/pibot/internal/agent"
)

// The record lines this pair of fixtures is built from are quoted from code that already uses them, not
// invented for the test. The cut run is pi's own pair - stopReason "aborted" with the sentence "This
// operation was aborted" - that internal/contract/run_ending.go dates to 2026-11-09 at 16:08:36, 16:30:46
// and 16:34:09. The markup text is line 13 of internal/contract/call_as_text_tool_name_test.go, whose own
// comment dates those tag shapes to the assistant texts recorded in this machine's session files on
// 2026-11-08. The statements are what tools/agent-extensions/workbench.ts writes at agent_end, field for
// field (rows 1.1 and 1.2 of run-ending-policy-belongs-to-the-extension).
const (
	prefersCutAssistantLine      = `{"type":"message","id":"m1","parentId":"h1","timestamp":"2026-11-18T09:00:00.000Z","message":{"role":"assistant","stopReason":"aborted","errorMessage":"This operation was aborted","content":[{"type":"text","text":""}]}}`
	prefersMarkupAssistantLine   = `{"type":"message","id":"m2","parentId":"h2","timestamp":"2026-11-18T09:00:00.000Z","message":{"role":"assistant","stopReason":"end_turn","content":[{"type":"text","text":"<tool_call>\n<function=read>\n<parameter=path>\n/media/x/SKILL.md\n</parameter>\n</function>\n</tool_call>"}]}}`
	prefersStatedAbortedLine     = `{"type":"custom","id":"s1","parentId":"m1","timestamp":"2026-11-18T09:00:01.000Z","customType":"pibot:run-ending","data":{"kind":"run_aborted","wroteAnswer":true,"stopReason":"aborted","answerRunes":640,"restartAsked":true,"at":"2026-11-18T09:00:01.000Z"}}`
	prefersStatedNoEndingLine    = `{"type":"custom","id":"s2","parentId":"m2","timestamp":"2026-11-18T09:00:01.000Z","customType":"pibot:run-ending","data":{"kind":"","wroteAnswer":true,"stopReason":"end_turn","answerRunes":412,"restartAsked":false,"at":"2026-11-18T09:00:01.000Z"}}`
	prefersStatedUnknownNameLine = `{"type":"custom","id":"s3","parentId":"m2","timestamp":"2026-11-18T09:00:01.000Z","customType":"pibot:run-ending","data":{"kind":"went_somewhere_else","wroteAnswer":true,"stopReason":"end_turn","answerRunes":412,"restartAsked":false,"at":"2026-11-18T09:00:01.000Z"}}`
)

// TestTheRecordEndingPrefersWhatTheAgentStatedOverWhatThisSideMeasures is row 2.3 of
// run-ending-policy-belongs-to-the-extension: what the record says about how its last turn ended comes
// from the agent side's own statement when the record holds one for that turn, and from this side's
// measurement when it does not. The pair of fixtures the row asks for is the first two rows; the three
// rows after them are each a branch of the same rule, and a branch no fixture asks about is a guess about
// what the code happens to do. Measured 2026-11-18 against the code as it stood in 2319818: this side's
// EndingKind answers no ending at all for the cut run, because an errored turn is handled elsewhere, while
// the agent side states run_aborted before the words of its answer are looked at.
func TestTheRecordEndingPrefersWhatTheAgentStatedOverWhatThisSideMeasures(t *testing.T) {
	for _, c := range []struct {
		// name states the decision this record asks the read to make, in words a reader of a failing run needs.
		name string
		// lines is the record, first line first: a message entry, and the entries written after it.
		lines []string
		// reached is the ending the record is answered with. kind and tool are what this side measured from
		// the message itself, and keeps whatever the agent stated or declined to state.
		reached string
		kind    string
		tool    string
		// statedName, when set, is the name the record's statement carries and the read must not answer with,
		// asserted as a skew in the statement itself so the next reader can see where an unreadable name goes.
		statedName string
	}{
		{
			// Half one of the pair, and the red this row is red on first: the statement sits after the last
			// assistant message, so the kind the agent side named is the ending, and this side's measurement of
			// the words no longer names one.
			name:    "a statement written after the last message names the ending",
			lines:   []string{prefersCutAssistantLine, prefersStatedAbortedLine},
			reached: "run_aborted",
			kind:    "aborted",
		},
		{
			// Half two of the pair, unchanged: a record that holds no statement is answered with the kind this
			// side measures today. That is the degradation path of design.md decision 8 - a pi started without
			// this extension still gets the ending its record allows - and the name is quoted from the
			// measurement, not written by hand: EndingKind answers call_not_executed for text that is nothing
			// but call markup.
			name:    "no statement in the record answers with the measured kind",
			lines:   []string{prefersMarkupAssistantLine},
			reached: "call_not_executed",
			kind:    "end_turn",
			tool:    "read",
		},
		{
			// A statement that names no ending is the agent side saying its run wrote its answer, and that is
			// what the record answers: not a cue to fall back on this side's measurement and name a kind the
			// agent refused to name. The same text on its own measures call_not_executed, which is what makes
			// this a decision and not a silence, and it is the case the delta scenario names - the chat is not
			// sent an ending composed over the words its run had already written.
			name:  "a statement that names no ending is answered as no ending",
			lines: []string{prefersMarkupAssistantLine, prefersStatedNoEndingLine},
			kind:  "end_turn",
			tool:  "read",
		},
		{
			// A statement written before the last assistant message belongs to an earlier run. Answering a
			// later turn with it is the mistake this position rule exists to stop, so the measurement answers.
			name:    "a statement written before the last message does not name this turn ending",
			lines:   []string{prefersStatedAbortedLine, prefersMarkupAssistantLine},
			reached: "call_not_executed",
			kind:    "end_turn",
			tool:    "read",
		},
		{
			// A name this binary has never heard is not a name it may answer with, and it is not the absence
			// of a statement either: decision 8 keeps the measurement for a harness that states nothing, and
			// this harness stated something. The record names no ending, and the unreadable word is asserted
			// below as a skew the statement read still hands over to the centre.
			name:       "a statement in a name this binary does not own names no ending",
			lines:      []string{prefersMarkupAssistantLine, prefersStatedUnknownNameLine},
			kind:       "end_turn",
			tool:       "read",
			statedName: "went_somewhere_else",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			store := SessionStore{}
			ctx := context.Background()
			path := writeRecord(t, c.lines...)
			got, held, err := store.TurnEnding(ctx, agent.SessionRef(path))
			if err != nil || !held {
				t.Fatalf("the record was not answered as held: held=%v err=%v", held, err)
			}
			if got.Reached != c.reached {
				t.Fatalf("Reached=%q, want %q as the ending of this record: %+v", got.Reached, c.reached, got)
			}
			if got.Kind != c.kind {
				t.Fatalf("Kind=%q, want the stop reason the record spells, %q: %+v", got.Kind, c.kind, got)
			}
			if got.Tool != c.tool {
				t.Fatalf("Tool=%q, want the tool name measured from the text, %q - a fact about the text, ending or no ending: %+v", got.Tool, c.tool, got)
			}
			if c.statedName == "" {
				return
			}
			st, held, err := store.EndingStatement(ctx, agent.SessionRef(path))
			if err != nil || !held || !st.Stated {
				t.Fatalf("the statement held by that record was not read as stated: held=%v stated=%v err=%v", held, st.Stated, err)
			}
			if st.StatedKind != c.statedName || st.Kind != "" {
				t.Fatalf("the unreadable name was not kept as a skew for the centre to read: %+v", st)
			}
		})
	}
}
