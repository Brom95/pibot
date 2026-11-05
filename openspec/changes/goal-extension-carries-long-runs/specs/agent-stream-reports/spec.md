# agent-stream-reports Specification Delta

## MODIFIED Requirements

### Requirement: Deliver report blocks as they finalise
The system SHALL deliver each mid-run report block (compaction, retry, summarization, continuation) as its own rich message when it is emitted, instead of accumulating it into a run draft and flushing at finalisation. Report deliveries SHALL be silent; the delivered report block SHALL be collapsed by default.

#### Scenario: Compaction report is delivered as its own message
- **WHEN** the agent emits a compaction report block
- **THEN** the system delivers the compaction report block as its own rich message immediately, silently and collapsed

#### Scenario: Retry report is delivered as its own message
- **WHEN** the agent emits a retry report block
- **THEN** the system delivers the retry report block as its own rich message immediately, silently and collapsed

#### Scenario: Continuation report is delivered as its own message
- **WHEN** a continuation the system requested for an open goal is recorded
- **THEN** the system delivers the continuation notice as its own rich message immediately, silently and collapsed, and never as answer text of the run it continues
