# agent-message-streaming Specification

## MODIFIED Requirements

### Requirement: Deliver stream blocks as they finalise
The system SHALL deliver each interim stream block (thinking, tool action) as its
own rich message when the block finalises, instead of accumulating it into a run
draft and flushing at finalisation. Interim deliveries SHALL be silent; the
delivered interim block SHALL be collapsed by default; the final answer SHALL be
delivered as the notifying final message.

#### Scenario: Interim thinking is delivered as its own message when it closes
- **WHEN** the agent produces a thinking block and the thinking level is summary or full
- **THEN** the system delivers the thinking block as its own rich message immediately
  when the block finalises, silently and collapsed

#### Scenario: Interim tool action is delivered as its own message when it is emitted
- **WHEN** the agent emits a tool action block
- **THEN** the system delivers the tool action block as its own rich message
  immediately, silently and collapsed, flushing any pending thinking block first

#### Scenario: Final answer is delivered as the notifying final message
- **WHEN** the run completes and the final answer is available
- **THEN** the system delivers the final answer as the final notifying rich message
  and interim blocks were already delivered as their own silent messages
