# Proposal

## Why

The reader cannot reach the directory he means. The project picker lists a directory's subdirectories, but pressing one registers it as the chat's project instead of walking into it, so a walk stops one level deep and the screen he lands on offers a new session and nothing else; and a picker that paginates shows 4 directories on a page (`dirBrowserOwnRows = 4` against a ten-row screen, `internal/ui/telegram/bot.go:2056-2091`), so a directory like `/` never shows `media` on the page he is given. He also cannot see which directory a screen is listing, and the way up is missing from the projects screen while the picker offers it dead at the filesystem root.

## What Changes

- A press on a directory control of the project picker draws the picker over that directory. Making a project of the directory the picker stands in stays the control it already is («Choose current directory»), so a walk costs one press per level and nothing about registering a project moves.
- A screen that lists a directory tree carries a longer column of its own: thirty rows instead of ten. The picker then shows 26 directories on a page (24 when it paginates), the file listing 30 or 29 (28 or 27 below the chat's project), and the projects screen 27 (25 paginated). Every other menu keeps ten rows.
- The projects screen paginates by that screen rule too. Today `GeneralPagination` hardcodes 5 items (`internal/ui/telegram/pagination.go:31-40`) while the requirement says the bound comes from the rows the screen's own controls do not need.
- Every directory screen names, in its body, the directory it is listing; a paginated screen names the range and the total it already names.
- The way up is carried wherever a parent directory exists: on the picker at every level (unchanged), on the projects screen (new), and on a file listing below the chat's project (unchanged). At the filesystem root it is absent rather than dead — today `filepath.Dir("/")` is `/`, so the control answers the directory the reader is already on.
- The file mode's boundary stays where the reader put it: at the chat's project root the file listing offers no directory above it (the rule `files-travel-between-the-chat-and-the-project` set).

## Capabilities

### New Capabilities

*(none — the behaviour belongs to two capabilities this repository already keeps.)*

### Modified Capabilities

- `telegram-bridge`: the project picker walks into a directory it lists; a directory screen names the directory it lists; the projects screen carries the way up and paginates at its own row budget.
- `telegram-ui-menu`: the row budget a directory walk carries, and the page size that comes out of it; a directory control of the picker is a walk, not a registration.

## Impact

- `internal/ui/telegram/bot.go` — `SendDirBrowserPage` (rows and body text), `projectListRows` (page size, the way up, the named root), `HandleNavAction` case `dir` (a press walks).
- `internal/ui/telegram/layout.go` — the row budget of a directory walk, beside `MaxRows`.
- `internal/ui/telegram/pagination.go` — the page sizes derived from that budget, and the projects screen's own pagination.
- `internal/ui/telegram/wire.go` and `internal/ui/telegram/layout.go` — the funnel reports against the budget of the screen that built the keyboard, so a directory walk does not fill the journal with over-budget lines.
- `internal/ui/telegram/file_listing.go` — the body names the directory it lists.
- `internal/ui/telegram/wording.go` — the words that name the directory a screen stands in.
- Tests in `internal/ui/telegram`: a new picker-walk test file; the row-budget numbers quoted by `directory_screen_one_walk_test.go`, `file_listing_page_test.go` and `pagination_test.go` move with the budget.
- The reader's daemon: the screens change only once the bridge is rebuilt and restarted — his step, not a row of this change.