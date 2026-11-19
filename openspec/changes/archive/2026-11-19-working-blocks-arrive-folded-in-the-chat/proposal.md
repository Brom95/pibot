# Proposal

## Why

The reader ruled this shape on 2026-11-03: «Стриминг оставь как есть, но в истории должны оставаться все мысли и
инструменты ... со свернутыми блоками» — open in the view that is being written, folded in the copy that stays. The
spec carries that rule, but the fold is applied only on the 30-second window paths, and this chat has not used those
paths at all: measured in the journal for the day to 2026-11-19 there are 2419 records of a boundary delivering what
a draft carried (the line «draft closed chat … outcome=taken blocks=N») and none naming a window dump. The chat runs
the cadence a chat that chose nothing gets — CadenceEachBlock (internal/manager/chatstate.go:73) — and the door every
one of those 2419 deliveries goes through, deliverDraftBlocks, copies the draft's blocks as they stand, with
is_open: true. So the reader scrolls back through the same unfolded working text he watched being written.

## What Changes

- The door that turns a draft into a message folds the run's working expanders — thinking and tool blocks — before
  the send, so every copy that enters the chat's history arrives collapsed whichever door closed the draft: the
  per-block boundary, a mid-run answer, the reader's stop, the run's closing.
- The live draft is untouched: it keeps those blocks open, which is what the 2026-11-03 ruling and the spec both ask.
- Report blocks stay folded where they are already minted folded; the answer's prose, headings, lists and code blocks
  are not expanders and are left alone.
- No breaking change: what is delivered, when it is delivered and whether it notifies all stay as they are.

## Capabilities

### Modified Capabilities

- agent-message-streaming: the copy of a run's working text that reaches the chat's history is folded on every
  delivery path, not only on the accumulation-window path.

## Impact

- internal/ui/telegram/bot.go — deliverDraftBlocks, the one door every path that closes a draft reaches (its own
  comment already names it as that door).
- internal/ui/telegram/render_blocks.go — CollapseWorkingBlocks and CollapseWorkingBlocksIn already exist and copy
  rather than mutate, because the same block map stands open in the live draft; they gain a second caller.
- New test: internal/ui/telegram/folded_history_blocks_test.go. The existing window guards
  (internal/ui/telegram/buffer_draft_test.go) stay green and say the same rule for the other cadence.
- The reader's rule of 2026-11-03 and the requirement it wrote (agent-message-streaming, «A run draft is the reader's
  view of the run») are widened to cover the cadence that chat actually runs.