# Spec Delta

## ADDED Requirements

### Requirement: An agent-side fact reaches the daemon journal once

Where a unit's journal line reaches the daemon through the harness process's error stream, the unit SHALL NOT also write that line to the daemon's journal by a path of its own. One agent-side fact SHALL appear once in the journal the machine reads, and the record of the process it came from SHALL stay with it.

#### Scenario: A line the daemon already logs

- **WHEN** a session runs in a mode whose error stream the daemon logs, and the unit has a line to journal
- **THEN** the journal holds that line once, carrying the record of the process it came from, and holds no second copy of it written by the unit

#### Scenario: The line is not lost with the second path

- **WHEN** the unit's own journal path is removed from a unit that writes to the error stream
- **THEN** the line still reaches the journal the machine reads, and the reading that names which process wrote it is unchanged