# Tasks

## 1. Live mid-run answer delivery in StreamUpdateHandler

- [x] 1.1 Replace the early-return `if block.Kind == pi.BlockAnswer` block in `StreamUpdateHandler` with live delivery: close the draft stream (`closeAndRestartDraft`), flush the buffer (`sendBufferIfActive`), deliver the mid-run answer via `sendAnswerBlocks(ctx, chatID, block.Text)`, and clear `ds.midRunAnswer`. Verify the change compiles and the mid-run answer is sent as its own message.

## 2. Finalise cleanup

- [x] 2.1 Remove the `ds.midRunAnswer != "" && ds.midRunAnswer != answerText` mid-run answer send block from `StreamFinaliseHandler`, since mid-run answers are now delivered live and `ds.midRunAnswer` is cleared. Verify the final answer path sends only `answerText` and does not repeat mid-run text.

## 3. Tests and verification

- [x] 3.1 Add bot tests for mid-run answer streaming: verify a mid-run `BlockAnswer` triggers buffer flush, sends the mid-run answer via `sendAnswerBlocks` (💬 for prose), and restarts the draft. Verify subsequent thinking blocks stream into the new draft.
- [x] 3.2 Add bot tests for multiple mid-run answers: verify each triggers its own stop-buffer-send-restart cycle independently.
- [x] 3.3 Verify the test suite passes and the final answer at finalise contains no mid-run text.

## Workflow follow-up

- Archive the change after implementation: run `openspec archive --change mid-run-answer-streaming`.
- Sync specs: run `openspec sync specs` or the archive-sync step.
- Reinstall the daemon: run `./install.sh` and verify `systemctl --user is-active pibot.service` is `active`.

## 4. Duplicate final answer fix (found in live run)

- [x] 4.1 Regression test first (red): `TestMidRunAnswerNotDuplicatedAtFinalise` reproduces the final answer being delivered twice when the run-end text equals a live mid-run answer.
- [x] 4.2 Record the live-delivered mid-run answer text on the restarted draft (`draftState.liveAnswer`) and skip the final send when the run-end text matches it (`answerAlreadyDelivered`).
- [x] 4.3 Drop the dead `answer` / `streamedAnswer` draft fields; keep `TestMidRunAnswerDistinctFinalStillSent` green so a distinct final answer is still delivered.

## 5. Hold the newest answer; only the final message notifies
- [x] 5.1 Research notification semantics (Bot API + rich-message-drafts ADR): drafts are ephemeral 30s previews with no persistent notification, edits never notify, `sendRichMessage` honors `disable_notification`; the recommended shape is silent interim delivery plus one notifying final `sendRichMessage`
- [x] 5.2 Write red tests: buffer message silent, released mid-run answer silent, exactly one notifying message per run
- [x] 5.3 Add `draftState.heldAnswer`; in `StreamUpdateHandler` release the held answer (close stream → flush buffer → `sendAnswerBlocks(notify=false)` → restart draft) only when a later `BlockAnswer` arrives, and hold the newest answer instead
- [x] 5.4 In `StreamFinaliseHandler` deliver the held answer as the run's one notifying final message, preferring the run-end text and falling back to the held answer
- [x] 5.5 Send buffer messages (30s window and release flush) with `disable_notification=true`
- [x] 5.6 Update the tests that encoded the old per-answer restart semantics to the hold/release semantics
- [x] 5.7 Deliver the held answer on the run-error path (`StreamErrorHandler`) so an errored run cannot silently drop the answer it already streamed
