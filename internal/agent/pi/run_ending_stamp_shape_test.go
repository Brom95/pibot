package pi

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/brom/pibot/internal/agent"
)

// Row 5.4 of run-ending-policy-belongs-to-the-extension: the moment a run's ending was stated is read in the
// shape the side that states it actually writes. The two sides were measured disagreeing on 2026-11-18:
// tools/agent-extensions/workbench.ts:2559-2572 declares "at: number" and fills it from deps.now(), whose
// declaration is "now: () => number" at workbench.ts:65 with the real clock Date.now() at workbench.ts:190,
// while run_ending_statement.go:77-80 reads data["at"] only through a string assertion and time.Parse with
// RFC3339. Every Go fixture planted the string form (run_ending_statement_test.go:31,
// ending_statement_record_test.go:27 and :76, internal/manager/exit_uses_the_statement_test.go:31), so the
// two shapes never met in a test. That is not a cosmetic gap: the centre drops a statement whose age it
// cannot tell - internal/manager/manager.go:1085 statedEndingForExit returns the empty statement when AtMs
// is 0 - so every statement the installed extension writes is thrown away at the exit of a dead process.
func TestTheStatementStampIsReadInTheShapeTheLiveWriterWrites(t *testing.T) {
	// One live line, held exactly as the record holds it: pi stamps the entry itself, and the extension's
	// data carries its own moment as the JSON number Date.now() gives. Written as text on purpose - the fact
	// under test is that the number reaches this package through encoding/json, not how a fixture spells
	// Go types.
	const liveLine = `{"type":"custom","id":"h8i9j0k1","parentId":"g7h8i9j0","timestamp":"2026-11-18T09:00:00.000Z","customType":"pibot:run-ending","data":{"kind":"without_answer_words","wroteAnswer":false,"stopReason":"end_turn","answerRunes":0,"restartAsked":true,"at":1763456400123}}`

	var entry map[string]any
	if err := json.Unmarshal([]byte(liveLine), &entry); err != nil {
		t.Fatalf("the line the live machine writes does not parse: %v", err)
	}
	st, stated := recordStatement(entry)
	if !stated {
		t.Fatalf("the live line is not read as a statement at all: %+v", entry)
	}
	if st.Kind != "without_answer_words" {
		t.Fatalf("the live line lost its kind: %+v", st)
	}
	if st.AtMs != 1763456400123 {
		t.Fatalf("the moment the writer writes as a number arrived as AtMs=%d, want 1763456400123: the centre treats a statement of no known age as one that is not about the run in front of it (manager.go:1085), so the run said how it ended and the reader never hears it", st.AtMs)
	}

	// The same line through the port the centre actually reaches when a process dies: a fix that only
	// satisfies the pipe reading is not the fix this row asks for.
	path := writeRecord(t, `{"type":"session","id":"a1","timestamp":"2026-11-18T08:00:00.000Z"}`, assistantRecordLine, liveLine)
	got, held, err := SessionStore{}.EndingStatement(context.Background(), agent.SessionRef(path))
	if err != nil || !held {
		t.Fatalf("the record holding the live line was not answered as held: held=%v err=%v", held, err)
	}
	if !got.Stated {
		t.Fatalf("the record holds the live line and the answer says nothing was stated: %+v", got)
	}
	if got.AtMs != 1763456400123 {
		t.Fatalf("the record read of the live line gave AtMs=%d, want 1763456400123: this is the reading statedEndingForExit calls, so the age of the statement is lost exactly where the exit needs it", got.AtMs)
	}
}

// A stamp this side cannot read still means a statement of no known age, and the row's fix must not turn
// every unreadable value into a moment. The forms below are the ones the live machine could hand over by
// accident: a string that is not the shape, a number that is not a moment, and a word where a number was
// expected.
func TestAStampThatIsNotAMomentStillMeansNoAge(t *testing.T) {
	for _, line := range []string{
		`{"type":"custom","customType":"pibot:run-ending","data":{"kind":"run_aborted","at":"yesterday"}}`,
		`{"type":"custom","customType":"pibot:run-ending","data":{"kind":"run_aborted","at":0}}`,
		`{"type":"custom","customType":"pibot:run-ending","data":{"kind":"run_aborted","at":-5}}`,
		`{"type":"custom","customType":"pibot:run-ending","data":{"kind":"run_aborted","at":"1763456400123"}}`,
	} {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("the line does not parse: %v", err)
		}
		st, stated := recordStatement(entry)
		if !stated {
			t.Fatalf("a statement of this shape is the agent side saying something, and it was not read as one: %s", line)
		}
		if st.AtMs != 0 {
			t.Fatalf("an unreadable stamp (%s) was read as the moment %d: a statement with no age must keep saying it has no age", line, st.AtMs)
		}
	}
}
