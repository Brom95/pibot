# Spec Delta

## MODIFIED Requirements

### Requirement: Deliver stream blocks as they finalise

The system SHALL deliver interim stream blocks to the chat by accumulating them into a single draft
message per run: all mid-run content (thinking, tool action, text message, report) accumulates into
the draft and updates incrementally. A block reaches the draft as soon as it opens - while the
thinking, the tool call or the answer it reports is still going - and grows there as the agent works;
the final answer SHALL be delivered as the notifying final message. Interim deliveries to the draft
SHALL be silent.

#### Scenario: Interim thinking is delivered as its own message when it closes

- **WHEN** the agent produces a thinking block and the thinking level is summary or full
- **THEN** the system delivers the thinking block as part of the growing draft

#### Scenario: Interim tool action is delivered as its own message when it is emitted

- **WHEN** the agent emits a tool action block
- **THEN** the system adds it to the draft to be flushed with accumulated blocks

#### Scenario: A tool call is in the draft before it ends

- **WHEN** the agent opens a tool call and the tool-action level is full
- **THEN** the draft carries the block naming that call and its arguments while the call is still
  running

#### Scenario: Final answer is delivered as the notifying final message

- **WHEN** the run completes and the final answer is available
- **THEN** the system delivers the final answer as the final notifying rich message

### Requirement: Render tool actions in the stream

The system SHALL render each tool action the agent performs in the streamed draft as a collapsible
block naming the tool and, inside it, the tool's arguments as preformatted text and - once the call
closed - what the tool returned, also as preformatted text.

#### Scenario: Tool action rendered as code

- **WHEN** the agent runs a tool at the full tool-action level
- **THEN** the streamed draft carries the tool's arguments in a preformatted block, in the order the
  call carried them

#### Scenario: The finished call carries what it returned

- **WHEN** a tool call the draft already shows closes
- **THEN** the same block in the draft carries what the tool returned, in a preformatted block of its
  own

## ADDED Requirements

### Requirement: One tool call keeps one slot of the draft

The system SHALL keep one slot of the growing draft, and one entry of the interim batch, for one tool
call: the finished call takes the place the open line of that call held, and a call the interface has
never seen arrives as a block of its own rather than overwriting another call's block.

#### Scenario: The finished call takes its own line's place

- **WHEN** a draft shows an open tool call and that call finishes
- **THEN** the draft shows the finished rendering in the position the open line held
- **AND** the draft carries no second block for that call

#### Scenario: Two calls of one tool stay two blocks

- **WHEN** a run has two calls of one tool open and only the second one closes
- **THEN** only the block of the second call changes, and the first call keeps its own block
