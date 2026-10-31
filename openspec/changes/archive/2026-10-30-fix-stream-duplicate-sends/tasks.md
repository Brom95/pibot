# Tasks

## 1. 💬 prose buffer exclusion

- [x] 1.1 In `StreamUpdateHandler`, exclude 💬 prose paragraphs (paragraph blocks with text starting with "💬 ") from buffer accumulation (`bs.blocks`), and verify via `TestProseMidRunMessageNotDuplicated` that 💬 prose is in draft exactly once and not in buffer/finalize.

## 2. Report formatting

- [x] 2.1 Format report blocks via `proseRichText(format.ToTelegram(t))` in the draft stream (`streamBlock`), and verify report blocks render consistently with batch rendering.

## 3. Draft-duplicate guard

- [x] 3.1 Add `lastDraftHash` to `draftState` and skip `saveDraft` sends when the blocks content hash matches the last-sent draft, preventing identical draft double-delivery.

## 4. Mid-run answer deduplication

- [x] 4.1 Store raw `block.Text` in `midRunAnswer` (not `format.ToTelegram(block.Text)`), and verify in `StreamFinaliseHandler` that identical final answers (`midRunAnswer == answerText`) are not sent twice.

## Workflow follow-up

- Archive the change after implementation: run `openspec archive --change fix-stream-duplicate-sends`.
- Sync specs: run `openspec sync specs` or the archive-sync step.
