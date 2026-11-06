package pi

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// The store is the only side that knows what an agent record says. These tests hold the one new question
// the port asks (agent.SessionRecords.TurnEnding) to the answers the centre can do something with: the
// ending-kind names the contract owns, and nothing else. The shape is written nowhere else — not in the
// centre, not in the interface — so if the names drift here, the wake-up drive stops asking, which is the
// direction that cannot invent a report an agent never owed.
//
// The endings themselves are pi's own vocabulary as its records spell it, measured 2026-11-06 over the 80
// records of the live store: stopReason arrives in five spellings (toolUse 22645, stop 1093, aborted 138,
// error 241, length 6), and the tail of a record is an assistant turn in 66 of the 80, a toolResult in 4, a
// user message in 10.
func TestTheStoreReadsWhatTheLastTurnOfARecordReached(t *testing.T) {
	// The record is JSONL, so this fixture spells its newlines the way JSON does.
	callAsText := `<tool_call>\n<function=read>\n<parameter=path>\n/path/to/SKILL.md\n</parameter>\n</function>\n</tool_call>`
	const unreadToolResult = `{"type":"message","message":{"role":"toolResult","content":[{"type":"text","text":"the reader never saw this"}]}}`
	tests := []struct {
		name     string
		entries  []string
		wantKind string
		want     string
	}{
		{
			name:     "a turn that closed and wrote no words owes the report",
			entries:  []string{`{"type":"message","message":{"role":"assistant","stopReason":"stop","content":[]}}`},
			wantKind: "stop",
			want:     contract.RunEndingWithoutAnswerWords,
		},
		{
			name: "a turn that closed with the call still written as text owes the report",
			entries: []string{`{"type":"message","message":{"role":"assistant","stopReason":"stop","content":[{"type":"text","text":"` +
				callAsText + `"}]}}`},
			wantKind: "stop",
			want:     contract.RunEndingCallNotExecuted,
		},
		{
			name:     "the ending kind is read whatever the turn was busy with before it closed",
			entries:  []string{userLine("do the work"), toolCallLine(), `{"type":"message","message":{"role":"assistant","stopReason":"stop","content":[]}}`},
			wantKind: "stop",
			want:     contract.RunEndingWithoutAnswerWords,
		},
		{
			name: "a turn that wrote words owes nothing",
			entries: []string{`{"type":"message","message":{"role":"assistant","stopReason":"stop","content":[{"type":"text","text":"` +
				`Готово, мой властелин.` + `"}]}}`},
			wantKind: "stop",
			want:     "",
		},
		{
			name: "an ending pi reported with no words because it failed owes nothing",
			entries: []string{`{"type":"message","message":{"role":"assistant","stopReason":"error","errorMessage":` +
				`"the model went away","content":[]}}`},
			wantKind: "error",
			want:     "",
		},
		{
			name:     "a turn the reader stopped owes nothing",
			entries:  []string{`{"type":"message","message":{"role":"assistant","stopReason":"aborted","content":[]}}`},
			wantKind: "aborted",
			want:     "",
		},
		{
			name:     "a record that ends mid-action is a turn cut in flight, and it owes nothing",
			entries:  []string{userLine("do the work"), toolCallLine()},
			wantKind: "toolUse",
			want:     "",
		},
		{
			name:     "a record whose tail is the result nobody read owes nothing",
			entries:  []string{userLine("do the work"), unreadToolResult},
			wantKind: "",
			want:     "",
		},
		{
			name:     "a record whose tail is a question nobody answered owes nothing",
			entries:  []string{toolResultLine("done"), userLine("and the report?")},
			wantKind: "",
			want:     "",
		},
		{
			name: "the naming entry the agent appends after its last turn does not hide that turn",
			entries: []string{`{"type":"message","message":{"role":"assistant","stopReason":"stop","content":[]}}`,
				`{"type":"session_info","name":"restart screen work","timestamp":"2026-11-06T11:11:50.235Z"}`},
			wantKind: "stop",
			want:     contract.RunEndingWithoutAnswerWords,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store, ref := aRecord(t, tc.entries...)
			got, held, err := store.TurnEnding(context.Background(), ref)
			if err != nil {
				t.Fatalf("the store refused to read its own record: %v", err)
			}
			if !held {
				t.Fatal("the store says it holds no record it just wrote: a missing record and a record that owes nothing are different facts")
			}
			if got.Reached != tc.want {
				t.Fatalf("the last turn of the record reached %q, want %q", got.Reached, tc.want)
			}
			if got.Kind != tc.wantKind {
				t.Fatalf("the record spells its ending %q, want %q: the kind is what the line this drives has to be able to say it read", got.Kind, tc.wantKind)
			}
		})
	}
}

