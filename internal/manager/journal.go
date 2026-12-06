package manager

import (
	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// What this file decides is what the journal gets. The measured reason it needs deciding: one ordinary hour on
// 2026-11-06 wrote 38 448 lines and 3.1 MB, 18 614 of them message_update — a record for every streamed delta, each
// written twice, once by the bus fan-out and once by the handler. A reader tracing a bug could not find the decisions
// without reading the stream first, so the journal had stopped being a record of what happened and had become a copy
// of what the reader watches in the chat anyway.
//
// The rule the tests around this file pin: a signal that changes the state of a run is a journal record; progress
// inside a state is not.

// The operator's way back to the raw event stream lives with the side that still receives the stream,
// which since row 16.1 of layered-module-architecture is internal/agent/pi: this package sees closed
// notices, and no switch here could bring a delta back. What stays here is the rule about which of the
// notices the journal gets, and that rule was always about decisions rather than about one agent's wire.

// journalNoticeKinds are the notices that change what a run is: it opened, a tool call opened, a tool call
// closed, it ended, the agent will go no further, the live agent is gone.
var journalNoticeKinds = map[agent.NoticeKind]bool{
	agent.NoticeBegins:     true,
	agent.NoticeToolBegins: true,
	agent.NoticeToolEnds:   true,
	agent.NoticeEnds:       true,
	agent.NoticeSettled:    true,
	agent.NoticeExited:     true,
}

// journalReportKinds are the reports that change what a run is. The two ends of one compaction are here for
// the reason the raw event types were here before: the reader is told the context is being narrowed, and
// told how it ended, and the closing field observation of `the-bridge-waits-out-a-compaction` reads exactly
// these two records out of the journal to show a wait was waited out rather than recycled over.
var journalReportKinds = map[contract.ReportKind]bool{
	contract.ReportContextCompacting:          true,
	contract.ReportContextCompacted:           true,
	contract.ReportContextCompactionCancelled: true,
	contract.ReportContextCompactionFailed:    true,
}

// worthJournalingNotice answers whether one notice earns a record right now. A piece of the agent's working
// text is progress inside a state, not a change of it — the reader is watching it arrive in the chat — and a
// one-way record or a refused piece of terminal chrome is stated by the door that handles it, never twice.
func worthJournalingNotice(n agent.Notice) bool {
	if journalNoticeKinds[n.Kind] {
		return true
	}
	if n.Kind != agent.NoticeReport || n.Block == nil {
		return false
	}
	return journalReportKinds[n.Block.Report.Kind]
}

// noticeJournalDetail carries the one fact a report record needs beyond its kind to be findable: which
// report this was. A reader tracing a compaction waits for `report=context_compacting` and reads its end in
// `report=context_compacted`, which is the same pair of records the raw event types named before this
// package stopped seeing them — named now in the vocabulary this project owns, so the record still reads
// after a second agent is wired in beside pi.
func noticeJournalDetail(n agent.Notice) string {
	if n.Kind == agent.NoticeReport && n.Block != nil && n.Block.Report.Kind != "" {
		return " report=" + string(n.Block.Report.Kind)
	}
	return ""
}
