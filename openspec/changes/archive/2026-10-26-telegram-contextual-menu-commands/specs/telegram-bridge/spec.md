# telegram-bridge Specification Delta

## ADDED Requirements

### Requirement: Register the bot's commands on startup
The system SHALL register the bot's supported commands with Telegram through the
`setMyCommands` API when the bot starts, so the Telegram menu button (the button
to the left of the message input) shows a correct, working list of commands
instead of Telegram's default or a stale BotFather configuration.

#### Scenario: Commands are registered on startup
- **WHEN** the bot starts
- **THEN** the system calls `setMyCommands` with the command list for the
  current session state (see below).

### Requirement: Present a contextual command set
The system SHALL present two command sets and choose between them based on the
user's session state:

- **Home set** (the user has no bound session): `/start`, `/help`, `/new`,
  `/project`, `/info`, `/logs`.
- **Session set** (the user has a bound session): `/new`, `/status`, `/compact`,
  `/stop`, `/detach`, `/logs` — i.e. the `/`-prefixed commands the session
  supports, minus `/dir`.

The two sets are intentionally different: the home set focuses on navigation and
starting work; the session set focuses on controlling the running session.

#### Scenario: Home commands appear with no session
- **WHEN** the user has no bound session
- **THEN** the system registers the home command set.

#### Scenario: Session commands appear in a session
- **WHEN** the user has a bound session
- **THEN** the system registers the session command set.

### Requirement: Refresh the command set on session state changes
The system SHALL re-run `setMyCommands` with the appropriate set when the user's
session state changes, so the menu reflects the current state without a bot
restart.

#### Scenario: Switch to session commands when a session starts
- **WHEN** the user starts a session (`/new`, a new session, or attaching one)
- **THEN** the system re-registers the session command set.

#### Scenario: Switch back to home commands when no session remains
- **WHEN** the user no longer has a bound session
- **THEN** the system re-registers the home command set.

### Requirement: Command descriptions
Each registered command SHALL carry a short description explaining what it does,
so the menu is self-documenting.

#### Scenario: A command shows its description
- **WHEN** the menu lists a command
- **THEN** the command includes a description of what it does.
