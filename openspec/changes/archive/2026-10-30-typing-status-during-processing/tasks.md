# Tasks

## 1. Typing status transport wiring

- [x] 1.1 `SendChatAction(ctx, chatID, action)` is implemented in `internal/telegram/client.go`, constructing `{"chat_id": chatID, "action": action}` via `sendChatAction`, with 429 retry inheriting from `callEnvelope`.

## 2. Typing status during processing

- [x] 2.1 `StreamStartHandler` starts `sendChatAction("typing")` for private chats before any block/draft is emitted.
- [x] 2.2 `StreamUpdateHandler` re-sends `sendChatAction("typing")` after each interim block delivery to keep the indicator active while waiting for the next block.
- [x] 2.3 `StreamFinaliseHandler` and `StreamErrorHandler` stop sending typing (Telegram auto-clears); final answer/error is delivered without re-set typing.

## 3. Rate limit and edge-case handling

- [x] 3.1 `sendChatAction` inherits the 429 retry-with-Retry-After logic in `internal/telegram/client.go`; `TestSendChatActionDelivery` verifies transport delivery.
- [x] 3.2 Non-private chats never reach the typing-status path; `StreamStartHandler` guards `chatID <= 0`, and tests assert no `sendChatAction` for non-private chats.

## 4. Verification

- [x] 4.1 Full test suite passes: `internal/bot`, `internal/telegram`, `internal/pi`, `internal/telegram/ui`.

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
