## MODIFIED Requirements

### Requirement: Deliver report blocks as they finalise
The system SHALL deliver each mid-run report block (compaction, retry, summarization) as its own rich message when it is emitted, instead of accumulating it into a run draft and flushing at finalisation. Report deliveries SHALL be silent; the delivered report block SHALL be collapsed by default. A chat whose cadence is a delivery window is the exception this sentence has to name: its report is one of the interim blocks that window gathers, silent and collapsed there as well.

#### Scenario: Compaction report is delivered as its own message
- **WHEN** the agent emits a compaction report block
- **THEN** the system delivers the compaction report block as its own rich message immediately, silently and collapsed

#### Scenario: Retry report is delivered as its own message
- **WHEN** the agent emits a retry report block
- **THEN** the system delivers the retry report block as its own rich message immediately, silently and collapsed

#### Scenario: A report of a chat in a window joins that window

- **WHEN** the agent emits a report block for a chat whose cadence is a 15-second or 30-second window
- **THEN** the system accumulates that report into the open slot instead of sending it as a message of its own, and delivers it silent and collapsed in the window's message
