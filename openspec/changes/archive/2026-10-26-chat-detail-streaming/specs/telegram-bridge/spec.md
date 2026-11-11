# Spec Delta

## ADDED Requirements

### Requirement: Stream tool actions as silent messages
The system SHALL stream agent tool actions as separate silent messages during a turn, gated by the per-chat tool-action detail level (off, summary, or full).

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

### Requirement: Render thinking with rich formatting
The system SHALL render delivered agent thinking with rich formatting and split it across multiple messages when it does not fit in one, without truncating the content.

#### Scenario: Rich thinking rendering
- **WHEN** thinking is delivered at the summary or full level
- **THEN** the system renders it using rich message formatting

#### Scenario: Split over-length thinking
- **WHEN** thinking content does not fit in one message
- **THEN** the system splits it into multiple messages without truncating the content

## MODIFIED Requirements

### Requirement: Deliver silent agent thinking
The system SHALL deliver agent thinking without user notifications, gated by the per-chat thinking detail level (off, summary, or full).

#### Scenario: Deliver silent thinking
- **WHEN** the thinking detail level is off and the agent produces thinking
- **THEN** the system delivers no thinking content

#### Scenario: Deliver silent thinking summary
- **WHEN** the thinking detail level is summary and the agent produces thinking
- **THEN** the system delivers a condensed summary of the thinking with notifications disabled

#### Scenario: Deliver silent thinking in full
- **WHEN** the thinking detail level is full and the agent produces thinking
- **THEN** the system delivers the thinking content with notifications disabled

#### Scenario: Deliver silent tool action during run
- **WHEN** the agent produces a tool action during a run
- **THEN** the system delivers the tool action with notifications disabled
