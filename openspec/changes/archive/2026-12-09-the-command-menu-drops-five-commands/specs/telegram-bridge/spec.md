# Spec Delta

## MODIFIED Requirements

### Requirement: Present a contextual command set
The system SHALL present two command sets and choose between them based on the
user's session state:

- **Home set** (no bound session): `/start`, `/new`, `/logs`, `/reboot`.
- **Session set** (bound session): `/new`, `/compact`, `/thinking`, `/stop`,
  `/detach`, `/name`, `/logs`, `/files`, `/reboot`.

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

#### Scenario: The dropped commands are not advertised
- **WHEN** the system registers either command set
- **THEN** the registered list carries none of `/project`, `/help`, `/info`,
  `/restart` and `/status`.
## REMOVED Requirements

### Requirement: Show a compact status line

**Reason**: the `/status` command leaves the menu and stops answering, and this requirement is the `/status`
command's own answer - a compact status line combining the state and the bound project, named over an open
OpenSpec change. With the command gone there is no question for the line to answer, so the requirement comes
down with the door it answers.

**Migration**: none carried. The status the reader still reaches is the agent's own report when it is asked, and
the menu's remaining entries; no other requirement named the compact status line, and the restart requirements
(`Restart transparently after a death`, `The rebuild writes the artifact the service starts from`, the daemon unit
and the resume director) stand - they describe the restart mechanism `/reboot` and the installer still ask through.
