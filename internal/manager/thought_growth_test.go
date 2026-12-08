package manager

import (
	"context"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// TestAGrowingThoughtIsCarriedToTheBusAtTheTransportSPace is the centre's half of the reader's request
// of 2026-12-08 («Пусть в стремящийся блок все доезжает быстро, можно в сыром виде»): the growth of an
// open thought crosses to the output bus as its own event — never as a RunBlock, which is the finished
// unit of output the buffer, the batch and the delivery account all read — at a pace the transport
// survives, and a chat that reads reasoning at the off level is shown no growth of it at all.
func TestAGrowingThoughtIsCarriedToTheBusAtTheTransportSPace(t *testing.T) {
	// A chat that reads reasoning at the off level receives no growth of it, while the finished block
	// keeps obeying the same level as before.
	off := NewManager("", nil, "", 2)
	off.SetDetailStore(detailStoreWith(t, DetailOff, DetailFull))
	offOut := make(chan contract.Event, 16)
	off.OutputBus().Subscribe(offOut)
	defer off.OutputBus().Unsubscribe(offOut)
	offS := &Session{ConvID: convOf(81), Dir: "/tmp", Status: "running", Manager: off, ctx: context.Background()}
	off.sessions[convOf(81)] = offS
	offS.draftID = "1"
	offS.feedNotice(agent.Notice{Kind: agent.NoticeThoughtGrows, Block: &contract.Block{Kind: contract.BlockThinking, Text: "a thought the chat never reads"}})
	if ev, ok := tryEvent(offOut); ok {
		t.Fatalf("a chat at the off level was handed %q of the thought it asked not to see: the growth obeys the same level as the finished block", ev.Kind)
	}

	// The full level: the first growth crosses to the bus as its own event carrying the raw text.
	m := NewManager("", nil, "", 2)
	m.SetDetailStore(detailStoreWith(t, DetailFull, DetailFull))
	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)
	s := &Session{ConvID: convOf(82), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
	m.sessions[convOf(82)] = s
	s.draftID = "1"
	grow := func(text string) {
		s.feedNotice(agent.Notice{Kind: agent.NoticeThoughtGrows, Block: &contract.Block{Kind: contract.BlockThinking, Text: text}})
	}

	grow("the first growth")
	ev := waitForEvent(t, out, "the first growth of the open thought never reached the bus")
	if ev.Kind == contract.RunBlock {
		t.Fatalf("the growth travelled as a RunBlock: a growth is not the finished unit of output, and the buffer, the batch and the delivery account must never read it as one")
	}
	if got := string(ev.Kind); got != "run_block_growth" {
		t.Fatalf("the growth travelled as %q, want the growth's own event kind", got)
	}
	if ev.Block == nil || ev.Block.Kind != contract.BlockThinking || ev.Block.Text != "the first growth" {
		t.Fatalf("the growth carried %+v, want the open thought's raw text in its own kind", ev.Block)
	}

	// Two growths faster than the transport's pace are one crossing: new text within the pace is
	// held, and text that did not change is held whatever the pace says.
	grow("the first growth keeps growing")
	grow("the first growth keeps growing")
	if ev, ok := tryEvent(out); ok {
		t.Fatalf("the second growth crossed within the transport's pace as %q: the hub would be fed a draft edit per delta, which is the noise the journal already paid for once", ev.Kind)
	}

	// After the pace, new text crosses again.
	s.mu.Lock()
	s.growthAt = time.Now().Add(-2 * time.Second)
	s.mu.Unlock()
	grow("new text after the pace")
	ev = waitForEvent(t, out, "new growth after the transport's pace never reached the bus")
	if ev.Block == nil || ev.Block.Text != "new text after the pace" {
		t.Fatalf("the crossing carried %+v, want the new text of the growth", ev.Block)
	}

	// The summary level shows the growth raw as well: the decorated summary stays the history's.
	m.SetDetailStore(detailStoreWith(t, DetailSummary, DetailFull))
	s.mu.Lock()
	s.growthAt = time.Now().Add(-2 * time.Second)
	s.mu.Unlock()
	grow("growth at the summary level")
	ev = waitForEvent(t, out, "the growth of a summary-level chat never reached the bus")
	if ev.Block == nil || ev.Block.Text != "growth at the summary level" {
		t.Fatalf("the summary-level crossing carried %+v, want the raw text the reader asked for", ev.Block)
	}
}

// tryEvent reads one event that is already on the bus without waiting for one: the hub delivers
// synchronously, so an event this centre emitted has arrived by the time the notice was fed.
func tryEvent(ch chan contract.Event) (contract.Event, bool) {
	select {
	case ev := <-ch:
		return ev, true
	default:
		return contract.Event{}, false
	}
}

// waitForEvent reads the next event off the bus, naming the fact it was waiting for in the failure.
func waitForEvent(t *testing.T, ch chan contract.Event, want string) contract.Event {
	t.Helper()
	select {
	case ev := <-ch:
		return ev
	case <-time.After(2 * time.Second):
		t.Fatalf("no event reached the output bus: %s", want)
	}
	return contract.Event{}
}
