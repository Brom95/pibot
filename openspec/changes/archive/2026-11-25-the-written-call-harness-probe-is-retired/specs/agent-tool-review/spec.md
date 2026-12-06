# Spec Delta

## ADDED Requirements

### Requirement: A standing measure does not read the harness's private files

The system SHALL NOT hold a standing measure of this repository that reads the harness's private source files to
answer a question about this repository's behaviour. A question about the harness's own machinery is answered
through what the harness documents; where it cannot be, it is recorded as a question this repository does not
answer.

#### Scenario: The behaviour has a guard that does not import the harness

- **WHEN** a measure asks whether a written tool call is answered inside the run
- **THEN** the guard standing for it asks the boundary through the protocol and the message shape the harness
  documents, and no standing test imports the harness's internal modules to prove the same thing

#### Scenario: A machine where the harness cannot be reached

- **WHEN** a check needs the harness's own code and this machine does not expose it where the check expected
- **THEN** the answer names what was looked for and says the question is not answered here, rather than failing a
  suite or composing a path the machine never gave