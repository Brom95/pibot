# agent-message-streaming Specification

## Purpose
The system delivers the agent's thinking, the tool actions it performs, and its
final answer to the chat as rich messages: each interim stream block (thinking,
tool action) is delivered as its own rich message the moment it finalises or is
emitted, and the final answer is delivered as the notifying final message when
the run completes.

## Requirements

### Requirement: Deliver stream blocks as they finalise
The system SHALL deliver interim stream blocks to the chat by accumulating them into a single draft message per run: all mid-run content (thinking, tool action, text message, report) accumulates into the draft and updates incrementally; the draft is delivered as one message that grows as the agent works; the final answer SHALL be delivered as the notifying final message. Interim deliveries to the draft SHALL be silent.

#### Scenario: Interim thinking is delivered as its own message when it closes
- **WHEN** the agent produces a thinking block and the thinking level is summary or full
- **THEN** the system delivers the thinking block as part of the growing draft

#### Scenario: Interim tool action is delivered as its own message when it is emitted
- **WHEN** the agent emits a tool action block
- **THEN** the system adds it to the draft to be flushed with accumulated blocks

#### Scenario: Final answer is delivered as the notifying final message
- **WHEN** the run completes and the final answer is available
- **THEN** the system delivers the final answer as the final notifying rich message

### Requirement: Render tool actions in the stream
The system SHALL render each tool action the agent performs as a `Preformatted`
(code) block delivered as its own message.

#### Scenario: Tool action rendered as code
- **WHEN** the agent runs a tool and the tool-action level is summary or full
- **THEN** the system delivers a separate message containing a `Preformatted`
  block naming the tool and its argument

### Requirement: Render thinking in the stream
The system SHALL render the agent's thinking as a collapsible details-style
block with a summary and expandable content inside the streamed message.

#### Scenario: Thinking rendered as quotation
- **WHEN** the agent produces thinking and the thinking level is summary or full
- **THEN** the system adds a `BlockQuotation` block with the thinking to the
  streamed draft

#### Scenario: Thinking rendered as details block
- **WHEN** the agent produces thinking and the thinking level is summary or full
- **THEN** the system adds a details block with a summary and the thinking
  content to the streamed draft

### Requirement: Distinguish content blocks by style
The system SHALL render each kind of block with a distinct Telegram block type,
so the user can tell them apart at a glance: thinking as a collapsible details
block, tool actions as Preformatted (code), and the final answer as a rich
block. The final answer SHALL NOT be rendered as a quotation, so it is never
confused with thinking.

#### Scenario: Thinking and answer are visually distinct
- **WHEN** a run streams both thinking and the final answer
- **THEN** the thinking is rendered as a collapsible details block and the
  final answer as a rich block, so the user can tell the answer apart from the
  thinking

### Requirement: Finalise only when the run completes
The system SHALL deliver the final answer only when the run completes
successfully; the interim content is delivered as it finalises, and the final
answer is sent as the final notifying rich message.

#### Scenario: Final answer delivered at run completion
- **WHEN** the run completes and the final answer is appended
- **THEN** the system calls `sendRichMessage` to deliver the final answer with
  notifications enabled

### Requirement: Always deliver the final answer
The system SHALL always deliver the final answer, even when the agent produces
no final text, so every run ends with a closing notifying message.

#### Scenario: Finalise with an action summary when the answer is empty
- **WHEN** the run completes but the agent produces no final answer text
- **THEN** the system delivers a closing notifying message with a short summary
  of the actions the agent taken, so the user always receives a closing message

### Requirement: Fall back for non-private chats
The system SHALL only use the Draft API for private chats, where it is allowed.

#### Scenario: Non-private chat falls back
- **WHEN** the run runs for a chat that is not a private chat
- **THEN** the system delivers the run with the plain message path instead of a
  draft

### Requirement: Final answer delivered via rich message blocks
The system SHALL deliver the final answer via `sendRichMessage` with structured rich blocks (paragraph, heading, preformatted, details, list), matching the interim block delivery path, and SHALL NOT deliver the final answer as plain text with a `MessageEntity` array.

#### Scenario: Final answer uses rich blocks, not entities
- **WHEN** the run completes and the final answer is available
- **THEN** the system delivers the final answer via `sendRichMessage` with rich blocks, not via a plain-text entities message

### Requirement: Messages include footer statusline block
The system SHALL include a footer statusline block in every rich message it delivers during a run (start draft, interim stream blocks, and final answer), when the statusline is enabled in configuration.

#### Scenario: Footer statusline present on streamed messages
- **WHEN** the statusline is enabled and a run delivers rich messages
- **THEN** each delivered message includes a `footer` block with the current statusline text

### Requirement: Stream blocks include reports
The system SHALL treat report blocks (compaction, retry, summarization) as stream blocks delivered via the same interim delivery path as thinking and tool actions, so all interim content is delivered as it finalises.

#### Scenario: Report delivered via stream path
- **WHEN** a run streams a report block alongside thinking and tool actions
- **THEN** the report is delivered via the interim stream path as its own silent rich message