// TestTheStoreSaysItHoldsNoSuchRecord: the centre must be able to tell "this agent keeps no such record"
// from "the record says nothing is owed", because the first is a fact about the bridge's own bookkeeping and
// the second is an answer about a turn.
func TestTheStoreSaysItHoldsNoSuchRecord(t *testing.T) {
	store := SessionStore{Dir: t.TempDir()}
	got, held, err := store.TurnEnding(context.Background(), agent.SessionRef(filepath.Join(store.Dir, "nope.jsonl")))
	if err != nil {
		t.Fatalf("a record that is not there came back as an error: %v", err)
	}
	if held {
		t.Fatalf("the store claims to hold a record it does not: %+v", got)
	}
	if _, held, err := store.TurnEnding(context.Background(), agent.SessionRef("  ")); held || err != nil {
		t.Fatalf("an empty reference was answered as %v, %v: a conversation with no session bound to it is not a read", held, err)
	}
}

// TestTheStoreReadsTheTailOfARecordTooBigToScan is the cost rule the Master set for this read
// («остановки и рестарты не должны стать медленнее») written as a test. The store holds records of tens of
// megabytes — measured 2026-11-06, the largest is 33,928,520 bytes with a single entry of 378,027 — so the
// read is a bounded tail, not a walk: this record's entries together run past the window the read takes, and
// the answer still comes from the end of it.
func TestTheStoreReadsTheTailOfARecordTooBigToScan(t *testing.T) {
	var big strings.Builder
	for i := 0; big.Len() < recordTailWindow+1024; i++ {
		fmt.Fprintf(&big, `{"type":"compaction","summary":"%s"}`+"\n", strings.Repeat("x", 1024))
	}
	store, ref := aRecord(t, big.String()+`{"type":"message","message":{"role":"assistant","stopReason":"stop","content":[]}}`)
	got, held, err := store.TurnEnding(context.Background(), ref)
	if err != nil || !held {
		t.Fatalf("a record past the read window answered as held=%v: %v", held, err)
	}
	if got.Reached != contract.RunEndingWithoutAnswerWords {
		t.Fatalf("a wordless ending at the end of a 4MB record reached %q: the read has to come from the tail, because scanning a record this size at every start is the cost this row forbids", got.Reached)
	}
}

// TestAWindowThatReachesNoTurnIsAnsweredAsOwingNothing is the direction a bounded read errs in: a window
// that reaches no turn at all is answered as owing nothing rather than as an unknown, because guessing that a
// report is owed would ask an agent to write a second one.
func TestAWindowThatReachesNoTurnIsAnsweredAsOwingNothing(t *testing.T) {
	store, ref := aRecord(t, `{"type":"session_info","name":"restart screen work"}`)
	got, held, err := store.TurnEnding(context.Background(), ref)
	if err != nil || !held {
		t.Fatalf("held=%v: %v", held, err)
	}
	if got.Reached != "" {
		t.Fatalf("a window with no turn in it answered %q, want nothing owed", got.Reached)
	}
}

// aRecord writes one record into a store of its own and answers with the store and the reference that record
// is known by — the path, which is the identity the centre holds in its state file.
func aRecord(t *testing.T, entries ...string) (SessionStore, agent.SessionRef) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "2026-11-06T11-11-50-235Z_01a1b08e-c9da-730f-8793-aa2f1e7ed0a3.jsonl")
	body := strings.Join(entries, "\n")
	if !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("the record cannot be written: %v", err)
	}
	return SessionStore{Dir: dir}, agent.SessionRef(path)
}

func userLine(text string) string {
	return `{"type":"message","message":{"role":"user","content":[{"type":"text","text":"` + text + `"}]}}`
}

func toolCallLine() string {
	return `{"type":"message","message":{"role":"assistant","stopReason":"toolUse","content":[{"type":"toolCall","name":"read","arguments":{"path":"/tmp/x"}}]}}`
}

func toolResultLine(text string) string {
	return `{"type":"message","message":{"role":"toolResult","toolCallName":"read","content":[{"type":"text","text":"` + text + `"}]}}`
}
