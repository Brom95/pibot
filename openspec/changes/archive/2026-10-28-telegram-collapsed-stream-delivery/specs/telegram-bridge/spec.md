# telegram-bridge Specification

## MODIFIED Requirements

### Requirement: Deliver agent thinking as collapsible block
The system SHALL render delivered agent thinking as a collapsible block with a
short `Thinking` summary and the thinking content as nested block content, and
SHALL keep it collapsed by default so the user expands it to read the reasoning.

#### Scenario: Deliver collapsible thinking
- **WHEN** thinking is delivered
- **THEN** the system renders it as a collapsible block with a `Thinking` summary
  and nested content, collapsed by default

### Requirement: Stream tool actions as silent messages
The system SHALL stream agent tool actions as separate silent messages during a
turn, gated by the per-chat tool-action detail level (off, summary, or full), each
rendered as a collapsible `details` block with a summary and nested content that
stays collapsed by default.

#### Scenario: Tool actions are suppressed
- **WHEN** the tool-action detail level is off and the agent performs tool actions
- **THEN** the system delivers no tool-action messages

#### Scenario: Tool actions are summarized
- **WHEN** the tool-action detail level is summary and the agent performs tool actions
- **THEN** the system delivers a single updating status describing the current tool action

#### Scenario: Tool actions are detailed
- **WHEN** the tool-action detail level is full and the agent performs tool actions
- **THEN** the system delivers a separate silent message for each tool action

#### Scenario: Over-length tool action is split
- **WHEN** a tool-action message does not fit in one message
- **THEN** the system splits it into multiple messages without truncating the content
