# agent-stream-reports Specification

## Purpose
Stream mid-run status reports (compaction, retry, summarization) as distinct blocks in the agent message stream, so users see important context such as when the agent's context is compacted or a run is retrying after an error.

## Requirements

### Requirement: Deliver report blocks as they finalise
The system SHALL deliver each mid-run report block (compaction, retry, summarization) as its own rich message when it is emitted, instead of accumulating it into a run draft and flushing at finalisation. Report deliveries SHALL be silent; the delivered report block SHALL be collapsed by default.

#### Scenario: Compaction report is delivered as its own message
- **WHEN** the agent emits a compaction report block
- **THEN** the system delivers the compaction report block as its own rich message immediately, silently and collapsed

#### Scenario: Retry report is delivered as its own message
- **WHEN** the agent emits a retry report block
- **THEN** the system delivers the retry report block as its own rich message immediately, silently and collapsed

### Requirement: Render reports in the stream
The system SHALL render each mid-run report as a status-style block delivered as its own message, so the report is visually distinct from thinking, tool actions, and the final answer.

#### Scenario: Report rendered as status
- **WHEN** the agent emits a report block (compaction, retry, summarization)
- **THEN** the system delivers a separate message containing the report text in a status-style block
