package pi

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
)

// endingStatementInRecord is the port half of row 2.2 of run-ending-policy-belongs-to-the-extension: the
// statement the agent side wrote into the record it keeps is read back after the process that wrote it is
// gone. It is red first because the method is not on the store yet, which in a compiled language reads as a
// build failure naming the method - and the port assertion below is what makes that failure about the port
// and not about a typo in one call. Measured 2026-11-18.
func endingStatementInRecord() {}

// The record line is the custom-entry line of docs/session-format.md line 169,
//
//	{"type":"custom","id":"h8i9j0k1","parentId":"g7h8i9j0","timestamp":"2024-12-03T14:20:00.000Z","customType":"my-extension","data":{"count":42}}
//
// kept exactly as that document spells the line - the same keys in the same order, id and parentId and
// timestamp included - with customType and data replaced by what this change writes. The rest of the file is
// the shape this store already reads for TurnEnding: a message entry with a pi message inside it.
const statementRecordLine = `{"type":"custom","id":"h8i9j0k1","parentId":"g7h8i9j0","timestamp":"2026-11-18T09:00:00.000Z","customType":"pibot:run-ending","data":{"kind":"without_answer_words","wroteAnswer":false,"stopReason":"end_turn","answerRunes":0,"restartAsked":true,"at":"2026-11-18T09:00:00.000Z"}}`

const assistantRecordLine = `{"type":"message","id":"f7g8h9i0","parentId":"e6f7g8h9","timestamp":"2026-11-18T08:59:00.000Z","message":{"role":"assistant","stopReason":"end_turn","content":[{"type":"text","text":""}]}}`

func writeRecord(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "record.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatalf("write the record under test: %v", err)
	}
	return path
}

func TestTheEndingStatementIsReadOutOfARecordAfterItsWriterIsGone(t *testing.T) {
	// The compile-time half: the port this read joins is agent.SessionRecords, the one the centre already
	// reaches for a record's bounded tail. A method that exists only on the store, reachable by a centre that
	// imported the store, is the boundary this change is not allowed to cross (spec: layer-boundaries).
	var _ interface {
		EndingStatement(context.Context, agent.SessionRef) (agent.RunEndingStatement, bool, error)
	} = SessionStore{}

	store := SessionStore{}
	ctx := context.Background()

	// A record that holds the statement, as the extension writes it: the assistant message first, the
	// statement the boundary that closed the run appended after it.
	path := writeRecord(t, `{"type":"session","id":"a1","timestamp":"2026-11-18T08:00:00.000Z"}`, assistantRecordLine, statementRecordLine)
	st, held, err := store.EndingStatement(ctx, agent.SessionRef(path))
	if err != nil || !held {
		t.Fatalf("the record holding the statement was not answered as held: held=%v err=%v", held, err)
	}
	if !st.Stated {
		t.Fatalf("the record holds the statement and the answer says nothing was stated: %+v", st)
	}
	if st.Kind != "without_answer_words" || st.StatedKind != "without_answer_words" {
		t.Fatalf("the stated kind did not survive the record: %+v", st)
	}
	if st.WroteAnswer || st.StopReason != "end_turn" || st.AnswerRunes != 0 || !st.RestartAsked {
		t.Fatalf("a value the agent side wrote was lost in the record: %+v", st)
	}
	if st.AtMs == 0 {
		t.Fatalf("the statement's own stamp was lost, so its age cannot be told: %+v", st)
	}

	// Later entries do not hide it, and when a record holds two statements the newest one is the answer:
	// entries after a run - a naming, a model change, the next run's own statement - say nothing about the
	// run whose statement is wanted, and the reading walks from the end for that reason.
	later := writeRecord(t,
		assistantRecordLine,
		`{"type":"custom","id":"x1","parentId":"h8i9j0k1","timestamp":"2026-11-18T07:00:00.000Z","customType":"pibot:run-ending","data":{"kind":"run_aborted","stopReason":"aborted","at":"2026-11-18T07:00:00.000Z"}}`,
		statementRecordLine,
		`{"type":"model_change","id":"z1","parentId":"h8i9j0k1","timestamp":"2026-11-18T09:01:00.000Z","modelId":"some-model"}`,
	)
	st2, held, err := store.EndingStatement(ctx, agent.SessionRef(later))
	if err != nil || !held || !st2.Stated {
		t.Fatalf("a statement followed by later entries was not read back: held=%v err=%v st=%+v", held, err, st2)
	}
	if st2.Kind != "without_answer_words" {
		t.Fatalf("the older of two statements was answered, want the newer one: %+v", st2)
	}

	// A record that holds none is answered as held with nothing stated - the two answers are different
	// facts, and the difference is what row 3.3's honest name rests on.
	noStatement := writeRecord(t, `{"type":"session","id":"a2"}`, assistantRecordLine)
	st3, held, err := store.EndingStatement(ctx, agent.SessionRef(noStatement))
	if err != nil || !held {
		t.Fatalf("a record without a statement was not answered as held: held=%v err=%v", held, err)
	}
	if st3.Stated {
		t.Fatalf("a record with no statement of this kind answered one anyway: %+v", st3)
	}

	// Another extension's custom entry in the same record is not this statement, and reading it as one would
	// state an ending that never happened.
	otherType := writeRecord(t,
		assistantRecordLine,
		`{"type":"custom","id":"q1","parentId":"f7g8h9i0","timestamp":"2026-11-18T08:30:00.000Z","customType":"pibot:openspec-question-offer","data":{"change":"some-change"}}`,
	)
	st4, held, err := store.EndingStatement(ctx, agent.SessionRef(otherType))
	if err != nil || !held || st4.Stated {
		t.Fatalf("another extension's entry was read as an ending: held=%v err=%v st=%+v", held, err, st4)
	}

	// A path that is not there is answered as no record at all, with no error: the same shape TurnEnding
	// uses, so a centre can tell "this record holds nothing" from "there is no record to hold anything".
	missing := filepath.Join(t.TempDir(), "no-such-record.jsonl")
	st5, held, err := store.EndingStatement(ctx, agent.SessionRef(missing))
	if err != nil || held {
		t.Fatalf("a path that does not exist was answered as a record: held=%v err=%v", held, err)
	}
	if st5.Stated {
		t.Fatalf("no record at all answered a statement: %+v", st5)
	}
	endingStatementInRecord()
}
