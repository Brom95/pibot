# Spec Delta

## Purpose

Document the deduplication guarantees for the agent message streaming capability: 💬 prose paragraphs, report blocks, drafts, and mid-run/final answers must each be delivered exactly once, consistently formatted.

## MODIFIED Requirements

### Requirement: Stream buffer message every ~30 seconds
**Update:** 💬 prose paragraphs (paragraph blocks with text starting with "💬 ") SHALL be excluded from buffer accumulation. The draft stream sends 💬 prose messages immediately; the ~30s buffer only collects thinking/tool/report interim blocks and must NOT re-send 💬 prose paragraphs.

#### Scenario: Buffer message sent when no blocks arrive
- **WHEN** a run is streaming and no new block has arrived for approximately 30 seconds
- **THEN** the system sends a new separated rich message containing the current buffer, and starts a new buffer stream

#### Scenario: 💬 prose excluded from buffer
- **WHEN** a 💬 prose paragraph is streamed to the draft
- **THEN** the ~30-second buffer does not accumulate or re-send it

#### Scenario: Buffer message visible for non-private chats
- **WHEN** the run runs for a chat that is not a private chat
- **THEN** the buffer message is still delivered via `sendRichMessage` (not the Draft API), so it is visible regardless of chat type

#### Scenario: Buffer message prefix
- **WHEN** the system sends a buffer message
- **THEN** the message is a common (paragraph) message prefixed with the 💬 symbol; thinking, tool, report, and 💬 prose paragraphs are never re-sent by the buffer

## ADDED Requirements

### Requirement: Report blocks format consistently in draft stream
Report blocks streamed to the draft via `streamBlock` SHALL be formatted via `proseRichText(format.ToTelegram(t))` so they render consistently with batch-rendered blocks, avoiding raw/unformatted text delivery.

#### Scenario: Report block formatted
- **WHEN** a report block is streamed to the draft
- **THEN** it is formatted via `proseRichText(format.ToTelegram(t))` and renders consistently with batch rendering

### Requirement: Draft sent exactly once per content
Draft messages SHALL be sent exactly once per unique content state. The `saveDraft` method SHALL skip delivery when the serialized blocks content hash matches the last-sent draft hash (`lastDraftHash`).

#### Scenario: Identical draft skipped
- **WHEN** `saveDraft` is called with content identical to the last-sent draft
- **THEN** delivery is skipped and the draft is not sent twice

### Requirement: Mid-run and final answers deduplicated
When a run finalises, the collected mid-run answer and the final answer SHALL NOT both be sent if they represent the same text. `midRunAnswer` SHALL store raw `block.Text` and be compared as raw against `answerText`; identical answers are sent once via `sendAnswerBlocks`.

#### Scenario: Identical final answer sent once
- **WHEN** a run finalises and `midRunAnswer` equals `answerText` (raw)
- **THEN** only the final answer is sent once; the mid-run answer is not duplicated
