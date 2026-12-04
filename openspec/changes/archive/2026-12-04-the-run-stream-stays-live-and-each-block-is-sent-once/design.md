# Design

## Context

See proposal.md - Why for the measurements. The code facts they were taken from:

- A block of a run is put into three places at once. `StreamUpdateHandler` appends the rendered block to the
  chat's draft (`bot.go`:4596-4612), copies the same rendered map into the chat's `BufferWindow`, and hands the
  source `contract.Block` to the chat's `BatchRun` (`bot.go`:4624-4644). The buffer holds the rendering; the
  batch holds the block it was rendered from, so the two accumulators do not hold one object.
- Two doors empty them. `emitBufferMessages` sends the window copy when the window ran (`bot.go`:1044-1130) and
  `flushBatch` sends the batch copy when the draft has not been pushed for a window, by
  `Draft.StreamedRecently` (`bot.go`:1329-1363, `cadence.go`:523). Neither door asks what the other delivered.
- `closeStreamForQuestion` sends the draft's blocks and then calls `sendBufferIfActive`, which sends the buffer's
  copy of those same maps (`bot.go`:1290-1315, `bot.go`:1190-1228) — the duplication the main spec's wording
  already presumes away, since it states that "what the stream held and what the safety net accumulated are
  delivered".
- The batch is not spare weight: `emitBufferMessages` skips a chat the centre does not report as running
  (`bot.go`:1063), and for such a chat the batch is the door that delivers.

## Goals / Non-Goals

**Goals:**
- One interim block of one run enters the chat's delivered messages once, whatever order the doors fire in.
- A block whose delivery the transport refused stays owed, and stays deliverable through another door.
- The rule is stated once, in one place, so a fourth door inherits it instead of writing its own guess.

**Non-Goals:**
- No new cadence knob, no change to window lengths, no change to which cadence a chat holds.
- No change to how a block is assembled on the agent side, and nothing about the live draft carrying a piece
  the agent has not finished — that half is held for the reader's word (proposal.md, "Held for the reader's word").
- No change to how a tool call is paired, nested or folded; the existing rules decide which blocks are blocks
  of a message, and this design only counts them.

## Decisions

**D1. The bridge mints one ordinal per interim block of a run, and every delivery door pays the account.**
When a block of a run first reaches the bridge it is given the run's next ordinal; the copy the draft holds,
the copy the window holds and the entry the batch holds all carry it. A door that sends a message records the
ordinals that message carried; a door holding an ordinal already recorded drops that block from its own send.
*Why this and not the alternatives:* pointer identity (`richBlockIsSame`, `cadence.go`:228) cannot reach across
the accumulators, because the batch stores `*contract.Block` and the buffer stores the rendered map; comparing
rendered text would count two genuinely identical thinking blocks as one delivery, which is the opposite of
what the reader is owed. Retiring `BatchRun` for window cadence was rejected: the project's own requirements
name the interim batch ("One tool call keeps one slot of the draft", `openspec/specs/agent-message-streaming/spec.md`:383,
and the windowed-batch scenarios at :753 and :804), and the batch is the door that delivers for a chat the
centre does not report as running.

**D2. The account lives with the run, not with the draft.**
A draft is replaced by every per-block boundary, by every window restart (`endDraftAndOpenNext`) and by a
question; an account kept on the draft would forget what was sent exactly at the moment a duplicate becomes
possible. It stands beside the chat's account of refused deliveries, which is already opened clean per run
(`clearLoss`, `bot.go`:4371).

**D3. Only a delivery the transport took is a delivery.**
The account records an ordinal when the send was taken, the same fact `deliverDraftBlocks` already answers
(`bot.go`:5221-5243, D1 of name-what-a-refused-delivery-lost). A refused window copy therefore leaves its
blocks owed, and the safety net keeps them instead of being told they were shown.

**D4. Cadence and pacing stay where the centre put them.**
Window lengths keep coming from `chatDeliveryWindow` (`bot.go`:5179), and `batchFlushInterval` keeps pacing a
chat whose cadence gathers no window (`bot.go`:858). What changes is what a door is allowed to send, not when
it wakes.

## Risks / Trade-offs

- [A nested call block never stands alone] A call another call made is placed inside its caller's block
  (`Draft.sitsInsideCaller`, `cadence.go`:360-388) and the buffer does not copy it at all
  (`callSitsInsideCaller`). → The nested block's ordinal is recorded as delivered with the container that carried
  it, so the batch is not left holding an ordinal nobody can send.
- [One tool call arrives twice] The open line and the result take the same place in the draft
  (`Draft.PlaceCall` → `callFillsLine`) and in the batch (`BatchRun.Place`, `cadence.go`:49-75). → The ordinal
  belongs to the call, not to the arrival: the result reuses the open line's ordinal, so the finished rendering
  is not counted as a second block owed to the chat.
- [An account that outlives its run hides a block] → The account is opened when a run opens
  (`StreamStartHandler`) and is dropped with it, so no ordinal survives into the next run.
- [A block the reader was never shown counted as shown] → only taken sends are recorded (D3), and the scenario
  "A block whose delivery was refused is still owed" holds it in `agent-message-streaming`.
