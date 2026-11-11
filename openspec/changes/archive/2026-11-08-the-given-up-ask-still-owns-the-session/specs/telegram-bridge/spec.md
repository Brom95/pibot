# telegram-bridge: specification delta

## ADDED Requirements

### Requirement: A save of the run record is never stolen by another save

The bridge SHALL write its run record and its open questions so that two saves at once cannot take each other's
temporary file, and a save that did not land SHALL be reported as a fact about the file it named. A record the
centre believes it wrote SHALL be the record on disk.

#### Scenario: Two controls write at the same moment

- **WHEN** a stop give-up and a handoff both save the run record while each other is in flight
- **THEN** both saves land, no rename fails with a missing temporary file, and the journal carries no
  `cannot replace` line

#### Scenario: The file that cannot be written is named

- **WHEN** the store cannot write its file at all
- **THEN** the journal names that file and the operation, and the centre keeps what it holds in memory
