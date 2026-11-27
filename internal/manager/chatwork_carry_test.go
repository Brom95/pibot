package manager

// Row 1.3 of the-bridge-tools-carry-plain-names: the carry block is the sentence a session reads first, and it
// points at two calls by name. Nothing guarded those names before this test - which is why the rename is proved
// by pointing the source at an old call and reading the failure this test prints.
import (
	"strings"
	"testing"
)

func carriedWork() WorkAnswer {
	return WorkAnswer{
		HeldHere: true,
		Change: WorkChange{
			Name:         "the-bridge-tools-carry-plain-names",
			Closed:       1,
			Open:         2,
			Total:        3,
			Share:        33,
			HasChecklist: true,
			GoalState:    "active",
			GoalReason:   "the reader's word: name the tools plainly",
			Next:         &WorkRow{ID: "1.3", Title: "The sentences a session reads name the tools", Verify: "the test that pins the carry text fails first"},
		},
	}
}

// carriedWorkNoVerify is the same change with a next row that carries no Verify line - the shape pointed at the
// call that lists the rows which cannot be shut.
func carriedWorkNoVerify() WorkAnswer {
	one := carriedWork()
	one.Change.Next = &WorkRow{ID: "1.4", Title: "A row no measurement can shut"}
	return one
}

func TestCarryTextNamesTheCallsItPointsAt(t *testing.T) {
	withVerify := carriedWork().CarryText()
	if withVerify == "" {
		t.Fatal("the carry text is empty for a change that stands on an open row")
	}
	noVerify := carriedWorkNoVerify().CarryText()
	if noVerify == "" {
		t.Fatal("the carry text is empty for a change whose next row carries no Verify line")
	}
	flat := strings.ReplaceAll(withVerify+"\n"+noVerify, "\n", " | ")
	for _, want := range []string{"openspec_close {", "openspec_work { action: \"ready\""} {
		if !strings.Contains(flat, want) {
			t.Errorf("the carry text does not point at %q; it says: %s", want, flat)
		}
	}
	for _, retired := range []string{"openspec_row_close", "openspec_query", "openspec_install_state", "openspec_install_update", "agent_surface", "python_run", "service_journal", "restart_own_host", "start_next_session"} {
		if strings.Contains(flat, retired) {
			t.Errorf("the carry text still names %q, a call no unit registers; it says: %s", retired, flat)
		}
	}
}
