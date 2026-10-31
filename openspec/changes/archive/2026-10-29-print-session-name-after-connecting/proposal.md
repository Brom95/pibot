# Proposal

## Why

When a user connects to a session through Telegram — either by continuing the "last working session" from the main screen or by selecting a session from the projects screen — the bot replies with a generic message ("Session opened." / "Last working session started.") but does not show which session was connected. Users cannot confirm which session they are now working on without re-reading the session list.

## What Changes

- When a session is opened via the "session" callback (selecting from the projects screen), send a new message containing the session label (`🕐 <time> — <first message>`) after the existing QA summary.
- When a session is opened via the "last working session" callback, send a new message containing the session label.
- Replace the non-English (mixed Russian/Chinese) error message in `startSession` ("Не удалось确定 сessiю. 选择 sessiю从列表.") with an English message: "Could not determine session. Select a session from the list."

## Capabilities

### New Capabilities

- (none)

### Modified Capabilities

- `telegram-bridge`: adds requirements for printing the session label after connecting to a session via the start screen / projects screen, and updates the session-connection error message to English.

## Impact

- `internal/bot/bot.go`: `HandleCallbackQuery` ("last" and "session" actions), `startSession`, and a new helper `sessionLabelForPath`.
- `internal/pi/manager.go`: new `SessionEntryByPath(path string) (*SessionEntry, error)` method.
- `internal/bot/bot_test.go`: tests for the new session label message behavior.
