# Tasks

## 1. ChatState and Manager additions

- [x] 1.1 Add per-chat element visibility and position fields to ChatState in pi/manager.go (StatusLineShowSession, StatusLinePositionState/Project/Context/Tokens/Session) and update JSON serialization/parsing, verifying manager_test.go compiles and state persists.
- [x] 1.2 Add SessionName(chatID) method to Manager returning the session's first user message truncated to 40 symbols, verifying via manager_test.go that it returns the correct truncated text.

## 2. Statusline rendering (header + footer blocks)

- [x] 2.1 Refactor statusLineBlock() in bot.go to return header and footer statusline blocks based on per-chat element position and visibility config, verifying the function assembles blocks correctly with unit tests.
- [x] 2.2 Update statusline block assembly in draft start, interim stream, and finalise handlers to insert header block at start and footer block at end of message blocks, verifying via bot_test.go that block order is header, content, footer.

## 3. Telegram UI callbacks and menus

- [x] 3.1 Add new navigation callbacks in telegram/ui/navigation.go: StatuslineSubmenuActionCallback(elem), StatuslinePositionActionCallback(elem, position), StatuslineVisibilityActionCallback(elem, on), verifying navigation_test.go covers them.
- [x] 3.2 Update bot.go statusline menu to show element submenu buttons (State ▸, Project ▸, Context ▸, Tokens ▸, Session ▸) and element submenu screens with position and visibility toggles, verifying the menus render with correct keyboard layout.
- [x] 3.3 Add callback handlers in bot.go for statusline submenu open, position toggle, and visibility toggle, updating ChatState accordingly and verifying via bot_test.go that handlers persist state correctly.

## 4. Verification and documentation

- [x] 4.1 Run the full test suite (bot_test.go, manager_test.go, navigation_test.go) and verify all statusline-related tests pass.
- [x] 4.2 Rebuild and reinstall the daemon via ./install.sh and verify systemctl --user is-active pibot.service returns active.

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied (openspec archive --change statusline-session-name-and-header-support).
- Verify the archived result.