### Requirement: Draft message has a single footer
The system SHALL keep a single draft message per run that accumulates all stream blocks and updates incrementally, and it SHALL show exactly one footer statusline block at the end of the draft, replacing any previous footer on each update rather than accumulating multiple footers.

#### Scenario: Draft accumulates blocks with one footer
- **WHEN** a run streams multiple blocks into a draft message
- **THEN** the draft accumulates all blocks and has a single footer statusline at the bottom, not one footer per block

### Requirement: Paragraph messages prefixed with 💬
The system SHALL prefix every common (paragraph) message — interim streamed paragraphs and the final answer — with the 💬 symbol, and SHALL NOT prefix report, tool, or thinking blocks.

#### Scenario: 💬 prefix on common messages
- **WHEN** a run streams a paragraph block or delivers the final answer
- **THEN** the paragraph text starts with 💬, while thinking, tool, and report blocks are unmodified

### Requirement: Stream buffer message every ~30 seconds
**Update (notification policy):** buffer messages are interim deliveries and SHALL be sent with `disable_notification=true`; only the run's final message notifies.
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

### Requirement: Mid-run answer streamed live as its own message
When the agent produces a mid-run answer block (`BlockAnswer`) before the run completes, the system SHALL hold it as the newest undelivered answer and SHALL deliver an answer as its own rich message (final-message pattern, 💬 for prose) only when a later answer block proves it was mid-run.

#### Scenario: Answer released when a later answer proves it was mid-run
- **WHEN** a `BlockAnswer` arrives while the run is active and an earlier answer is being held
- **THEN** the system closes the current draft stream, flushes the 30-second buffer message, delivers the held answer via `sendAnswerBlocks` (💬 for prose), and restarts the draft stream for subsequent blocks

#### Scenario: The newest answer is held
- **WHEN** a `BlockAnswer` arrives and no later answer block arrives before the run finalises
- **THEN** that text is not delivered as an interim message, and finalise delivers it as the run's final answer message

#### Scenario: Each released answer triggers its own cycle
- **WHEN** several `BlockAnswer` blocks arrive during a run
- **THEN** every answer except the newest one is delivered during the run, each after its own buffer flush

### Requirement: Final answer stays clean of mid-run text
When a run finalises, the final answer delivered by `StreamFinaliseHandler` SHALL contain only the agent's true final output and SHALL NOT include any mid-run answer text that was already delivered live.

#### Scenario: Final answer does not repeat mid-run text
- **WHEN** the run finalises after one or more mid-run `BlockAnswer` blocks were streamed live
- **THEN** the final answer message contains only the agent's final output, with no mid-run answer text appended

#### Scenario: Final answer identical to a live mid-run answer is not re-sent
- **WHEN** the run-end outcome carries the same text as an answer already delivered live mid-run
- **THEN** the system does not send that text a second time
- **AND** the answer is still delivered exactly once as its own rich message

### Requirement: Only the run's final message notifies
Interim deliveries of a run — the ~30-second buffer messages, the buffer flushed before a released answer, released mid-run answers, and safety-net batch finalisation — SHALL be sent with `disable_notification=true`. Exactly one message per run, the run's final answer, SHALL be sent with notification enabled.

#### Scenario: Mid-run answer arrives silently
- **WHEN** a mid-run answer is released and delivered as its own message
- **THEN** that message is sent with `disable_notification=true`

#### Scenario: Buffer messages arrive silently
- **WHEN** the system sends a buffer message, either from the ~30-second window or from the flush that precedes a released answer
- **THEN** that message is sent with `disable_notification=true`

#### Scenario: The final answer is the one notifying message
- **WHEN** a run finalises after interim deliveries
- **THEN** exactly one message of that run — the final answer — is sent with notification enabled

### Requirement: Native draft stop button stops the run

The system SHALL treat Telegram's native "stop generation" action on a rich message draft as a stop request for the run that owns the draft: it SHALL parse the `stopped_message_generation` update and stop that run the same way the stop command stops it.

#### Scenario: Stop button press stops the agent run

- **WHEN** the user presses the stop button shown on a draft the bot sent with a stop control
- **THEN** the system stops the agent run for the chat that owns the draft and acknowledges the stop to the user

#### Scenario: Stop request is resolved through the draft when the reported chat is unusable

- **WHEN** a `stopped_message_generation` update arrives whose reported chat does not identify a chat with a run in flight
- **THEN** the system resolves the request from the draft it tracks for the run and stops that run instead of ignoring the request

#### Scenario: Stopped run keeps the content the user already saw

- **WHEN** a run is stopped while a draft still holds content the user has seen
- **THEN** the system delivers that content as a real message before the acknowledgement, so nothing already streamed is lost when the draft disappears

#### Scenario: A stopped run notifies once

- **WHEN** a run ends because the user stopped it
- **THEN** streamed content and any answer held for delivery arrive without notifications and the stop acknowledgement is the run's single notifying message

#### Scenario: Stop request for an unknown chat is ignored

- **WHEN** a stop request cannot be matched to any chat with a run or a tracked draft
- **THEN** the system leaves every run untouched and records that the request could not be resolved
