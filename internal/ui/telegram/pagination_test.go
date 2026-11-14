package telegram

import (
	strconv "strconv"
	"testing"
)

func TestGeneralPaginationSmallList(t *testing.T) {
	p := GeneralPagination(3, 1)
	if p.TotalPages != 1 || p.Page != 1 {
		t.Fatalf("expected 1 page, got %v", p)
	}
	if p.HasPagination() {
		t.Fatal("expected no pagination for small list")
	}
}

func TestGeneralPaginationLargeList(t *testing.T) {
	p := GeneralPagination(11, 1)
	if p.TotalPages != 3 {
		t.Fatalf("expected 3 pages, got %d", p.TotalPages)
	}
	if !p.HasPagination() {
		t.Fatal("expected pagination for large list")
	}
}

// The three tests below are the paging shape of a column: `PaginationRows` answers rows, and every row it
// answers carries one control. It used to answer one Row holding Prev, the action control and Next side by
// side, which is the packing the reader chose the column over (change every-menu-redrawn-in-its-message).

func TestPaginationRowsSinglePage(t *testing.T) {
	p := Pagination{Page: 1, TotalPages: 1}
	action := Button{"⚙", "manage", false}
	cb := func(pg int) string { return "p" + strconv.Itoa(pg) }
	rows := PaginationRows(p, cb, &action)
	if len(rows) != 1 || len(rows[0]) != 1 || rows[0][0].CallbackData != "manage" {
		t.Fatalf("expected one row holding the action control, got %v", rows)
	}
}

func TestPaginationRowsMiddlePage(t *testing.T) {
	p := Pagination{Page: 2, TotalPages: 3}
	action := Button{"⚙", "manage", false}
	cb := func(pg int) string { return "p" + strconv.Itoa(pg) }
	rows := PaginationRows(p, cb, &action)
	// Prev, the action control, Next: three rows of one control each, in that order.
	if len(rows) != 3 {
		t.Fatalf("expected 3 rows, got %v", rows)
	}
	for i, row := range rows {
		if len(row) != 1 {
			t.Fatalf("row %d carries %d controls, a menu row carries %d", i, len(row), MaxButtonsPerRow)
		}
	}
	if rows[0][0].Text != "⬅" || rows[0][0].CallbackData != "p1" {
		t.Fatalf("expected Prev p1, got %v", rows[0])
	}
	if rows[1][0].CallbackData != "manage" {
		t.Fatalf("expected the action control on its own row, got %v", rows[1])
	}
	if rows[2][0].Text != "➡" || rows[2][0].CallbackData != "p3" {
		t.Fatalf("expected Next p3, got %v", rows[2])
	}
}

func TestPaginationRowsFirstPage(t *testing.T) {
	p := Pagination{Page: 1, TotalPages: 3}
	action := Button{"⚙", "manage", false}
	cb := func(pg int) string { return "p" + strconv.Itoa(pg) }
	rows := PaginationRows(p, cb, &action)
	// The action control and Next, each on its own row; there is no page before this one to go back to.
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows on the first page, got %v", rows)
	}
	if rows[0][0].CallbackData != "manage" {
		t.Fatalf("expected the action control first, got %v", rows[0])
	}
	if rows[1][0].Text != "➡" || rows[1][0].CallbackData != "p2" {
		t.Fatalf("expected Next p2, got %v", rows[1])
	}
}

// TestSessionsPerPageIsWhatTheScreenLeavesRoomFor states the two page sizes of the sessions screen, which are
// the row budget spent by the screen's own controls first: 7 sessions sit beside New session, Manage and Back
// inside ten rows, and a list that runs over pays Prev and Next two rows more, so it shows 5. The numbers are
// the ones the spec scenario of telegram-ui-menu quotes, and change every-menu-redrawn-in-its-message decision
// 4 records why the bound moved: the rows the agent's command controls used to pack are the sessions' now.
func TestSessionsPerPageIsWhatTheScreenLeavesRoomFor(t *testing.T) {
	if SessionsPerPageUnpaginated != 7 || SessionsPerPagePaginated != 5 {
		t.Fatalf("the sessions screen shows %d sessions per page and %d once it paginates, want 7 and 5 (MaxRows %d less New session, Manage, Back, and Prev and Next)",
			SessionsPerPageUnpaginated, SessionsPerPagePaginated, MaxRows)
	}
	// Seven fit beside the screen's own controls, so a project with seven sessions gets one page.
	p, perPage := SessionListPagination(7, 1)
	if p.TotalPages != 1 || perPage != 7 {
		t.Fatalf("7 sessions answered %d page(s) at %d per page, want 1 page at 7", p.TotalPages, perPage)
	}
	// Eight run over, and the screen pays for paging out of the sessions it shows.
	p2, perPage2 := SessionListPagination(8, 1)
	if p2.TotalPages != 2 || perPage2 != 5 {
		t.Fatalf("8 sessions answered %d page(s) at %d per page, want 2 pages at 5", p2.TotalPages, perPage2)
	}
}

// TestSessionListRowsStaysInsideTheBudget checks the screen arithmetic against the screen rule itself, at the
// page sizes above and at both sides of the threshold.
func TestSessionListRowsStaysInsideTheBudget(t *testing.T) {
	for _, total := range []int{0, 1, 3, 7, 8, 30} {
		rows := SessionListRows(total)
		if rows > MaxRows {
			t.Errorf("a sessions screen of %d sessions carries %d rows, the budget is %d", total, rows, MaxRows)
		}
	}
	if rows := SessionListRows(7); rows != 10 {
		t.Errorf("a one-page sessions screen of 7 sessions carries %d rows, want 10: New session, 7 sessions, Manage, Back", rows)
	}
	if rows := SessionListRows(8); rows != 10 {
		t.Errorf("a paginated sessions screen carries %d rows, want 10: New session, 5 sessions, Prev, Next, Manage, Back", rows)
	}
}
