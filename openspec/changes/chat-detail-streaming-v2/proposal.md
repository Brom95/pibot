# Proposal

## Why

The current intermediate-output delivery (a separate silent message per tool
action, separate thinking messages, a separate final answer, plus `⏳`/`✅`
busy markers) is spammy and unreliable: a single agent run fans out into many
messages, and the final answer — delivered last and silently — often does not
readily reach the user while the thinking stream is still visible. We redesign
the Telegram bridge so that one live message carries the whole run (thinking,
tool actions, and the final answer), settings are global instead of per-chat,
busy markers are dropped, and prompts that cannot be delivered to the agent
immediately are queued instead of dropped.

## What Changes

- **Stream one live message per run** via the Telegram Draft API
  (`sendRichMessageDraft` + finalise with `sendRichMessage` on the same
  `draft_id`). The draft starts with a `<tg-thinking>` placeholder and is
  updated in place: tool actions render as `Preformatted` (code) blocks,
  thinking as `BlockQuotation`, and the final answer is appended before
  finalisation so the whole run is one scrollable block. The stream is always
  finalised (with a short action summary when the agent produces no final text),
  so the final answer always reaches the user instead of vanishing.
- **Consolidate output**: remove the per-tool-action and per-thinking separate
  messages; they now live inside the single streamed message.
- **Remove busy status markers** (`⏳ Agent is busy` / `✅ Agent idle`) sent by
  `MarkBusy`; the streamed draft replaces them as the in-progress indicator.
- **Global detail levels**: replace the per-chat thinking/tool-action detail
  levels with a single global level pair, and expose it from one place in the
  start-screen menu.
- **Add prompt steering**: when a prompt cannot be handed to the agent
  immediately (the agent is already running, or the prompt send fails), queue
  it and deliver it when the agent becomes available instead of dropping it or
  returning an immediate error.
- **Guarantee final-answer delivery**: because the final answer is the last
  block of the stream and the stream is persisted via `sendRichMessage`, the
  answer always reaches the user; steering is the backstop if even that fails.

## Capabilities

### New Capabilities

- `agent-message-streaming`: stream the whole agent run (thinking, tool
  actions, and the final answer) as a single live message via the Telegram
  Draft API, updated in place and finalised with `sendRichMessage`.
- `prompt-steering`: queue prompts that cannot be delivered to the agent
  immediately and deliver them once the agent is ready, without drops or
  immediate errors.
- `chat-detail-settings`: a single global thinking/tool-action detail level,
  replacing the per-chat levels (no main spec existed before, so this is a new
  capability that captures the new behaviour).

### Modified Capabilities

- `telegram-bridge`: remove the busy status markers; the streamed message
  replaces per-message tool-action and thinking delivery.

## Impact

- `internal/pi/detail.go`: `DetailStore` / `DetailLevels` become a single global
  level pair instead of a per-chat map; settings menu wiring follows.
- `internal/pi/manager.go`: `SendPrompt`/`finish`/`handleEvent` drive the stream
  via callbacks instead of per-message delivery; `s.queue` is replaced/augmented
  by steering (queue on busy **and** on send failure).
- `internal/bot/bot.go`: remove `MarkBusy` and the per-message `SendToolAction`
  / `SendThinking` paths; add draft streaming and finalisation; keep
  `SendFinal` only as the stream's finalise step.
- `internal/telegram/client.go`: reuse `SendRichMessage` / `SendRichMessageDraft`;
  add `draft_id` lifecycle handling.
- Telegram API: Draft API is private-chat only; the bot must guard non-private
  chats (fall back to the plain message path).
- Existing `chat-detail-streaming` change (uncommitted) is superseded by this one.
