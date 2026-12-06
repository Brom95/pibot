package telegram

// Row 2.4 of the-self-restart-wake-up-opens-its-session: an ordered hand-off has two answers, and the reader
// gets the one the centre measured. The claim about a new session is kept for the case where a record of its own
// was opened; when the successor goes on reading the record that ordered it, the line says that.

import (
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

func TestTheTwoAnswersOfAnOrderedHandOffSayDifferentThings(t *testing.T) {
	opened := ReportLine(contract.ReportInfo{Kind: contract.ReportSessionHandoffOpened, Detail: "/store/fresh-record.jsonl"})
	continued := ReportLine(contract.ReportInfo{Kind: contract.ReportSessionHandoffContinued, Detail: "/store/ordering-record.jsonl"})
	if opened == "" || continued == "" {
		t.Fatalf("one of the two answers has no sentence: opened=%q continued=%q", opened, continued)
	}
	if opened == continued {
		t.Fatalf("the two answers of a hand-off say the same thing: %q", opened)
	}
	if !strings.Contains(continued, "the same session record") {
		t.Fatalf("the continued answer does not say the successor reads the same record: %q", continued)
	}
	if strings.Contains(continued, "in a new session") {
		t.Fatalf("the continued answer still promises a new session: %q", continued)
	}
	if !strings.Contains(continued, "/store/ordering-record.jsonl") || !strings.Contains(opened, "/store/fresh-record.jsonl") {
		t.Fatalf("the record the successor works in never reached the reader: opened=%q continued=%q", opened, continued)
	}
}
