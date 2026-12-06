# agent-stream-reports Specification

## Purpose
Stream mid-run status reports (compaction, retry, summarization) as distinct blocks in the agent message stream, so users see important context such as when the agent's context is compacted or a run is retrying after an error.

## Requirements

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

### Requirement: Render reports in the stream
The system SHALL render each mid-run report as a status-style block delivered as its own message, so the report is visually distinct from thinking, tool actions, and the final answer.

#### Scenario: Report rendered as status
- **WHEN** the agent emits a report block (compaction, retry, summarization)
- **THEN** the system delivers a separate message containing the report text in a status-style block

### Requirement: A long operation is reported at both ends, in the tense of its stage

The system SHALL report an operation the agent started and has not finished in the tense of an operation in progress, and SHALL report how that operation ended — completed, cancelled, or failed with the reason the agent gave — as its own report block. An operation that has not ended SHALL NOT be delivered in wording that reads as completed.

#### Scenario: A compaction is announced before it can be mistaken for an answer

- **WHEN** the agent begins compacting its context
- **THEN** the system delivers a report block saying the context is being compacted now, that the agent is working, and that the wait can take minutes

#### Scenario: A compaction that finished says so with the time it took

- **WHEN** the agent reports that the compaction completed
- **THEN** the system delivers a report block saying the context was compacted and carries the interval the system measured between the two events

#### Scenario: A cancelled operation is not delivered as a completed one

- **WHEN** the agent reports that the operation was cancelled
- **THEN** the system delivers a report block saying the operation was cancelled, and delivers no completion

#### Scenario: A failed operation carries the agent's own reason

- **WHEN** the agent reports that the operation failed and gives a reason
- **THEN** the system delivers a report block naming the failure and carrying the reason the agent gave, unchanged

#### Scenario: An operation that never ended never claims to have

- **WHEN** an operation was announced and its ending never reached the system
- **THEN** no completion is delivered for it, and the chat's state comes from what the process actually did rather than from an assumed finish

### Requirement: A wait that keeps going keeps saying it is a wait

While an operation the system announced is still running, the system SHALL repeat its announcement with the time elapsed, at an interval the system wrote down, so that a reader of a long wait is never left without a signal that the wait is known. Each repeat is delivered through the existing silent report path.

#### Scenario: A wait past the bound repeats itself

- **WHEN** an announced operation is still running past the bound the system wrote down
- **THEN** the system delivers the announcement again with the elapsed time, silently and collapsed, and repeats it at that bound while the operation runs

#### Scenario: A short operation owes no repeat

- **WHEN** an announced operation finishes inside the bound
- **THEN** the system delivers no repeat

#### Scenario: The repeat names the way out

- **WHEN** the system repeats the announcement of an operation the reader is able to stop
- **THEN** that repeat carries the control the reader uses to stop it

### Requirement: A published status produces no report block

The bridge SHALL NOT deliver a published status as a report block or as a message of its own. The ruling of
2026-11-03 stands: an agent's status reaches the reader as one live line, not as messages arriving
mid-stream.

#### Scenario: Publishing a status drafts no message

- **WHEN** an extension publishes a status while a run is in flight
- **THEN** no message is drafted for that status and the status line carries it
