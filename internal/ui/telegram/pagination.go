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

// PaginationRow builds a pagination row with Prev, Next, and an optional
// action button (e.g. Manage). When page==1, Prev is omitted; when
// page==TotalPages, Next is omitted.
func PaginationRow(p Pagination, pageCb func(page int) string, action *Button) Row {
	row := Row{}
	if p.Page > 1 {
		row = append(row, Button{"⬅", pageCb(p.Page - 1), false})
	}
	if action != nil {
		row = append(row, *action)
	}
	if p.Page < p.TotalPages {
		row = append(row, Button{"➡", pageCb(p.Page + 1), false})
	}
	return row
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

// SessionListPagination computes pagination for the session list.
// The session list has 2 fixed rows (New session, pagination controls), so it paginates
// at 6 sessions per page when there are more than 6 sessions, fitting
// within Telegram's 8-row inline keyboard limit: New session + 6 sessions + pagination row = 8 rows.
func SessionListPagination(total int, page int) Pagination {
	return PaginateSessions(total, page, 6)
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

// SessionListRows computes the total rows needed for a session list screen.
// Rows: New session (1) + sessions shown + controls (1); pagination row replaces Back when paginated.
func SessionListRows(total int, paginated bool) int {
	sessionsShown := total
	if paginated {
		sessionsShown = 6
	}
	rows := 1 + sessionsShown // New session + sessions
	if paginated {
		rows += 1 // pagination row (includes Back)
	} else {
		rows += 1 // Back
	}
	return rows
}
