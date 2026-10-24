# Tasks

## 1. Global detail levels

- [ ] 1.1 Refactor `DetailLevels`/`DetailStore` to a single global level pair instead of a per-chat map (`internal/pi/detail.go`).
- [ ] 1.2 Update `Manager.DetailLevels` / `SetDetailLevel` to operate on the global value (`internal/pi/manager.go`).
- [ ] 1.3 Update the JSON persistence shape (single object instead of per-chat map) and migrate existing file.
- [ ] 1.4 Update the start-screen settings menu to one global level per stream (`internal/bot/bot.go`).
- [ ] 1.5 Update `detail_store_test` / manager tests for the global value.

## 2. Steering (queue for undeliverable prompts)

- [ ] 2.1 Queue a prompt when the agent is already running (existing FIFO preserved) (`internal/pi/manager.go`).
- [ ] 2.2 Queue a prompt when `s.Client.Send` fails instead of returning an error.
- [ ] 2.3 Drain the queue in order on `agent_end` / `finish`, removing a prompt only after a successful send.
- [ ] 2.4 Add tests: queue-while-busy, queue-on-send-failure, ordered drain (`internal/pi/manager_test.go`).

## 3. Stream: delivery seam in the manager

- [ ] 3.1 Add per-run stream callbacks to `Manager`/`Session`: start, update, finalise; retire the per-event tool/thinking handlers for streaming (`internal/pi/manager.go`).
- [ ] 3.2 Wire `handleEvent` (agent_start → start), `onToolExecutionStart` (tool action → update), `finish` (answer → finalise) to the new callbacks.
- [ ] 3.3 Draft-id lifecycle: assign a unique non-zero `draft_id` per run, reused across updates, finalised with the same id.
- [ ] 3.4 Add manager tests for the stream callback lifecycle.
- [ ] 3.5 Add a test for `extractAssistantText`/`finish` → `onFinal` so a real
      final answer is not missed (currently the extraction path is untested);
      confirm the `agent_end` event's assistant text is captured.

## 4. Stream: Telegram bot implementation

- [ ] 4.1 Implement `SendRichMessageDraft`/`SendRichMessage` helpers and the start/update/finalise handlers in `Bot` (`internal/bot/bot.go`).
- [ ] 4.2 Build `rich_message` blocks: `<tg-thinking>` at start, `Preformatted` for tool actions, `BlockQuotation` for thinking, final answer appended on finalise.
- [ ] 4.3 Guard the path to private chats; fall back to the plain message path otherwise.
- [ ] 4.4 Add bot tests for the stream handlers (same `draft_id`, finalise appends answer).

## 5. Remove busy status markers

- [ ] 5.1 Remove `MarkBusy` / the `busyHandler` busy-marker delivery (`internal/bot/bot.go`).
- [ ] 5.2 Confirm the streamed draft is the sole in-progress indicator; update any tests referencing `⏳`/`✅`.

## 6. Spec sync + validation

- [ ] 6.1 Delta-sync the new specs into `openspec/specs/` (`openspec sync` or manual), keeping `telegram-bridge` delta.
- [ ] 6.2 Run `openspec validate --change chat-detail-streaming-v2` until it passes.
- [ ] 6.3 Build and run the test suite (`go build ./... && go test ./...`), reinstall the daemon via `./install.sh`.
