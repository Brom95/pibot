# Spec Delta

## ADDED Requirements

### Requirement: The agent's working text keeps a block of its own

The system SHALL deliver the agent's private working text -- its reasoning and the record of what it did -- as blocks that name themselves (`🧠` for reasoning, `🔧` for a tool action), and SHALL NOT carry any of that text into the prose of an answer or mark it with the prose marker. Keeping the stream was chosen by the reader; dressing it as the answer was not.

#### Scenario: A reasoning fragment reaches the chat as its own block

- **WHEN** a run streams reasoning that is not the answer
- **THEN** the draft shows it as a `details` block with the thinking summary, and no paragraph of the answer contains it

#### Scenario: A tool action reaches the chat as its own block

- **WHEN** a run performs a tool action at the full detail level
- **THEN** the draft shows it as a `details` block whose summary names the action, and no paragraph of the answer contains it

#### Scenario: The final answer stays the only prose

- **WHEN** a run finalises after streaming working text
- **THEN** the notifying final message carries the run's answer and none of the working text that came before it

## MODIFIED Requirements

### Requirement: Distinguish content blocks by style

The system SHALL render each kind of block with a distinct style so the user can tell them apart at a glance: thinking as a `details` block marked with `🧠`, tool actions as `details` blocks marked with `🔧`, reports as collapsible `details` blocks marked with `📋`, prose as `paragraph` blocks marked with `💬`, and section anchors as `paragraph` blocks marked with `🔖`. In the live run stream the thinking and tool blocks SHALL be open, so the working text reads without a tap, while a report block stays collapsed by default. The final answer SHALL NOT be rendered as a quotation, so it is never confused with thinking.

#### Scenario: Thinking and answer are visually distinct

- **WHEN** a run streams both thinking and the final answer
- **THEN** the thinking is rendered as an open `details` block and the final answer as paragraph, heading, list, preformatted and quote blocks, so the user can tell the answer apart from the thinking

#### Scenario: Tool actions read as a compact list of marked summaries

- **WHEN** a run streams several tool actions
- **THEN** each is rendered as a marked `details` block whose summary starts with `🔧`, open in the live run stream, so the run reads as a marked list of what the agent side did

#### Scenario: A report stays a collapsed notice

- **WHEN** a run emits a report block beside its working text
- **THEN** the report is rendered collapsed, because the ruling about open blocks covers reasoning and tool actions, not notices about the run
