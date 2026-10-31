# Spec Delta

## ADDED Requirements

### Requirement: Surface pi slash commands in Telegram `/` menu
The system SHALL surface registered pi harness slash commands (skills and extension commands such as `/blackhole`) in the Telegram `/` command menu when a session is active. Command names are normalized to Telegram-safe identifiers for registration via `setMyCommands`, and a normalization→denormalization lookup maps the displayed Telegram command back to the harness-accurate command name for dispatch.

#### Scenario: Pi slash commands appear in the `/` menu during a session
- **WHEN** a Telegram chat has an active session (a selected project directory)
- **THEN** the `/` command menu includes pi registered slash commands fetched from the `get_commands` RPC, normalized to Telegram-safe names

#### Scenario: Telegram `/` command dispatches the original pi command
- **WHEN** a user taps a pi slash command from the Telegram `/` menu
- **THEN** the command is denormalized to its harness-accurate name (e.g. `skill:log-diagnosis`) and dispatched to the agent as `/<original-name>`

#### Scenario: Non-session chat shows only base commands
- **WHEN** a Telegram chat has no active session
- **THEN** the `/` command menu shows only base manager commands (`/start`, `/status`, `/dir`, etc.) and no pi slash commands
