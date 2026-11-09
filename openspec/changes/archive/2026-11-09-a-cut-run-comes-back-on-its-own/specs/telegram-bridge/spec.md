# telegram-bridge delta

## ADDED Requirements

### Requirement: A run the bridge cut is resumed by the bridge

The bridge SHALL name the cause of an aborted run, and when that cause is its own drain or restart it SHALL
resume the same conversation on its own, within a bounded number of attempts. An abort the reader did not
cause SHALL NOT reach him as an error he has to interpret.

#### Scenario: A restart the reader asked for does not leave him an error
- **WHEN** a run is aborted because the bridge is draining for a restart the reader asked for
- **THEN** the same conversation is resumed once the new process is up, within the bound
- **AND** the reader reads one line saying the run is being continued, not an "Agent error" line

#### Scenario: The bound is honoured
- **WHEN** resuming fails as many times as the bound allows
- **THEN** no further attempt is made
- **AND** the reader is told plainly what stopped, in words that do not ask him to resend

#### Scenario: An abort that is not the bridge's doing is named as itself
- **WHEN** a run is aborted by the reader's own stop, or with no cause the bridge can recognise
- **THEN** the report says which of them it was
- **AND** it does not pretend the work will continue
