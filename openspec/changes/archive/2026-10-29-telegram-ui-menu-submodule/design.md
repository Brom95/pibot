# Design

## Context

The Telegram bot renders inline keyboards via ad-hoc builder functions in `internal/bot/bot.go`: `StartScreenKeyboard`, `projectListKeyboard`, `sessionListKeyboard`, `detailMenuKeyboard`, and `manageMenuKeyboard`. These return inconsistent types (some `[][]map[string]any`, some `map[string]any{"inline_keyboard": ...}`) and use inconsistent callback data schemes (`back:menu`, `back:projects`, `page:project:1`, `manage:projectDir`, `session:project:id`, `detail:menu`). Telegram inline keyboards are limited to 5 rows × 10 buttons. See proposal.md - Why for motivation.

## Goals / Non-Goals

**Goals:**
- Consolidate keyboard building into a unified `internal/telegram/ui/` submodule.
- Provide consistent pagination (threshold 5 for general lists; session list constrained to 2/page when >3 sessions).
- Unify the callback data scheme under `nav:back:<screen>`, `nav:forward:<screen>:<id>`, `nav:page:<screen>:<id>:<n>`.
- Ensure every keyboard fits Telegram's 5×10 limit via layout/wrap logic.

**Non-Goals:**
- Redesign the start screen buttons or add new top-level capabilities.
- Change the pi session store or manager APIs.
- Add new settings or agent command behavior beyond what exists.

## Decisions

### D1. Unified keyboard builder returns `map[string]any{"inline_keyboard": ...}`
All keyboard builders in `internal/telegram/ui/keyboard.go` return `map[string]any{"inline_keyboard": [][]map[string]any}` for consistency, replacing the mixed return types in `bot.go`.

### D2. Stateless navigation via unified callback scheme
Telegram callbacks are stateless, so navigation is a known graph: start → projects → sessions → manage, and start → detail. The unified scheme is:
- `nav:back:start` → start screen
- `nav:back:projects` → project list
- `nav:forward:sessions:<projectDir>` → session list
- `nav:forward:manage:<projectDir>` → manage menu
- `nav:forward:detail` → detail menu
- `nav:page:sessions:<projectDir>:<n>` → session page n
- `nav:action:session:<projectDir>:<id>` → switch session

### D3. Pagination component with threshold 5, session list at 2/page
`internal/telegram/ui/pagination.go` provides a pagination row builder. General lists paginate at 5 items. The session list, due to 3 fixed rows (New session, pagination row, back), paginates at 2 sessions per page when >3 sessions, fitting 5 rows total. The pagination row is `[⬅ Prev] [⚙ Manage] [Next ➡]` with no separate page indicator button; page context is implied by Prev/Next availability.

### D4. Layout wrapper enforces 5×10 limit
`internal/telegram/ui/layout.go` validates or wraps keyboard rows to ensure ≤5 rows and ≤10 buttons per row, returning an error or wrapping if exceeded.

## Risks / Trade-offs

- [Session list pagination at 2/page is aggressive for UX] → Mitigation: sessions are short identifiers; page turns are common but cheap. Acceptable trade-off for the 5-row constraint.
- [Unified callback scheme requires migrating existing tests] → Mitigation: update `bot_test.go` callback assertions to the new scheme.

## Migration Plan

- Update `internal/bot/bot.go` to use `internal/telegram/ui/` builders and the unified callback scheme.
- Update `internal/bot/bot_test.go` for new keyboard structures and callback data.
- Rollback is code revert; no data migration.

## Open Questions

- None.
