# telegram-bridge Diff

## MODIFIED Requirements

### Requirement: Present a contextual command set
The system SHALL present two command sets and choose between them based on the
user's session state:

- **Home set** (no bound session): `/start`, `/help`, `/new`, `/project`,
  `/info`, `/logs`.
- **Session set** (bound session): `/new`, `/status`, `/compact`, `/stop`,
  `/detach`, `/logs`, `/thinking`.

The home set carries navigation and starting work; the session set carries
controlling the running session.

#### Scenario: Home commands appear with no session
- **WHEN** the user has no bound session
- **THEN** the system registers the home command set.

#### Scenario: Session commands appear in a session
- **WHEN** the user has a bound session
- **THEN** the system registers the session command set, and `/thinking` is among
  them - the reader's door to the reasoning level of the conversation's model
  (thinking-level-selection).
