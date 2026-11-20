package pi

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// Row 4.1 of bridge-doors-and-session-handoff: the order a run placed for its own next session is read out of
// the record the agent keeps, in the abstraction's words. Red first this file does not build - the question is
// not on agent.SessionRecords yet, and a build failure naming the method is what a missing port question reads
// as in a compiled language. The read follows what row 2.2 of run-ending-policy-belongs-to-the-extension
// established: the same bounded tail walk, the newest answer wins, the moment in whichever stamp shape.

// handoffOrderInRecord is the port half: a read reachable only by a centre that imported the store is the
// boundary this change is not allowed to cross (spec: layer-boundaries).
func handoffOrderInRecord() {
	var _ interface {
		HandoffOrder(context.Context, agent.SessionRef) (agent.SessionHandoffOrder, bool, error)
	} = SessionStore{}
}

const handoffRecordLine = `{"type":"custom","id":"m2n3o4p5","parentId":"k1l2m3n4","timestamp":"2026-11-20T12:04:00.000Z","customType":"pibot:session-handoff","data":{"command":"Check what the previous session committed and report what is still unverified.","reason":"the change is worked in more than one session","at":1763639040000}}`

const handoffRecordLineStampText = `{"type":"custom","id":"m2n3o4p5","parentId":"k1l2m3n4","timestamp":"2026-11-20T12:04:00.000Z","customType":"pibot:session-handoff","data":{"command":"Carry the unfinished review into the next session.","at":"2026-11-20T12:04:00.000Z"}}`

func TestTheOrderForANextSessionIsReadOutOfTheRecordTheAgentKeeps(t *testing.T) {
	handoffOrderInRecord()
	store := SessionStore{}
	ctx := context.Background()

	path := writeRecord(t,
		`{"type":"session","id":"a1","timestamp":"2026-11-20T12:00:00.000Z"}`,
		assistantRecordLine,
		statementRecordLine,
		handoffRecordLine,
	)
	order, held, err := store.HandoffOrder(ctx, agent.SessionRef(path))
	if err != nil || !held {
		t.Fatalf("the record holding the order was not answered as held: held=%v err=%v", held, err)
	}
	if !order.Ordered {
		t.Fatalf("the record holds an order and the answer says none was placed: %+v", order)
	}
	if order.Command != "Check what the previous session committed and report what is still unverified." {
		t.Fatalf("the command did not travel whole: %+v", order)
	}
	if order.Reason != "the change is worked in more than one session" {
		t.Fatalf("the ordering reason did not travel with it: %+v", order)
	}
	if order.AtMs != 1763639040000 {
		t.Fatalf("the moment was not read from the number the writer filled: %+v", order)
	}

	stampPath := writeRecord(t,
		`{"type":"session","id":"a1","timestamp":"2026-11-20T12:00:00.000Z"}`,
		assistantRecordLine,
		handoffRecordLineStampText,
	)
	stampOrder, held, err := store.HandoffOrder(ctx, agent.SessionRef(stampPath))
	if err != nil || !held || !stampOrder.Ordered {
		t.Fatalf("the record holding the order was not answered as held: held=%v err=%v order=%+v", held, err, stampOrder)
	}
	if stampOrder.AtMs <= 0 {
		t.Fatalf("the moment was not read from the RFC 3339 form either: %+v", stampOrder)
	}
}

func TestAnOrderWrittenBeforeTheLastMessageOfATurnIsNotThatTurnsOrder(t *testing.T) {
	// The positional rule the stated ending already follows: an order standing before the turn's last message
	// entry says nothing about what that turn ordered, and dragging an older one forward would invent an order
	// for a run that did not place one.
	store := SessionStore{}
	path := writeRecord(t,
		`{"type":"session","id":"a1","timestamp":"2026-11-20T12:00:00.000Z"}`,
		handoffRecordLine,
		assistantRecordLine,
	)
	order, held, err := store.HandoffOrder(context.Background(), agent.SessionRef(path))
	if err != nil || !held {
		t.Fatalf("the held record was not answered as held: held=%v err=%v", held, err)
	}
	if order.Ordered {
		t.Fatalf("an order written before the turn's last message was answered as that turn's order: %+v", order)
	}
}


// The frame row 4.3 adds: the ordered command reaches the fresh session as a prompt this bridge wrote, and the only
// thing the extension on the other side has to tell it from the reader's word is the tag at its start
// (agent.HarnessPromptTag, row 3.4 of work-resumes-on-the-readers-word). The command is not reworded - it is what the
// run that ended wrote - and the sentence names the session that ordered the act.
const handoffCommand = "Check what the previous session committed and report what is still unverified."

func TestTheHandOffFrameBeginsWithTheBridgeTagAndCarriesTheCommandWhole(t *testing.T) {
	notice := StartNextSessionNotice(handoffCommand, "/state/sessions/ordering-record.jsonl")
	if !strings.HasPrefix(notice, agent.HarnessPromptTag+" ") {
		t.Fatalf("the hand-off frame does not begin with the harness tag and the space the extension matches: %q", notice)
	}
	if !strings.Contains(notice, handoffCommand) {
		t.Fatalf("the ordered command was not carried whole into the frame: %q", notice)
	}
	if !strings.Contains(notice, "/state/sessions/ordering-record.jsonl") {
		t.Fatalf("the frame does not name the session that ordered the act: %q", notice)
	}
}

func TestTheAdapterFramesThePurposeForStartingTheNextSession(t *testing.T) {
	orderLine := agent.Prompt{
		Text:   handoffCommand,
		Reason: "/state/sessions/ordering-record.jsonl",
	}
	orderLine.Purpose = agent.PurposeStartNextSession
	cmd, carried, err := (&Launcher{}).frame(contract.ConversationID("7"), orderLine)
	if err != nil {
		t.Fatalf("this adapter refused the purpose it is asked to frame: %v", err)
	}
	if carried {
		t.Fatalf("a hand-off order does not carry a cut-run notice: %+v", cmd)
	}
	text, _ := cmd["message"].(string)
	if text == "" {
		text, _ = cmd["text"].(string)
	}
	if !strings.HasPrefix(text, agent.HarnessPromptTag+" ") {
		t.Fatalf("the framed command does not name this bridge at its start: %+v", cmd)
	}
	if !strings.Contains(text, handoffCommand) {
		t.Fatalf("the framed command lost the ordered words: %+v", cmd)
	}
}

func TestARecordHoldingNoOrderIsAnsweredAsHeldWithNoOrderPlaced(t *testing.T) {
	store := SessionStore{}
	path := writeRecord(t,
		`{"type":"session","id":"a1","timestamp":"2026-11-20T12:00:00.000Z"}`,
		assistantRecordLine,
		statementRecordLine,
	)
	order, held, err := store.HandoffOrder(context.Background(), agent.SessionRef(path))
	if err != nil || !held {
		t.Fatalf("the held record was not answered as held: held=%v err=%v", held, err)
	}
	if order.Ordered {
		t.Fatalf("a record with no order answered one: %+v", order)
	}

	missing, held, err := store.HandoffOrder(context.Background(), agent.SessionRef(path+".absent"))
	if err != nil {
		t.Fatalf("a record that is not there is not an error to report: %v", err)
	}
	if held || missing.Ordered {
		t.Fatalf("a record that does not exist was answered as held with an order: held=%v %+v", held, missing)
	}
}
