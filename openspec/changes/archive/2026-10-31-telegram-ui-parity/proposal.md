# Proposal

## Why

Two Telegram-UI behaviors that the specs already promise are simply not implemented: the sessions screen never presents the selected agent's commands, and Telegram's native "stop generation" button on rich-message drafts is ignored because the `stopped_message_generation` update is never parsed. On top of that, seven menu tests in `internal/bot` still assert the pre-menu UI (plain-text menus, `back:menu` callbacks, `◀ Назад` labels) and have failed on every run, which makes a green suite impossible and hides real regressions.

## What Changes

- Parse the `stopped_message_generation` update (`MessageGenerationStopped`: `chat`, `draft_id`, `message_thread_id`) and route it to the existing stop path (`pi.Abort` + command re-registration + acknowledgement), so the draft stop button stops a run exactly like `/stop` does.
- Preserve what the user already saw when a run is stopped: deliver the in-flight draft content as a real message, silently, before the acknowledgement, since a draft vanishes when the bot sends a message.
- Present the selected agent's commands on the sessions screen: one control per command routed through the existing `agentcmd` action, with descriptions shown on that screen, inside the inline-keyboard row limit.
- Realign seven stale menu tests with the shipped rich-menu UI (rich menu sends, `nav:*` callbacks, the `Status line ▸` submenu row, rich edits) and let the test transport capture the reply markup of rich sends. **Test-only, no behavior change.**
- Left untouched on purpose: start menu, project browser, detail menus, the ~30s buffer/draft cadence, and the notification policy in which only the run's final message notifies.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-message-streaming`: add a requirement for the native draft stop button — update parsing, chat resolution, content preservation, and the one-notifying-message rule for a stopped run.
- `telegram-bridge`: modify "Present agent commands in Telegram" so the sessions-screen contract is explicit (a control per command, descriptions on screen, row limit respected, unchanged when the agent exposes none).

## Impact

- `internal/telegram/types.go`: `TelegramUpdate` gains `stopped_message_generation`; new `MessageGenerationStopped` type.
- `internal/bot/bot.go`: dispatch for the new update kind; one stop path shared by `/stop`, the inline stop button and the draft stop button; draft content preserved on stop; `SendSessionList` / `sessionListKeyboard` present agent commands.
- `internal/bot/bot_test.go`: seven expectations realigned, test transport extended to record rich reply markup, new tests for the stop update and the sessions screen.
- No configuration, storage, dependency, or external API-surface changes.
