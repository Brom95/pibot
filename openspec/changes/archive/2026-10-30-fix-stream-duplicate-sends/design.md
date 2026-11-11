# Design

## Buffer exclusion for 💬 prose

In `StreamUpdateHandler`, after computing `stream` from the block, before appending to `bs.blocks`, check if `stream["type"] == "paragraph"` and `stream["text"]` (string) starts with "💬 ". If so, set `isProse = true` and skip appending. The draft stream sends 💬 prose immediately; the buffer must not re-send it.

## Report formatting

In `streamBlock`, the "report" case returns `&pi.Block{Kind: pi.BlockReport, Text: text}`. In `streamBlockParagraph` and the fallback, text is formatted via `proseRichText(format.ToTelegram(t))`. Report blocks in the draft stream must format identically: use `proseRichText(format.ToTelegram(t))`.

## Draft-duplicate guard

Add `lastDraftHash string` to `draftState`. In `saveDraft`, compute `h := draftBlocksContent(ds.blocks)`; if `h == ds.lastDraftHash`, return early (skip send). Otherwise set `ds.lastDraftHash = h` and send.

## Mid-run answer deduplication

In `StreamUpdateHandler`, when `block.Kind == pi.BlockAnswer`, store `ds.midRunAnswer = block.Text` (raw). In `StreamFinaliseHandler`, the check `ds.midRunAnswer != "" && ds.midRunAnswer != answerText` now compares raw strings. If identical, skip midRunAnswer send; only `answerText` is sent once via `sendAnswerBlocks`.
