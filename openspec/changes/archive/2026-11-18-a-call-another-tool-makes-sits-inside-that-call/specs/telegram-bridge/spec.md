# Spec Delta

## MODIFIED Requirements

### Requirement: Stream tool actions as silent messages

The system SHALL stream agent tool actions as separate silent messages during a turn, except for a tool action
that another tool action made, which is shown inside the block of the action that made it rather than as a
message of its own. Tool actions stay gated by the per-chat tool-action detail level (off, summary, or full),
each rendered as a collapsible `details` block with a summary and nested content. In the live run stream the
block SHALL be open, so a reader sees what the agent side did without expanding each action; a tool action
SHALL NEVER be rendered as the prose of an answer.

#### Scenario: Tool actions are suppressed

- **WHEN** the tool-action detail level is off and the agent performs tool actions
- **THEN** the system delivers no tool-action messages
- **AND** a tool action another tool action made is not delivered either, since the action that made it is
  what this level hides

#### Scenario: Tool actions are summarized

- **WHEN** the tool-action detail level is summary and the agent performs tool actions
- **THEN** the system delivers a single updating status describing the current tool action

#### Scenario: Tool actions are detailed

- **WHEN** the tool-action detail level is full and the agent performs tool actions
- **THEN** the system delivers a separate silent message for each tool action the agent itself asked for, each
  carrying its own `details` block that is open in the live run stream
- **AND** a tool action another tool action made is carried inside the `details` block of the action that made
  it, and adds no message of its own

#### Scenario: Over-length tool action is split

- **WHEN** a tool-action message does not fit in one message
- **THEN** the system splits it into multiple messages without truncating the content
- **AND** blocks placed inside a `details` block count towards what the transport takes, the way the transport
  counts them, so a call block holding the calls it made is divided rather than refused

#### Scenario: An over-length tool block says what it left out

- **WHEN** the text of a tool block runs past what this presentation can carry
- **THEN** the system delivers the part that fits
- **AND** the delivered block states how much was left out and where the whole text can be read

#### Scenario: Nothing is left out without saying so

- **WHEN** any part of a tool call's arguments or result is not delivered
- **THEN** the delivered block states that fact and its measured size