# Tasks

## 1. Setup: Telegram UI submodule

- [x] 1.1 Create `internal/telegram/ui/` module structure with `keyboard.go`, `navigation.go`, `pagination.go`, and `layout.go` files and verify the files are present
- [x] 1.2 Implement `keyboard.go` with a unified `buildInlineKeyboard(rows [][]Button) map[string]any` returning `map[string]any{"inline_keyboard": ...}` and verify it via a unit test

## 2. Navigation: unified callback scheme

- [x] 2.1 Implement `navigation.go` with the unified callback scheme (`nav:back:<screen>`, `nav:forward:<screen>:<id>`, `nav:page:<screen>:<id>:<n>`) and verify parsing works via a unit test
- [x] 2.2 Implement the navigation graph (start → projects → sessions → manage, start → detail) and verify the parent/forward mapping via a unit test

## 3. Pagination component

- [x] 3.1 Implement `pagination.go` with a pagination row builder for general lists (threshold 5) and verify it via a unit test
- [x] 3.2 Implement session-list pagination (2 per page when >3 sessions) and verify it fits within 5 rows via a unit test

## 4. Layout: Telegram 5×10 limit

- [x] 4.1 Implement `layout.go` with validation/wrapping to enforce ≤5 rows and ≤10 buttons per row and verify it via a unit test

## 5. Bot integration: consolidate keyboard builders

- [x] 5.1 Replace `StartScreenKeyboard`, `projectListKeyboard`, `sessionListKeyboard`, `detailMenuKeyboard`, and `manageMenuKeyboard` in `internal/bot/bot.go` with the unified submodule builders and verify the start screen and project list render correctly via `TestStartScreenKeyboardHasSettingsButton` and `TestSessionListKeyboardHasStartButton`
- [x] 5.2 Update `HandleCallbackQuery` to use the unified navigation scheme and verify navigation between start, projects, sessions, manage, and detail screens via `HandleCallbackQuery` tests

## 6. Session list layout refinement

- [x] 6.1 Ensure the session list has "New session" as the first button, sessions, a single pagination row (Prev / Next / Manage) when paginated, and a single back button to the project list, and verify the layout via a unit test
- [x] 6.2 Ensure the project list paginates at 5 items when exceeding 5 projects and has a single back button to the start menu, and verify via a unit test

## 7. Verification and tests

- [x] 7.1 Run the full `internal/bot` test suite and verify all keyboard and navigation tests pass
- [x] 7.2 Verify no inline keyboard overflows Telegram's 5×10 limit by inspecting the built keyboards for all screens via a validation test

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
