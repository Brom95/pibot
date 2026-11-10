# diagnostic-journal Specification Delta

## ADDED Requirements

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
