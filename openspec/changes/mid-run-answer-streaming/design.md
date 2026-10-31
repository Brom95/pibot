# Design

## Context

Currently, `StreamUpdateHandler` handles `pi.BlockAnswer` by storing `block.Text` in `ds.midRunAnswer`, updating the buffer active state, adding to the batch, and returning early — so it is never streamed to the draft or buffer. `StreamFinaliseHandler` then sends `ds.midRunAnswer` after the buffer and before the final answer (deduplicated with the final answer if identical).

## Goals / Non-Goals

**Goals:**
- When a mid-run `BlockAnswer` arrives, close the current draft stream, flush the 30-second buffer, deliver the mid-run answer via `sendAnswerBlocks` (💬 for prose), and restart the draft for subsequent blocks.
- Each mid-run `BlockAnswer` triggers the cycle independently.
- At finalise, the final answer contains only the agent's true final output (no mid-run text).

**Non-Goals:**
- Change thinking, tool, or report block delivery paths.
- Change how the final answer is rendered (it stays clean of mid-run text).

## Decisions

- **Mid-run answer held until proven mid-run (`D6`)**: the early-return `if block.Kind == pi.BlockAnswer` branch stores the newest answer on `draftState.heldAnswer`. A LATER answer block is the only proof that the held text was interim, and it runs the confirmed cycle — `closeAndRestartDraft` (stop the stream), `sendBufferIfActive` (flush the buffer), `sendAnswerBlocks(held, notify=false)` — then holds the newest answer instead.
- **Draft restart, not draft reuse**: `closeAndRestartDraft` deletes the draft and creates a fresh one, so the record of what was delivered live is written on the *new* draft (`draftState.liveAnswer`), not on the discarded state.
- **`StreamFinaliseHandler` cleanup**: the `ds.midRunAnswer` hold-back send is gone, along with the dead `answer` / `streamedAnswer` draft fields. Finalise sends `answerText` only.
- **Run-end answer deduplicated against live delivery (`D5`)**: `internal/pi/manager.go` carries the last streamed answer onto the run-end outcome (`finaliseText = lastAnswerText`), and that carried text is the answer the bot is still holding. Finalise prefers the run-end text, falls back to the held answer when the run carried none, and keeps `answerAlreadyDelivered` as a guard against re-sending an answer the user already has.
- **Only the final message notifies (`D6`)**: the Bot API makes `sendRichMessageDraft` an ephemeral 30s preview that never leaves a persistent message, edits never notify, and `sendRichMessage` takes `disable_notification`. Following the Telegram rich-message-drafts ADR (silent interim delivery, one notifying `sendRichMessage` on completion), buffer messages, released mid-run answers and batch safety-net sends are sent with `disable_notification=true`, and only the run's final answer notifies. Holding the newest answer is what makes this hold for every run shape: the run's last answer is never spent as an interim message.
- **Buffer timing**: `sendBufferIfActive` runs before the mid-run answer so accumulated thinking/tool/report blocks surface first, matching the confirmed sequence: stop stream → send buffer → send mid run → restart.

## Risks / Trade-offs

- [Multiple mid-run answers each trigger a buffer flush and a draft restart] → Accepted: each mid-run answer is its own message after its own buffer flush.
- [Draft restart races with subsequent thinking blocks] → Mitigated: `closeAndRestartDraft` allocates a fresh draft id before later blocks stream into it, and the buffer window stays active.
- [Suppressing the final send could drop an answer] → Mitigated: suppression fires *only* on an exact match with text already delivered live; a distinct final answer, and any run that never streamed an answer live, still sends.
- [Run ends with no final message when the last mid-run answer was the whole answer] → Eliminated by `D6`: the newest answer is held instead of spent as an interim message, so the run's last answer always arrives as the final message.
- [A released interim answer waits for the agent's next answer] → Accepted trade-off: the wait is what keeps the final answer unduplicated and guarantees exactly one notifying message per run; interim answers still arrive during the run, and their content is visible in the draft while held.

## Migration Plan

- Update `internal/bot/bot.go`: `StreamUpdateHandler` (hold the newest answer, release the previous one silently + `liveAnswer` record), `StreamFinaliseHandler` (deliver the held answer as the notifying final answer, keep the `answerAlreadyDelivered` guard), `draftState` (drop dead `answer` / `streamedAnswer`, add `liveAnswer` + `heldAnswer`), buffer and mid-run sends switched to `disable_notification=true`.
- Update `internal/bot/bot_test.go`: live mid-run delivery, buffer flush order, multiple mid-run answers, and the duplicate-final-answer regression.
