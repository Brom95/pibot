# diagnostic-journal Specification Delta

## ADDED Requirements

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
