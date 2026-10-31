# Tasks

## 1. Per-chat detail-level preferences

- [x] 1.1 Add a per-chat detail-level preference struct (thinking + toolAction, each off/summary/full) to the manager and expose get/set methods; verify with a unit test that set/get round-trips and that an unset chat returns the default.
- [x] 1.2 Persist the per-chat detail levels to a JSON file keyed by chatID and load it on manager start; verify with a test that a saved level survives a fresh manager instance.
- [x] 1.3 Add a start-screen settings entry and a submenu with `detail:thinking` and `detail:tools` callbacks, each offering off/summary/full; extend `Bot.HandleCallbackQuery` with a `detail:*` branch that stores the chosen level and confirms it; verify with a callback test that selecting a level updates the stored preference.

## 2. Capture intermediate agent events

- [x] 2.1 In `Session.handleEvent`, route assistant-message events (not just lifecycle events) to new `onToolAction` and `onThinking` bridge callbacks, extracting tool calls and `thinking` content blocks from `content`; verify with a unit test against a synthetic assistant event.
- [x] 2.2 Extend `Session.finish` to also surface thinking blocks already present in `ev["messages"]` when the thinking level is full; verify with a test that thinking is extracted from the turn's messages.

## 3. Deliver thinking as silent rich messages

- [x] 3.1 Implement thinking delivery in the bot: at `summary` emit a condensed summary, at `full` emit the thinking as a rich block (`RichBlockBlockQuotation`/`RichBlockExpandableBlockQuotation`, code as a `pre` block), split over-length content with `format.Chunk`, all with `disableNotification=true`; verify with a test that a long thinking block is split and that notifications are disabled.
- [x] 3.2 Gate thinking delivery on the per-chat level so `off` delivers nothing; verify with a test that `off` suppresses delivery.

## 4. Stream tool actions as silent messages

- [x] 4.1 Implement tool-action delivery: at `full` send one silent message per action, at `summary` send a single updating status (edited in place), split over-length content with `format.Chunk`, all silent; verify with a test that each action produces a silent, formatted message and that `off` delivers nothing.

## 5. Integration and verification

- [x] 5.1 Run `go build ./...` and the full test suite; verify it is green.
- [x] 5.2 Reinstall the daemon with `./install.sh` and confirm `systemctl --user is-active pibot.service` reports active.
- [x] 5.3 Smoke-test end-to-end: start an agent run with the detail level set to full and confirm the chat receives the `⏳` marker, silent tool-action messages, a silent thinking block, and the final answer with a notification; confirm restart restores the level. — _audit 2026-10-31: verified in live operation: detail levels steer the stream and persist across restarts (pibot-detail-levels.json, internal/pi/manager.go LoadDetailStore)._

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
