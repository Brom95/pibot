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
	FilesPerPageUnpaginated = DirectoryMaxRows
	FilesPerPagePaginated   = DirectoryMaxRows - 2
)

// projectListOwnRows is how many rows the projects screen spends on controls of its own: add-project, the way up
// to the parent of the root it browses from (row 1.4 of the-directory-picker-walks-deeper-and-names-where-it-is),
// and the way back to the start menu. A screen browsing the filesystem root spends one less: there is no parent to
// go up to.
const projectListOwnRows = 3

// ProjectListPagination paginates the projects screen at the rows its own controls leave it, which is what the
// screen rule of telegram-ui-menu says the bound must come from. It used to take its page size from
// GeneralPagination's hardcoded five (the same file), a number no screen was measured against. ownRows is the count
// of the screen's own rows for the root it browses from.
func ProjectListPagination(total, page, ownRows int) (Pagination, int) {
	return DirectoryPagination(total, page, ownRows)
}

// DirectoryPageSizes answers how many entries a directory screen carries on one keyboard, given the rows that
// screen spends on its own controls. It is the screen rule of layout.go - one control per row - read against the
// directory budget (DirectoryMaxRows) with the screen's own rows counted in: a directory that fits the budget is one page, and past it the screen pays
// Prev and Next two rows more. Row 1.2 of one-directory-screen-for-files-and-projects puts both directory screens
// of the bridge under this one arithmetic, because they spend different rows on themselves: the project-choice
// browser on choose, create, up and back, the file listing on the row back to its parent, and only when it sits
// below the project the chat works in. Replaces FileListingPagination, which stated the same rule for one screen.
func DirectoryPageSizes(ownRows int) (int, int) {
	return DirectoryMaxRows - ownRows, DirectoryMaxRows - ownRows - 2
}

// DirectoryPagination paginates a directory screen at the page size its own rows leave, and answers that number
// with it, so a caller never copies a page size out of a comment.
func DirectoryPagination(total, page, ownRows int) (Pagination, int) {
	unpaginated, paginated := DirectoryPageSizes(ownRows)
	perPage := unpaginated
	if total > unpaginated {
		perPage = paginated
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
