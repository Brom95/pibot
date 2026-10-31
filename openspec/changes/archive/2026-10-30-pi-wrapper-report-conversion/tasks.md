# Tasks

## 1. Add BlockReport to universal vocabulary

- [x] 1.1 Add `BlockReport BlockKind = "report"` to `internal/pi/vocabulary.go` and extend `Block` struct with optional report metadata (reason/text) if needed. Verify by compiling `internal/pi` and checking `BlockReport` is a valid kind.

## 2. Pi wrapper: convert native report events to manager-domain BlockReport

- [x] 2.1 Extend the pi wrapper translation layer (in `internal/pi/manager.go` event handling) to handle `compaction_start`: parse `reason`, convert to `BlockReport` text "Context compacted (reason: <reason>)". Verify by checking the emitted block kind is `BlockReport` and text matches.
- [x] 2.2 Handle `auto_retry_start`: parse `attempt` and `errorMessage`, convert to `BlockReport` text "Retrying (attempt N): <errorMessage>". Verify by checking the emitted block kind is `BlockReport` and text matches.
- [x] 2.3 Handle `summarization_retry_*` events: convert to `BlockReport` text describing the summarization retry state (scheduled/finished/attempt-start). Verify by checking the emitted block kind is `BlockReport`.

## 3. Manager: emit BlockReport via EmitRunBlock

- [x] 3.1 Ensure the manager emits `BlockReport` blocks via `EmitRunBlock` when the pi wrapper produces them. Verify by confirming `EmitRunBlock` handles `BlockReport` kind without dropping it.

## 4. Bot: render BlockReport as a status-style rich block

- [x] 4.1 Extend `internal/bot/bot.go` `StreamUpdateHandler` to handle `pi.BlockReport`, rendering it as a status-style rich block (distinct from thinking details, tool preformatted, and answer paragraph). Verify by streaming a run with a compaction/retry event and observing the report renders as a distinct status message in Telegram.

## 5. Verification and integration

- [x] 5.1 Run the full test suite (`go test ./internal/pi/ ./internal/bot/`) and verify all tests pass, including any new report-handling tests.
- [x] 5.2 Build and reinstall the daemon (`go build .`, `./install.sh`, `systemctl --user is-active pibot.service`), then verify mid-run reports (compaction/retry) surface in the bot during an agent run.

## Workflow follow-up

- Archive the change via `openspec archive --change pi-wrapper-report-conversion` after verification requirements are satisfied.
- Verify the archived result and sync specs.
