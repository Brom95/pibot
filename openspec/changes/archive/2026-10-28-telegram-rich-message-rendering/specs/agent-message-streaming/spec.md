# agent-message-streaming

## MODIFIED Requirements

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
