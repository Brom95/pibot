# Proposal

## Why

The stream-buffer implementation (stream-30s-buffer-message) introduced a bug where 💬 prose messages and final answers were duplicated: 💬 prose paragraphs were added to both the draft stream (sent immediately) and the buffer (sent at 30s), and the mid-run answer (`midRunAnswer` stored escaped `format.ToTelegram(text)`) differed as a string from the raw `answerText`, causing `StreamFinaliseHandler` to send both. Additionally, report blocks in the draft stream used raw text instead of formatted rich text, and drafts could be sent twice with identical content. These bugfixes ensure each message is delivered exactly once, consistently formatted.

## What Changes

- Exclude 💬 prose paragraphs (paragraph blocks with text starting with "💬 ") from buffer accumulation: draft sends them immediately, buffer skips them.
- Format report blocks via `proseRichText(format.ToTelegram(t))` in `streamBlock` (draft stream), matching batch rendering.
- Add a draft-duplicate guard in `saveDraft`: skip sending if the blocks content hash (`lastDraftHash`) matches the last-sent draft.
- Store raw `block.Text` in `midRunAnswer` (not `format.ToTelegram(block.Text)`) so the `midRunAnswer != answerText` deduplication check in `StreamFinaliseHandler` correctly identifies identical final answers and sends them once.

## Capabilities

### New Capabilities
- (none)

### Modified Capabilities
- `agent-message-streaming`: adds deduplication guarantees for 💬 prose, report blocks, drafts, and mid-run/final answers.

## Impact

- `internal/bot/bot.go`: buffer accumulation exclusion for 💬 prose, `streamBlock` report formatting, `saveDraft` duplicate guard, `StreamUpdateHandler` midRunAnswer raw text, `StreamFinaliseHandler` deduplication.
- `internal/bot/bot_test.go`: `TestProseMidRunMessageNotDuplicated`.
