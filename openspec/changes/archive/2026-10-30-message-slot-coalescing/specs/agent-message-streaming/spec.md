# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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

### Requirement: Relaunch stream draft every 30 seconds
The system SHALL relaunch (push a draft update for) an active stream draft every 30 seconds if no new block has arrived, so a user who left the chat receives a re-notification and does not have to wait for the next new stream to see the draft again.

#### Scenario: Draft relaunch re-notifies idle users
- **WHEN** a run draft has been active for 30 seconds without new blocks
- **THEN** the system pushes a draft update to relaunch the stream and re-notify the user
