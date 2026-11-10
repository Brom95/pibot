# diagnostic-journal Specification

## Purpose
Keep the daemon's journal an observable the operator can read. The journal carries one record for each thing that changed and no record for progress that changes nothing, a successful interface answer is recorded by method, outcome and size while a failed one keeps the reason the interface named, and one switch restores the whole agent stream when a human asks for it.

## Requirements

### Requirement: The journal carries one record per signal

The system SHALL write at most one journal record for each thing that changed, and SHALL NOT write a record for
progress that changes nothing. Where an operator needs the dropped detail, the system SHALL offer one switch that
restores it. A successful interface answer SHALL be recorded as its method, its outcome and its size; a failed one
SHALL keep the reason the interface named.

#### Scenario: A streamed delta is not a signal

- **WHEN** the agent streams partial output of a message or a tool argument
- **THEN** the journal carries no record for that delta

#### Scenario: A state change is a signal

- **WHEN** a turn, a message or a tool execution opens or closes
- **THEN** the journal carries exactly one record naming it

#### Scenario: The stream is asked for

- **WHEN** the operator starts the daemon with the agent-event switch on
- **THEN** every agent event is recorded, as it was before the switch existed

#### Scenario: An interface answer fails

- **WHEN** the interface answers a call with a failure
- **THEN** the record carries the method, the size of the answer and the reason the interface named, because that
  reason is the only witness

### Requirement: The journal carries what the agent process writes to its error stream

The system SHALL read the agent process error stream as it arrives and write each line into the daemon's own log naming
the process it came from, and SHALL keep enough of the tail of that stream for the message that reports the process
gone. An extension's one-line message SHALL be findable in the journal of the process that ran it.

#### Scenario: An extension logs one line while the run is alive

- **WHEN** the agent process writes one line to its error stream during a run
- **THEN** `journalctl --user -u pibot.service` carries that line, named by the process that wrote it, before the run
  ends

#### Scenario: The process dies

- **WHEN** the agent process exits with something on its error stream
- **THEN** the exit answer still carries the tail of that stream, as it does today

#### Scenario: The stream says nothing

- **WHEN** the agent process writes nothing to its error stream
- **THEN** the journal gains nothing from this plumbing
