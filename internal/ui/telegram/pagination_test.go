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

func TestPaginationRowSinglePage(t *testing.T) {
	p := Pagination{Page: 1, TotalPages: 1}
	action := Button{"⚙", "manage", false}
	cb := func(pg int) string { return "p" + strconv.Itoa(pg) }
	row := PaginationRow(p, cb, &action)
	if len(row) != 1 || row[0].CallbackData != "manage" {
		t.Fatalf("expected 1 button (manage), got %v", row)
	}
}

func TestPaginationRowMultiplePages(t *testing.T) {
	p := Pagination{Page: 2, TotalPages: 3}
	action := Button{"⚙", "manage", false}
	cb := func(pg int) string { return "p" + strconv.Itoa(pg) }
	row := PaginationRow(p, cb, &action)
	// Should have: Prev, Manage, Next
	if len(row) != 3 {
		t.Fatalf("expected 3 buttons, got %d", len(row))
	}
	if row[0].Text != "⬅" || row[0].CallbackData != "p1" {
		t.Fatalf("expected Prev p1, got %v", row[0])
	}
	if row[2].Text != "➡" || row[2].CallbackData != "p3" {
		t.Fatalf("expected Next p3, got %v", row[2])
	}
}

func TestPaginationRowFirstPage(t *testing.T) {
	p := Pagination{Page: 1, TotalPages: 3}
	action := Button{"⚙", "manage", false}
	cb := func(pg int) string { return "p" + strconv.Itoa(pg) }
	row := PaginationRow(p, cb, &action)
	// Should have: Manage, Next (no Prev)
	if len(row) != 2 {
		t.Fatalf("expected 2 buttons on first page, got %d", len(row))
	}
	if row[0].CallbackData != "manage" {
		t.Fatalf("expected manage first on first page, got %v", row)
	}
	if row[1].Text != "➡" || row[1].CallbackData != "p2" {
		t.Fatalf("expected Next p2, got %v", row[1])
	}
}

func TestSessionListPagination(t *testing.T) {
	p := SessionListPagination(7, 1)
	if p.TotalPages != 2 {
		t.Fatalf("expected 2 pages for 7 sessions, got %d", p.TotalPages)
	}
	p2 := SessionListPagination(6, 1)
	if p2.TotalPages != 1 {
		t.Fatalf("expected 1 page for 6 sessions, got %d", p2.TotalPages)
	}
}

func TestSessionListRowsFitsLimit(t *testing.T) {
	// 7 sessions: paginated, 6 per page. Rows = New(1) + 6 sessions + pag(1) = 8.
	rows := SessionListRows(7, true)
	if rows != 8 {
		t.Fatalf("expected 8 rows for paginated 7 sessions, got %d", rows)
	}
	// 3 sessions: not paginated. Rows = New(1) + 3 sessions + Back(1) = 5.
	rows3 := SessionListRows(3, false)
	if rows3 != 5 {
		t.Fatalf("expected 5 rows for 3 sessions, got %d", rows3)
	}
}
