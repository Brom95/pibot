package telegram

// Pagination holds pagination state for a list.
type Pagination struct {
	Page       int
	TotalPages int
}

// HasPagination returns true when more than one page is needed.
func (p Pagination) HasPagination() bool {
	return p.TotalPages > 1
}

// PaginationRows builds the paging controls of a list screen, one control per row: Prev when there is a page
// before this one, the optional action control (e.g. Manage), Next when there is a page after it. It used to
// answer a single Row holding all three side by side, which is what a row of a menu no longer is (change
// every-menu-redrawn-in-its-message, decision 4: the reader chose the column over packing).
func PaginationRows(p Pagination, pageCb func(page int) string, action *Button) []Row {
	rows := []Row{}
	if p.Page > 1 {
		rows = append(rows, Row{Button{"⬅", pageCb(p.Page - 1), false}})
	}
	if action != nil {
		rows = append(rows, Row{*action})
	}
	if p.Page < p.TotalPages {
		rows = append(rows, Row{Button{"➡", pageCb(p.Page + 1), false}})
	}
	return rows
}

// GeneralPagination computes pagination for general lists (threshold 5).
func GeneralPagination(total int, page int) Pagination {
	const perPage = 5
	if total <= perPage {
		return Pagination{Page: 1, TotalPages: 1}
	}
	pages := (total + perPage - 1) / perPage
	if page < 1 {
		page = 1
	}
	if page > pages {
		page = pages
	}
	return Pagination{Page: page, TotalPages: pages}
}

// The two page sizes of the sessions screen, derived from the screen rule this layer states: ten rows, one
// control each. New session, Manage and Back are the rows the screen spends before it shows a session, so a
// list that fits beside them is 7 sessions on one page; past that the screen pays Prev and Next two rows more
// and shows 5. Change every-menu-redrawn-in-its-message, decision 4, and the numbers a test quotes.
const (
	SessionsPerPageUnpaginated = MaxRows - 3
	SessionsPerPagePaginated   = MaxRows - 5
)

// SessionListPagination paginates the sessions list at the number of rows its screen has left for sessions, and
// answers that number with it: a list that fits beside the screen's own controls is one page of them, a longer
// list pays two rows for Prev and Next. The screen used to spend rows on a control per agent command as well,
// and the page size moved with how many commands the agent happened to report; the Master took those rows back
// for the sessions on 2026-11-14 (row 4.1 of the same change).
func SessionListPagination(total int, page int) (Pagination, int) {
	perPage := SessionsPerPageUnpaginated
	if total > perPage {
		perPage = SessionsPerPagePaginated
	}
	return PaginateSessions(total, page, perPage), perPage
}

// PaginateSessions paginates a list at a caller-chosen page size, so a screen can
// shrink how many entries it shows when the keyboard has other rows to fit. The
// page size is never less than one entry, and the page is clamped to a real page.
func PaginateSessions(total int, page int, perPage int) Pagination {
	if perPage < 1 {
		perPage = 1
	}
	if total <= perPage {
		return Pagination{Page: 1, TotalPages: 1}
	}
	pages := (total + perPage - 1) / perPage
	if page < 1 {
		page = 1
	}
	if page > pages {
		page = pages
	}
	return Pagination{Page: page, TotalPages: pages}
}

// FilesPerPageUnpaginated and FilesPerPagePaginated are the two page sizes of the file listing, derived from
// the same screen rule as the sessions screen: ten rows, one control each (layout.go). The file listing spends
// no row on anything of its own - no New, no Manage, no Back - so a listing that fits the budget is 10 entries
// on one page; past that the listing pays Prev and Next two rows more and shows 8. Row 2.2 of
// files-travel-between-the-chat-and-the-project, and the numbers a test quotes.
const (
	FilesPerPageUnpaginated = MaxRows
	FilesPerPagePaginated   = MaxRows - 2
)

// FileListingPagination paginates a file listing at the number of rows its screen has left for entries, and
// answers that number with it: a directory that fits the budget is one page, a wider one paginates. The rows the
// screen spends on its own controls are stated above, so the arithmetic lives in one place rather than as a
// number copied into the listing.
func FileListingPagination(total int, page int) (Pagination, int) {
	perPage := FilesPerPageUnpaginated
	if total > perPage {
		perPage = FilesPerPagePaginated
	}
	return PaginateSessions(total, page, perPage), perPage
}

// SessionListRows answers how many rows the sessions screen carries: New session, the sessions it shows, the
// paging controls when the list runs over, Manage, and the way back. It is the arithmetic behind the two page
// sizes above, stated where a test can check a screen against the budget without building one.
func SessionListRows(total int) int {
	p, perPage := SessionListPagination(total, 1)
	shown := total
	if shown > perPage {
		shown = perPage
	}
	rows := 1 + shown + 2 // New session, the sessions, Manage, Back
	if p.HasPagination() {
		rows += 2 // Prev and Next, each on its own row
	}
	return rows
}
