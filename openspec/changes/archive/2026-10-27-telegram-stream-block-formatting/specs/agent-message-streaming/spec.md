# Spec Delta

## MODIFIED Requirements

### Requirement: Render thinking in the stream
The system SHALL render the agent's thinking as a message block carrying a
`Thinking` heading and the thinking text as the block body content inside the
streamed message.

#### Scenario: Thinking rendered as quotation
- **WHEN** the agent produces thinking and the thinking level is summary or full
- **THEN** the system adds a block with heading `Thinking` and the thinking text
  as its body to the streamed draft

### Requirement: Render tool actions in the stream
The system SHALL render each tool action the agent performs as a `Preformatted`
(code) block delivered as its own message.

#### Scenario: Tool action rendered as code
- **WHEN** the agent runs a tool and the tool-action level is summary or full
- **THEN** the system delivers a separate message containing a `Preformatted`
  block naming the tool and its argument

### Requirement: Distinguish content blocks by style
The system SHALL render each kind of block with a distinct Telegram block type,
so the user can tell them apart at a glance: thinking as a block with a
`Thinking` heading and body, tool actions as `Preformatted` (code), and the
final answer as plain `Text`. The final answer SHALL NOT be rendered as a
thinking block, so it is never confused with thinking.

#### Scenario: Thinking and answer are visually distinct
- **WHEN** a run streams both thinking and the final answer
- **THEN** the thinking is rendered as a block with a `Thinking` heading and body
  and the final answer as plain `Text`, so the user can tell the answer apart
  from the thinking
