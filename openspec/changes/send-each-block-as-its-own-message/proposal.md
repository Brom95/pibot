# Proposal

## Why

The run reaches the chat on three clocks at once. Every block is written into one live draft and the draft is
pushed again as each block lands (`StreamUpdateHandler` → `saveDraft`); the same blocks also collect in a
30-second buffer window flushed as one separated message (`emitBufferMessages`), and a third time in a
30-second batch accumulator kept as a safety net (`addBatchBlock`, `flushExpiredBatches`). So the reader has
one message that grows and, every half minute, messages that repeat what that draft has already shown him - the
"30-second batch" he asked on 2026-11-10 to stop having to wait through.

What he asked for instead is the block as the delivery unit, and he named the mechanism himself: the draft
streams a message, that message is then sent, the stream restarts and begins streaming the next message. That
mechanism is already in the bridge - `closeAndRestartDraft` closes a draft, mints a new draft id and pushes a
fresh draft - and today it fires on one path only: when a mid-run answer proves that the answer before it was
not the run's last word. Making it the ordinary path is most of this change; the rest is choosing not to run
the two windows in that mode, and giving the chat a switch back.

## What Changes

- **A block is delivered as its own message.** While a block is being streamed it lives in the chat's live
  draft; when the block that follows it arrives, the draft stops being updated and stays in the chat as the
  message it had become, and a new draft opens on the arriving block.
- **A block arriving within one second of the previous boundary joins the message being streamed.** The floor
  is the transport's own per-chat message cadence; without it, a burst of fast calls becomes the transport's
  flood control to answer, and flood control answers by delaying everything.
- **Two windows stop running in this cadence**: the 30-second buffer window and the 30-second batch
  accumulator. Nothing else about delivery changes - the run's final answer stays its one notifying message,
  each message keeps one statusline header and one footer, and the native stop control stays on the live draft.
- **A per-chat setting picks the cadence**: each block on its own (the default) or 30-second windows, in the
  chat's detail menu beside the statusline toggle. Window cadence keeps what the code does today, unchanged,
  so the switch is a way back and not a second implementation. The reader chose the chat menu over the config
  file on 2026-11-10, so no config key is added.
- **The typing indicator stops being renewed while the bridge holds an unanswered question of that chat's
  run.** The reader noticed the same day that the chat read "typing" while the agent was sitting on his answer.

## Capabilities

### New Capabilities

None. The four capabilities below already own this behaviour.

### Modified Capabilities

- `agent-message-streaming`: the block becomes the delivered message; the buffer window runs only for a chat
  in window cadence; the stop control belongs to the one draft a chat has live.
- `message-slot-coalescing`: the slot accumulates only for a chat in window cadence.
- `chat-detail-settings`: the per-chat cadence setting, persisted, with its menu row.
- `telegram-typing-status`: a chat waiting on its own reader's answer is not renewed as typing.

## Impact

The stream handler, the boundary and the renewal loop in `internal/bot/bot.go`; the cadence state in
`internal/ui/telegram/cadence.go`; the per-chat settings store the statusline toggle already lives in; the
menu and its wording codes; one read of the centre's open-question ledger for the typing rule. The restart is
owed, as it is for every change in the delivery path.
