# Design

## Context

The Telegram bridge relays agent output into a private chat. Previously each
agent run fanned out into many messages — one silent message per tool action,
separate thinking messages, a separate final answer, plus a `⏳`/`✅` busy marker
sent by `MarkBusy`. That is spammy, and the final answer (sent last, silently)
often does not readily reach the user while the thinking stream is still visible.

This change replaces that fan-out with a single live message per run, built with
the Telegram Draft API, and adds prompt steering so prompts are never dropped.

Design reference: `reference/telegram/telegram-rich-message-streaming.md`
(mirror of the official Telegram API docs for `sendRichMessageDraft` /
`sendRichMessage`).

## Draft API facts (verified against core.telegram.org/bots/api)

- `sendRichMessageDraft` streams a **partial** rich message. Required:
  `chat_id` (private chat only), `draft_id` (required, **must be non-zero**; the
  same `draft_id` between edits animates the update, a different one replaces
  it), `rich_message` (partial: `blocks`/`markdown`/`html`/`media`). Optional:
  `can_stop`, `keep_on_stop`.
- `sendRichMessage` **finalises**: the draft is an ephemeral ~30s preview, so to
  pin it in the chat you call `sendRichMessage` with the same `draft_id`. There
  is no separate "stop draft" method.
- `<tg-thinking>` is an animated "Thinking…" placeholder, usable only in a draft.
- Blocks: `Paragraph`, `SectionHeading`, `Preformatted` (code),
  `BlockQuotation`, `Divider`, `Footer`, `List`.
- Constraints: private chats only; no file uploads in a draft.

## Streaming one live message per run

One draft per run, owned by the `agent-message-streaming` capability:

1. `agent_start` → `sendRichMessageDraft` with a fresh unique non-zero
   `draft_id` and a `<tg-thinking>` block, `can_stop=true`.
2. Each tool action → update the same `draft_id` with a `Preformatted` block
   (`🔧 read /path`).
3. Each thinking chunk → update the same `draft_id` with a `BlockQuotation`
   block.
4. `agent_end` → `sendRichMessage` with the same `draft_id`, appending the final
   answer as the last block. This persists the whole run as one message.

`draft_id` is a per-run value. The manager assigns a monotonic counter per chat
(or a nanosecond timestamp) so concurrent runs never collide.

The draft is the in-progress indicator, so the separate `MarkBusy` `⏳`/`✅`
markers are removed.

The stream is **always** finalised. If the agent produces no final answer text
(the common case for a tool-only run), the finalise call sends a one-line
summary of the files and actions the agent touched instead of an empty body. This fixes the observed
problem where the final answer never reached the user: the answer is now the
last block of the persisted message rather than a silent standalone message sent
before the thinking.

### Streaming path vs plain path

The Draft API is private-chat only. `Bot` already guards callbacks to private
chats, but the message path must guard too: for non-private chats the run is
delivered with the existing plain message path (`SendFinal` / `Send`), not a
draft.

## Steering (queue for undeliverable prompts)

Currently `Manager.SendPrompt` queues a prompt only when the agent is already
running (`s.queue`), and returns an error when `s.Client.Send` fails. Steering
extends this:

- Prompt while agent running → append to queue (existing).
- Prompt whose `Send` fails (any error) → append to queue instead of returning
  an error to the user.
- When the agent settles (`finish`), drain the queue in order, sending each
  queued prompt once. A queued prompt is removed only after a successful send.

This preserves the existing `s.queue` FIFO, moving the failure branch from
"return error" to "queue + retry".

## Global detail levels

`DetailLevels` currently holds per-chat `Thinking`/`ToolAction` via
`DetailStore.levels[chatID]`. It becomes a single global level pair:

- `DetailStore` holds one `DetailLevels` value (not a map).
- `Manager.SetDetailLevel(chatID, stream, level)` ignores `chatID` and sets the
  global value; `Manager.DetailLevels(chatID)` returns the global value.
- The start-screen settings menu (`bot.go`) shows one level per stream and
  applies it globally.

Persistence stays the same (JSON next to the state file); the file shape changes
from a per-chat map to a single object.

## Callbacks: the new delivery seam

Currently delivery is wired per-event: `SetToolActionHandler` →
`SendToolAction` (per action), `SetThinkingHandler` → `SendThinking` (per
chunk), `SetFinalHandler` → `SendFinal`. The stream needs a per-run lifecycle
(start / update / finalise), so the manager gains:

- `SetStreamStartHandler(chatID, draftID func(...))` — emit the first draft.
- `SetStreamUpdateHandler(func(...))` — emit an in-place draft update.
- `SetStreamFinaliseHandler(func(...))` — finalise the draft with the answer.

`Session` holds these three callbacks (plus the existing tool/thinking ones are
retired) and drives them from `handleEvent` / `onToolExecutionStart` /
`finish`. `Bot` implements them by calling `SendRichMessageDraft` /
`SendRichMessage`.

## Tests

- Streaming: unit tests over the callbacks (start/update/finalise use the same
  `draft_id`; finalise appends the answer).
- Steering: tests for queue-while-busy, queue-on-send-failure, ordered drain.
- Global levels: tests for single-value set/get and persistence.
- Format: existing `internal/format` tests still pass.

## Migration / rollback

The uncommitted `chat-detail-streaming` change is superseded (its per-chat,
per-message approach is replaced). Roll back by discarding the new change and
restoring the previous `manager.go`/`bot.go`/`detail.go`.
