# Design

## Context

See proposal.md — Why. The two directory screens already share one walk (`directoryEntries` in `internal/ui/telegram/file_listing.go`) and one page arithmetic (`DirectoryPageSizes` in `internal/ui/telegram/pagination.go`), both landed by `one-directory-screen-for-files-and-projects` today. What is missing is not the walk but three facts about it: what a directory press does, how long a screen is allowed to be, and whether the screen says where it is. The keyboard funnel `Assemble` (`internal/ui/telegram/wire.go:56-90`) is the one place a keyboard's shape is measured, and it measures every keyboard against one number, `MaxRows`.

## Goals / Non-Goals

**Goals**: a walk that reaches any directory in one press per level; pages large enough that a directory like `/` shows `media`; a screen that says which directory it lists; the way up present wherever a parent exists and absent where none does.

**Non-goals**: a different picker for files and projects (the merge of 2026-11-19 stands); changing the file mode's containment rule (the reader's own boundary from `files-travel-between-the-chat-and-the-project`); touching the sessions screen or any menu's row budget; a browser that shows a tree at once.

## Decisions

### 1. A directory press walks; making a project stays its own control

`HandleNavAction` case `dir` today resolves the key and calls `sessions.SetRegistered` plus `SendSessionList` (`internal/ui/telegram/bot.go:2426-2436`), so a directory control is a registration and the reader lands on a session list. It becomes `SendDirBrowser(over that directory)`. Registering stays exactly where it already is: `ChooseDirActionCallback` names the directory the screen stands in, and it is one press after the walk arrives there.

Rejected: a second control beside every directory (one for walking, one for registering) — it doubles the rows a directory costs and halves the page, which is the opposite of decision 3. Rejected: a long-press or a modifier — Telegram's inline keyboard offers one press.

### 2. The row budget of a directory walk is its own number, thirty

`MaxRows = 10` stays the budget of a menu. `DirectoryMaxRows = 30` joins it in `layout.go`, and `DirectoryPageSizes(ownRows)` derives from it: the picker spends 4 rows of its own (choose, create, up, back) and paginates at 24; a file listing spends 0 at its project root and 1 below it, and paginates at 28 or 27; the projects screen spends 3 (add, up, back) and paginates at 25. The picker's own-rows count already exists as `dirBrowserOwnRows` and stays.

Why thirty and not more: Telegram states no row count for an inline keyboard. This repository's own reading of the `InlineKeyboardMarkup` type page (2026-11-14, quoted in `layout.go`) says the same, and that page's address answers Page not found when read again on 2026-11-20, while the Bot API index of Bot API 10.4 (2026-11-09) was fetched and truncated before its keyboard section, so the row-count claim is not re-verified today. What the machine's search did return on 2026-11-20 — three independent pages, thedevs.org, a GitHub issue, latenode.com — is a soft limit of about 100 buttons in one keyboard. Thirty rows, one control each, is under that figure with room for the screen's own controls, and a page of 24-28 rows is still one screen the reader scans.

Rejected: raising `MaxRows` for every screen. The sessions screen would then carry 24 sessions per page and the start and detail menus would be measured against a budget they never approach; the tests that quote 5 and 7 sessions per page would move for no reason the reader asked for.

### 3. The funnel measures a keyboard against the budget of the screen that built it

`Validate(rows)` and `Assemble(rows, check)` gain a trailing variadic budget (`Validate(rows, budget...)`, `Assemble(rows, check, budget...)`) so the 25 existing call sites stay as they are, `b.keyboard(rows)` keeps reporting menus against `MaxRows`, and `b.directoryKeyboard(rows)` — used by the picker, the file listing and the projects screen — reports against `DirectoryMaxRows`. The report line names the budget it measured against.

Rejected: leaving directory keyboards over `MaxRows`. Every directory draw would print a `keyboard_shape` report, and a report that is always wrong is a report nobody reads — this journal is the reader's tool for finding a dead button, and noise there costs him.

Rejected: threading a budget through `drawMenuScreen`, `SendRichMenu` and `editMenuScreen`. The budget belongs to the funnel that measures the shape, not to every screen draw that carries rows to it.

### 4. The projects screen paginates by the same arithmetic

`GeneralPagination`'s `const perPage = 5` is replaced by the screen rule: `ProjectListPagination(total, page)` at `DirectoryPageSizes(3)`. The requirement `Render project list with pagination` says the bound comes from the screen's own controls, and `bot.go:2126` had been ignoring it with a number written into the pagination code.

### 5. A directory screen says where it stands

One wording code — `DirAt` (`Code "directory-at"`), text `Directory: %s` — is prefixed to the body of the picker, the file listing and the projects screen (which names the root it browses from rather than a directory it lists). The path itself is not translated: only the two words in front of it come from the wording table. The existing page-range sentence (`… 1-24 of 187`) stays where it is, after the path.

### 6. The way up is a fact about the directory, not about the screen

`parentOfListing` already answers (parent, offered). The picker gets the same question: offer the row when `filepath.Dir(clean(dir)) != clean(dir)`, so at `/` the control is absent instead of answering `/` again. The projects screen gains the row `⬀ ../` whose press opens the picker over `filepath.Dir(root)` — the reach the reader wanted when he tried to get above his configured root and could not.

Rejected: a browse control on the sessions screen. That screen names a project the reader already chose; with the picker's walk fixed and the projects screen carrying the way up, the path back out is two presses and no new control is needed.

## Risks / Trade-offs

- A reader who used a directory press as a shortcut to register a subdirectory now needs two presses. That is the reader's own complaint, and the control that registers stays where it was.
- A 30-row keyboard is a taller message on a phone. The paging controls are unchanged, so walking is still press-and-read; nothing is dropped from a directory to make the number work.
- `telegram-bridge` and `telegram-ui-menu` both describe the picker. This change modifies the requirement in each that speaks about a directory press, so the two cannot drift into opposite answers.

## Open questions

None blocking the rows. The number 30 is the reader's to move: it is one constant in `layout.go`, and the page sizes are derived from it rather than repeated.