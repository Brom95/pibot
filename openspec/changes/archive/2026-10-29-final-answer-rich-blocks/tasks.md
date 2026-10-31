# Tasks

## 1. Final answer delivery via rich blocks

- [x] 1.1 Update StreamFinaliseHandler in internal/bot/bot.go to convert the final answer via richBlocksFromMarkdown and deliver it via SendRich with notifications enabled, guarding on non-empty blocks, and verify the change compiles (go build .).
- [x] 1.2 Verify richBlocksFromMarkdown handles empty answers without sending an empty message by confirming the guard matches finalizeDraft's `len(blocks) == 0` behavior.

## 2. Dead entities code cleanup

- [x] 2.1 Remove `SendEntities` from `internal/bot/bot.go`, `SendMessageEntities` from `internal/telegram/client.go`, and the entities converter files (`entities.go`, `entities_test.go`, `inline_test.go`), and verify the project compiles (`go build .`).

## 3. Verification

- [x] 3.1 Reinstall the daemon via ./install.sh and verify systemctl --user is-active pibot.service is active.
- [x] 3.2 Send a rich-text message (headings, bold, lists, code blocks, paragraphs) through the bot and verify it renders as native Telegram rich blocks (paragraph blocks, heading blocks, preformatted code blocks) rather than plain-text entities.

## Workflow follow-up

- Archive the change via openspec archive after verification.
- Verify the archived result.
