# Proposal

## Why

Measured on the live journal of chat 123456789 (cadence windows15, 2026-12-03 12:00 - 2026-12-04 06:10, the dump kept at `scratch/journal-dec3-4.txt`, re-measured 2026-12-04): a closed block reaches the chat's live draft fast — 3 767 of 3 772 blocks within 5 s, the slowest in 6 s — yet 725 of 4 513 gaps between draft deliveries inside a run are 10 s or longer (16,1 %, p90 15 s, longest 353 s), and 85 of the 110 gaps that follow a run's start are 10 s or longer (mean 12,2 s). The bridge is not behind its own work: it has nothing new to show, because a block reaches it only after the whole block was assembled in memory (`internal/agent/pi/stream.go`: "Deltas accumulate; only an end marker yields a block"). The same journal shows the other half of the change: a window-cadence run puts every interim block into two accumulators at once (`BufferWindow` and `BatchRun`, bot.go:4624-4644), and the doors that empty them guard only their own side — the batch against the draft's clock (`Draft.StreamedRecently`, cadence.go:523) and the window against nothing at all — so the same block can leave the chat twice.

## What Changes

- The bridge keeps an account, per chat and per run, of which interim blocks of that run reached the chat, and every door that delivers interim content pays it: one block of a run enters the chat's history once.
- The door that closes a live stream before a question stops sending the draft's content and the window buffer's copy of the very same blocks as two messages (bot.go:1290-1315, bot.go:1190-1228).
- The safety net's guard answers what the window already delivered, not only whether the draft was pushed (bot.go:1329-1363).
- Spec text that presumes the two accumulators hold different content is rewritten: telegram-bridge "A question reaches the chat on a stream that has been closed" states that "what the stream held and what the safety net accumulated are delivered".
- The cadence is not moved: the 15-second window stays the centre's answer, no new cadence knob is added (the reader's word of 2026-12-04, at the explore approval of this change).

## Capabilities

### New Capabilities

None. The behaviour belongs to capabilities this project already has; `openspec/specs/agent-message-streaming/` and `openspec/specs/telegram-bridge/` are where its requirements live.

### Modified Capabilities

- `agent-message-streaming`: an interim block of a run reaches the chat's delivered messages once — the window's copy and the safety net's copy of the same block stop being two deliveries.
- `telegram-bridge`: the stream closed before a question delivers the run's content once, not once per accumulator.

## Impact

- `internal/ui/telegram/bot.go`: `closeStreamForQuestion`, `sendBufferIfActive`, `emitBufferMessages`, `flushBatch`, `addBatchBlock`, `StreamFinaliseHandler`, `StreamStartHandler`.
- `internal/ui/telegram/cadence.go`: `BufferWindow`, `BatchRun`, `Draft.StreamedRecently`.
- Tests in `internal/ui/telegram/`: `dialogs_stream_close_test.go`, `dialogs_buffer_order_test.go`, `cadence_delivery_test.go`, `batch_render_test.go`, `decoration_refusal_test.go`, `drain_test.go`.
- Nothing in `internal/agent/` or `internal/manager/` is touched by the rows of this change.

## Held for the reader's word

The longest silences the same journal measures are content the bridge was never given, not content it withheld: the mean 12,2 s between a run's start and its first delivered block, and the 353 s in-run gap that stands through one tool call the journal records as `ms=352988`. The shape the reader named for that half in the same word that approved this change's explore (2026-12-04) is «блок должен появляться в окне по мере порождения, а не после того, как весь блок собран в памяти». Writing it means the live draft carries a piece of working text while the agent is still writing it, which contradicts the requirement archived today from `merge-the-docs-the-bridge-and-its-interfaces-carry` — "A piece of working text reaches the chat only when the agent finished it … the live draft of that chat carries no block of the unfinished piece". Which of his two words stands is his to say; until he says it, no row of this change reaches `internal/agent/pi/stream.go`.
