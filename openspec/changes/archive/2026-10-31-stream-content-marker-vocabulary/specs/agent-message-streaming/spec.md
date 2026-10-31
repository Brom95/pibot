# Spec Delta

## MODIFIED Requirements

### Requirement: Distinguish content blocks by style
The system SHALL render each kind of block with a distinct style so the user can tell them apart at a glance: thinking as a collapsible `details` block marked with `🧠`, tool actions as collapsible `details` blocks marked with `🔧`, reports as collapsible `details` blocks marked with `📋`, prose as `paragraph` blocks marked with `💬`, and section anchors as `paragraph` blocks marked with `🔖`. The final answer SHALL NOT be rendered as a quotation, so it is never confused with thinking.

#### Scenario: Thinking and answer are visually distinct
- **WHEN** a run streams both thinking and the final answer
- **THEN** the thinking is rendered as a collapsible `details` block and the final answer as paragraph, heading, list, preformatted and quote blocks, so the user can tell the answer apart from the thinking

#### Scenario: Tool actions read as a compact list of marked summaries
- **WHEN** a run streams several tool actions
- **THEN** each is rendered as a collapsed `details` block whose summary starts with `🔧`, so the run reads as a compact marked list until expanded

### Requirement: Paragraph messages prefixed with 💬
The system SHALL prefix every common (paragraph) message — interim streamed paragraphs and the final answer prose — with the `💬` marker, exactly once per block, and SHALL NOT prefix report, tool, thinking or section-anchor blocks with `💬`. Markers are applied by content kind through the shared marker vocabulary, and a rendered marker literal is never written inline by a delivery path.

#### Scenario: 💬 prefix on common messages
- **WHEN** a run streams a paragraph block or delivers the final answer prose
- **THEN** the paragraph text starts with `💬`, while thinking, tool, and report blocks carry their own markers instead

#### Scenario: A paragraph is marked once
- **WHEN** a prose block passes through more than one delivery stage on its way to a message
- **THEN** the delivered paragraph starts with exactly one `💬` marker, not a repeated prefix

#### Scenario: Section anchors are not marked with 💬
- **WHEN** a section anchor paragraph is streamed to the draft
- **THEN** it starts with the section marker `🔖` and not with `💬`

### Requirement: Stream buffer message every ~30 seconds
**Update (notification policy):** buffer messages are interim deliveries and SHALL be sent with `disable_notification=true`; only the run's final message notifies.
**Update:** 💬 prose paragraphs SHALL be excluded from buffer accumulation by their content kind, not by scanning the rendered text of a block for a `💬 ` prefix. The draft stream sends 💬 prose messages immediately; the ~30s buffer only collects thinking/tool/report interim blocks and must NOT re-send 💬 prose paragraphs.

#### Scenario: Buffer message sent when no blocks arrive
- **WHEN** a run is streaming and no new block has arrived for approximately 30 seconds
- **THEN** the system sends a new separated rich message containing the current buffer, and starts a new buffer stream

#### Scenario: 💬 prose excluded from buffer
- **WHEN** a prose paragraph is streamed to the draft
- **THEN** the ~30-second buffer does not accumulate or re-send it, and this decision does not depend on the block's rendered text

#### Scenario: Buffer message visible for non-private chats
- **WHEN** the run runs for a chat that is not a private chat
- **THEN** the buffer message is still delivered via `sendRichMessage` (not the Draft API), so it is visible regardless of chat type

#### Scenario: Buffer message prefix
- **WHEN** the system sends a buffer message
- **THEN** the message is a common (paragraph) message marked with `💬`; thinking, tool, report, and prose paragraphs are never re-sent by the buffer

### Requirement: Draft sent exactly once per content
Draft messages SHALL be sent exactly once per unique content state. The `saveDraft` method SHALL skip delivery when the serialized blocks content hash matches the last-sent draft hash (`lastDraftHash`). The serialized content SHALL describe each block completely: its type, its text or rich runs, its collapsible summary, and every block nested under it.

#### Scenario: Identical draft skipped
- **WHEN** `saveDraft` is called with content identical to the last-sent draft
- **THEN** delivery is skipped and the draft is not sent twice

#### Scenario: A new collapsible is not identical content
- **WHEN** an interim update adds a collapsible block whose summary or nested text differs from the collapsibles already in the draft
- **THEN** the serialized content differs from the last-sent draft and the draft is sent again

## ADDED Requirements

### Requirement: Content kinds share one marker vocabulary
The system SHALL derive every content marker from a single vocabulary that maps each content kind to one marker: prose `💬`, thinking `🧠`, tool action `🔧`, report `📋`, section anchor `🔖`. A content kind SHALL NOT be marked with a marker belonging to another kind, a block SHALL NOT carry more than one marker, and the same kind SHALL be marked identically wherever it is rendered.

#### Scenario: Report marker is identical in every render path
- **WHEN** a report block is rendered by the batch path and by the interim stream path
- **THEN** both deliver a `details` block whose summary is `📋 Report`

#### Scenario: Thinking marker appears in the summary only
- **WHEN** a thinking block is streamed to the draft
- **THEN** the `🧠` marker appears in the `details` summary and is not prepended to the nested thinking content

#### Scenario: Unmarked kinds stay unmarked
- **WHEN** preformatted or quoted content is delivered
- **THEN** no content marker is prepended to it

### Requirement: Draft section anchors are marked paragraphs
The system SHALL render a streamed section anchor (an agent-authored heading inside a run) as a `paragraph` block at ordinary body size whose text starts with `🔖` followed by the anchor text, and SHALL NOT render it as a `heading` block. Markdown headings in the final answer SHALL keep rendering as `heading` blocks sized from their markdown level (1-6).

#### Scenario: Agent section heading in a run
- **WHEN** the agent emits a section heading during a run and it is streamed to the draft
- **THEN** the draft contains a `paragraph` block starting with `🔖` and the delivered draft contains no `heading` block produced for that anchor

#### Scenario: Final answer headings keep their structure
- **WHEN** the final answer contains markdown headings
- **THEN** the delivered final message contains `heading` blocks whose sizes match the markdown heading levels

#### Scenario: Section anchor keeps the draft quiet
- **WHEN** a run streams a section anchor together with prose, thinking and tool blocks
- **THEN** every one of those blocks renders at the same body size and is recognisable only by its marker

### Requirement: Over-long prose keeps its marker
The system SHALL split over-long prose into multiple blocks so that the delivered marker is always present at the start of the first chunk and no delivered rich text exceeds Telegram's block length limit. The length budget SHALL account for the marker that the system prepends, so splitting never leaves a marked block over the limit.

#### Scenario: Long prose is split with its marker intact
- **WHEN** a prose block longer than the rich-text budget is delivered
- **THEN** it is delivered as several blocks, the first of which starts with the `💬` marker, and no block exceeds the limit

### Requirement: One footer per delivered message
Each delivered message SHALL carry one footer of each kind, not one per content block. The statusline footer block SHALL appear once, as the message's last block. A collapsible labeled with the report marker — the run's report footer — SHALL appear once per message: when several report blocks land in the same message, their content SHALL nest inside that single footer, in delivery order, and no report content shall be lost.

#### Scenario: Several report blocks share one footer
- **WHEN** one message accumulates a compaction report and a retry report
- **THEN** the message carries ONE collapsible labeled with the report marker
- **AND** that collapsible nests both report texts in delivery order

#### Scenario: Statusline footer appears once and last
- **WHEN** a message carries header elements, content blocks and footer elements
- **THEN** exactly one footer block is delivered, as the message's last block
- **AND** no footer block appears among the content blocks
