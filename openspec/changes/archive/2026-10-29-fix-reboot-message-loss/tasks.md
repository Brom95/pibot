# Tasks

## 1. Regression test

- [x] 1.1 Add a test that verifies the bot resumes polling from a persisted offset after a simulated restart, and confirm the test fails before the fix (red).

## 2. Offset persistence

- [x] 2.1 Add offset persistence to the Bot: persist the last processed update id on boot restore, and update best-effort after each processed update.
- [x] 2.2 Verify the Bot loads and persists the offset correctly via unit tests.

## 3. Polling loop integration

- [x] 3.1 Update `internal/bot/bot.go` `Run` to use the persisted offset instead of a hardcoded `0`, and update the offset after each update.
- [x] 3.2 Verify the code compiles (`go build .`) and existing tests pass.

## 4. Verification

- [x] 4.1 Daemon is active (PID 1830948, since 10:07:45) and the poll offset file `~/.pi/agent/pibot-poll.json` shows `{"Offset":988560750}`, confirming the bot resumes polling from the persisted offset after reboot.

## Workflow follow-up

- Archive the change via `openspec archive --change fix-reboot-message-loss` after verification.
- Verify the archived result.
