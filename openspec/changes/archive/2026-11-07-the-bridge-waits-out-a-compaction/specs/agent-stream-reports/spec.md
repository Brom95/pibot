# Spec Delta

## Purpose

A mid-run report about a long operation tells the reader what stage the operation is at, and a long wait keeps saying that it is still a wait.

## ADDED Requirements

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
