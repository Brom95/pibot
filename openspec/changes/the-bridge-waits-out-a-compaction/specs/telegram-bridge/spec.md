# Spec Delta

## Purpose

A wait the agent is still working on is not a failure, and the reader of a long operation is told what is being waited for and how it ended.

## ADDED Requirements

### Requirement: A long operation the agent started is waited out

The system SHALL treat an operation the agent has begun and not finished as work in progress rather than as a stalled connection: it keeps the agent process and the pending request, reports what is running, and gives up only when the process has gone quiet with no operation of the agent in flight, when the request's own deadline expires, or when the reader stops it.

#### Scenario: A compaction outlives any wait the bridge finds convenient

- **WHEN** the agent begins a context compaction that takes minutes
- **THEN** the system keeps the same agent process and the same run, and delivers the answer that follows the compaction
- **AND** no agent process is replaced and no request is re-sent while that compaction is in flight

#### Scenario: Silence with nothing in flight is still a broken client

- **WHEN** the agent has sent no message for the silence the system wrote down and no operation of the agent is known to be running
- **THEN** the system abandons the request, records which reason it saw, and replaces the agent process by the existing recovery path

#### Scenario: The wait ends with the process

- **WHEN** the agent process exits while a request is waiting
- **THEN** every request waiting on that process returns at once with a process-gone error rather than waiting for a deadline

#### Scenario: The reader can stop the wait

- **WHEN** the reader stops a run whose agent is inside a long operation
- **THEN** the stop reaches the agent, the operation ends as cancelled, and the reader is told it was cancelled rather than completed

## MODIFIED Requirements

### Requirement: Detect agent process death

The system SHALL treat the `pi` process exiting as an observable event and
report it to the manager immediately, without waiting for a request timeout,
and SHALL release every request still waiting on that process at the same
moment, so that no sender is left waiting for an answer a dead process can no
longer write.

#### Scenario: Death is reported during a send

- **WHEN** the agent process exits while a prompt send is in flight
- **THEN** the system returns a process-exited error to the caller instead of
  blocking until the request timeout

#### Scenario: The wait does not outlive the process

- **WHEN** a request is waiting for a response and the agent process exits before that response
- **THEN** the request returns with the process-gone error within the bound the agent adapter wrote down, and never at a response deadline
