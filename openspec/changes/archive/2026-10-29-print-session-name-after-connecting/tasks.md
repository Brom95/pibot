# Tasks

## 1. Manager: session entry lookup

- [x] 1.1 Add `Manager.SessionEntryByPath(path string) (*SessionEntry, error)` that reads session files, finds the entry matching `path`, and computes the `Active` flag from `activeSessionPaths()`; verify with a unit test using a fixture store directory.

## 2. Bot: session label helper and "session" callback

- [x] 2.1 Add `sessionLabelForPath(path string) string` helper in `internal/bot/bot.go` that calls `SessionEntryByPath` and formats the label via `sessionLabel`; verify it returns the expected label string for a known session path.
- [x] 2.2 In `startSession`, after sending the QA summary, send the session label as a new message; verify via `TestStartSessionSendsLastTwoQAEntries` (or a new test) that the session label message is sent after the QA summary.

## 3. Bot: "last working session" callback

- [x] 3.1 In `HandleCallbackQuery` "last" action, after `applyMenuCommands`, get the session path via `LastSession(chatID)` and send the session label as a new message if the path resolves; verify via a test that the label message is sent for the last session.

## 4. Bot: error message translation

- [x] 4.1 Replace the non-English error message in `startSession` with "Could not determine session. Select a session from the list."; verify the change compiles and the test `TestHandleCallbackQuerySessionResolvesKey` (or related) expects the English text.

## 5. Verification

- [x] 5.1 Run the full test suite and verify all tests pass, especially session-list and callback tests.

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Reinstall the daemon via `./install.sh` and verify the bot prints the session name in Telegram when continuing the last working session or after choosing a session from the projects screen.
