# Tasks

## 1. Red tests for the native draft stop button

- [x] 1.1 Add `TestStoppedGenerationUpdateStopsRun` in `internal/bot/bot_test.go`: feed `HandleUpdate` an update carrying `stopped_message_generation` for a chat that has a tracked draft and expect the agent run to be aborted (harness `abortCalls`) and the stop acknowledgement to be sent. Confirm it fails before any production change.
- [x] 1.2 Add `TestStoppedGenerationResolvesChatFromDraftID`: the update's `draft_id` matches the tracked draft while `chat.id` is an unrelated identity, and the run for the draft's chat is the one stopped. Confirm red.
- [x] 1.3 Add `TestStoppedGenerationIgnoresUnmatchedRequest`: neither `draft_id` nor `chat.id` matches a tracked draft and more than one draft is tracked - no run is aborted and no message is sent. Confirm red.
- [x] 1.4 Add `TestStoppedGenerationPreservesSeenContent`: a draft with pending interim blocks in `bufferStates` and a `heldAnswer` - after the stop the interim blocks arrive as a real rich message and the held answer arrives as its own message, both without notifications. Confirm red.
- [x] 1.5 Add `TestStoppedRunNotifiesOnce`: the stop acknowledgement is the only notifying delivery of the stopped run, and the run's closing delivery (`stopReason == "aborted"`, and the error path) arrives without a notification. Confirm red.
- [x] 1.6 Add a transport decoding test in `internal/telegram/client_test.go`: a `stopped_message_generation` payload whose `draft_id` arrives as a string and one where it arrives as a number both decode to the same value. Confirm red.

## 2. Parse the update

- [x] 2.1 Add `MessageGenerationStopped` (chat, draft id, optional message thread id) to `internal/telegram/types.go` and `StoppedGeneration` to `TelegramUpdate`, with the tolerant draft-id decoder from design D1.

## 3. One stop path that preserves content and notifies once

- [x] 3.1 Dispatch the new update kind in `Bot.HandleUpdate` and resolve the target chat with the D2 order (draft id -> tracked chat -> unique tracked draft -> ignore with a log). Private chats and the allowed-user rule keep applying.
- [x] 3.2 Extend `stopRun` into the shared path: preserve first (flush the pending buffer via `sendBufferIfActive` and deliver `heldAnswer` via `sendAnswerBlocks`, both silent), then `pi.Abort`, then re-register menu commands, then acknowledge. `/stop` and the `stop:` callback keep routing to the same function.
- [x] 3.3 Add the per-chat user-stopped marker consumed once, consulted by `StreamFinaliseHandler` (including `stopReason == "aborted"`) and `StreamErrorHandler`, so a stopped run's closing delivery is silent and the acknowledgement is its only notifying message.

## 4. Agent commands on the sessions screen

- [x] 4.1 Keep `TestSessionListKeyboardIncludesAgentCommands` as the red test for the spec'd behavior, and add `TestSendSessionListDescribesAgentCommands` asserting the screen text lists each command with its description. Confirm both red.
- [x] 4.2 Give `sessionListKeyboard` the agent commands as a parameter and place them after the `➕ New session` row, packed per `ui.MaxButtonsPerRow`, before session rows and the back row, with each control carrying the existing `agentcmd` action.
- [x] 4.3 Shrink session pagination when commands are present so the keyboard stays within `ui.MaxRows`, and omit command controls rather than emit a keyboard `ui.Validate` would reject.
- [x] 4.4 Fetch `pi.AgentCommands` in `SendSessionList` (and the sessions navigation path) and render the commands with their descriptions in the screen text; keep the plain sessions screen when the agent exposes none.

## 5. Realign the stale menu tests (test-only)

- [x] 5.1 Record the reply markup of rich sends and rich edits in `richCapture`, and make `failingSendTransport` fail rich sends too, so the error-propagation test still exercises the path.
- [x] 5.2 Update `TestHandleUpdateReturnsErrorOnSendFailure` and `TestHandleUpdateStartSendsHelpReply`: `/start` delivers a rich menu message with its keyboard, and a failing send still propagates.
- [x] 5.3 Update `TestHandleCallbackQueryProjectsOpensBrowser` and `TestSendProjectListIncludesAddButton` to the browser's rich delivery: the "Select project:" rich message carries the project rows and the `🆕 Add project` control.
- [x] 5.4 Update `TestHandleCallbackQueryUnknownSessionKey` to the message the implementation actually sends for an unresolvable session key.
- [x] 5.5 Update `TestDetailMenuBackReturnsToMainMenu` to the shipped detail menu rows, including the `Status line ▸` submenu row and the `nav:back:start` back control.
- [x] 5.6 Update `TestDetailMenuBackToStartMenuEditsTelegramSafeText` to the rich edit the back navigation performs now (rich paragraph blocks, formatting carried by rich text instead of MarkdownV2 escapes).

## 6. Verification

- [x] 6.1 Run `go test ./internal/bot/` and confirm the eight previously failing tests now pass, then `go test ./...` and confirm no other package regressed against the pre-change baseline.
- [x] 6.2 Rebuild and redeploy the daemon with `./install.sh`, then confirm `systemctl --user is-active pibot.service` reports `active`.

## Workflow follow-up

- Archive this change: `openspec archive --change telegram-ui-parity`.
- Archive the two finished-but-unarchived changes: restructure `stream-30s-buffer-message`'s delta from `ADDED` to `MODIFIED` for the requirements that already exist in the main spec (the CLI warns that archive would refuse the `ADDED` form), then archive `stream-30s-buffer-message` and `fix-add-project-dir-browser`.
- Commit the work that has been sitting uncommitted since `4563c97` (implementation, `internal/telegram/ui/`, `go.sum`, archived changes) and keep `.pi/skills/` under version control while leaving the rest of `.pi/` ignored.
