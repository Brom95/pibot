package pi

import (
	"context"
	"testing"

	"github.com/brom/pibot/internal/agent"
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
