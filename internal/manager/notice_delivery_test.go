package manager

import (
	"context"
	"github.com/brom/pibot/internal/contract"
	"testing"
	"time"
)

// drainReports reads what the output bus carried after a one-way record was handed to the
// session, stopping at the first moment the bus falls silent. One report is one event; a
// notice that reaches nothing is none, and a notice that pretends to be a run is three.
func drainReports(t *testing.T, out chan contract.Event) []contract.Event {
	t.Helper()
	var evs []contract.Event
	for {
		select {
		case ev := <-out:
			evs = append(evs, ev)
		case <-time.After(400 * time.Millisecond):
			return evs
		}
	}
}

func noticeEvent(method string) map[string]any {
	return map[string]any{"type": "extension_ui_request", "method": method, "message": "No open goals"}
}

func kindsOf(evs []contract.Event) []contract.EventKind {
	kinds := make([]contract.EventKind, 0, len(evs))
	for _, ev := range evs {
		kinds = append(kinds, ev.Kind)
	}
	return kinds
}

// TestAOneWayNoticeReachesAChatWithNoRunInFlight is the red-first regression test for the
// delivery door row 4.11 owed: an extension says something on a slash command, no run is in
// flight, and the emit path - which only knew how to put a block on an open draft - dropped
// the notice without a word. The notice must reach the output bus as a report of its own: one
// event, the concept inside it, the asking side words unchanged, and no run invented around it
// - a draft and a run end would make the bridge compose a live message and then say the run
// was interrupted before its answer finished, which is a sentence about something that never
// happened.
func TestAOneWayNoticeReachesAChatWithNoRunInFlight(t *testing.T) {
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{ConvID: convOf(73), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
	m.sessions[convOf(73)] = s

	s.feedHarnessEvent(noticeEvent("notify"))
	evs := drainReports(t, out)

	if len(evs) != 1 {
		t.Fatalf("a quiet chat was carried %d event(s) for a notice its agent said: %v", len(evs), kindsOf(evs))
	}
	ev := evs[0]
	if ev.Kind != contract.AgentReport {
		t.Fatalf("event kind = %v, want %v: a notice is not a run", ev.Kind, contract.AgentReport)
	}
	if ev.Conversation != contract.ConversationIDFromInt64(73) {
		t.Fatalf("the report is attributed to %q, want chat 73", ev.Conversation)
	}
	if ev.Run != "" {
		t.Fatalf("a notice with no run in flight claimed run %q", ev.Run)
	}
	block := ev.Block
	if block == nil {
		t.Fatalf("the report carried no block at all")
	}
	if block.Kind != contract.BlockReport || block.Report.Kind != contract.ReportAgentNotice {
		t.Fatalf("block kind = %v report kind = %v, want the agent notice concept", block.Kind, block.Report.Kind)
	}
	if block.Report.Detail != "No open goals" {
		t.Fatalf("the notice own words = %q, want them passed through unchanged", block.Report.Detail)
	}
	if block.Text != "" {
		t.Fatalf("a report block also spelled text %q, want the concept only", block.Text)
	}
	s.mu.Lock()
	draftID := s.draftID
	s.mu.Unlock()
	if draftID != "" {
		t.Fatalf("the notice left a draft %q open on a session that has no run", draftID)
	}
}

// TestAPublishedStatusStandsInTheCentreAndRidesNoMessage replaces the case that carried a published status onto
// the bus as a report. A status an extension publishes is drawn in the chat's status line, so an asking side that
// restates it every turn leaves one held part rather than a stack of messages, and clearing it leaves nothing (row
// 1.2 of the-status-an-extension-publishes-reaches-the-one-live-line).
func TestAPublishedStatusStandsInTheCentreAndRidesNoMessage(t *testing.T) {
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 32)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{ConvID: convOf(74), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
	m.sessions[convOf(74)] = s

	status := func(text string) map[string]any {
		return map[string]any{"type": "extension_ui_request", "method": "setStatus", "statusKey": "goal", "statusText": text}
	}
	s.feedHarnessEvent(status("working toward the objective"))
	s.feedHarnessEvent(status("working toward the objective"))
	s.feedHarnessEvent(status("reading the closed rows"))

	for _, ev := range drainReports(t, out) {
		if ev.Block != nil && ev.Block.Report.Kind == contract.ReportAgentStatus {
			t.Fatalf("a published status rode the output bus as a report (%q); it belongs to the status line", ev.Block.Report.Detail)
		}
	}

	held, err := m.PublishedStatus(context.Background(), convOf(74))
	if err != nil {
		t.Fatalf("the centre refused to answer the chat's published status: %v", err)
	}
	if len(held) != 1 {
		t.Fatalf("the chat holds %d published parts %+v after three records for one key, want one part that the restatements replaced", len(held), held)
	}
	if held[0].Key != "goal" || held[0].Text != "reading the closed rows" {
		t.Fatalf("the held part = %+v, want the key the record named and the text the last record said", held[0])
	}

	s.feedHarnessEvent(status(""))
	if held, err = m.PublishedStatus(context.Background(), convOf(74)); err != nil || len(held) != 0 {
		t.Fatalf("clearing the status left %+v behind (err %v), want nothing", held, err)
	}
}

// TestAOneWayNoticeRidesTheDraftOfTheRunInFlight guards the other side of the door: while a
// run is streaming, its notice joins the draft that run already opened as a run block, and the
// bridge is not asked to open a second message in the same chat or to open a draft of its own.
func TestAOneWayNoticeRidesTheDraftOfTheRunInFlight(t *testing.T) {
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 16)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{ConvID: convOf(75), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
	m.sessions[convOf(75)] = s
	s.startStream()
	s.mu.Lock()
	runDraft := s.draftID
	s.mu.Unlock()

	s.feedHarnessEvent(noticeEvent("notify"))
	evs := drainReports(t, out)

	starts := 0
	for _, ev := range evs {
		switch ev.Kind {
		case contract.RunStart:
			starts++
		case contract.RunBlock:
			if ev.Run != contract.RunRef(runDraft) {
				t.Fatalf("the notice was carried on draft %q, want the run own draft %q", ev.Run, runDraft)
			}
			if ev.Block == nil || ev.Block.Report.Kind != contract.ReportAgentNotice {
				t.Fatalf("the block on the run draft is not the notice concept: %+v", ev.Block)
			}
		case contract.RunEnd:
			t.Fatalf("the notice closed the draft of a run that is still going")
		case contract.AgentReport:
			t.Fatalf("the notice was carried twice: on the run draft and as a report of its own")
		}
	}
	if starts != 1 {
		t.Fatalf("the bridge was asked to open %d draft(s) while one was already open", starts)
	}
}

// TestAReportEventIsNotDeliveredAsARun guards the shape the row asked for: the centre carries a
// one-way word without inventing a run around it, because a run that ends without an answer is
// what makes an interface say a run was interrupted.
func TestAReportEventIsNotDeliveredAsARun(t *testing.T) {
	m := NewManager("", nil, "", 2)
	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	s := &Session{ConvID: convOf(76), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background()}
	m.sessions[convOf(76)] = s
	s.feedHarnessEvent(map[string]any{"type": "extension_ui_request", "method": "notify", "message": "a word said outside a run"})

	for _, ev := range drainReports(t, out) {
		if ev.Kind == contract.RunStart || ev.Kind == contract.RunEnd || ev.Kind == contract.RunError {
			t.Fatalf("a one-way word was delivered as %v: the chat never asked for a run", ev.Kind)
		}
	}
}
