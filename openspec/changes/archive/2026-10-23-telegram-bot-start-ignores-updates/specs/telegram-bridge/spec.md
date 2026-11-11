# Spec Delta

## MODIFIED Requirements

### Requirement: Provide Telegram bot commands
The system SHALL expose Telegram bot commands for session and project management.

#### Scenario: Start command
- **WHEN** user sends the /start command
- **THEN** the system replies with the command help text

#### Scenario: Create session command
- **WHEN** user sends the /new command
- **THEN** the system starts a new agent session for the chat

#### Scenario: Start command reply after update reception fix
- **WHEN** the Telegram bot receives a /start update through polling
- **THEN** the system replies with the command help text

#### Scenario: Bot processes polled updates
- **WHEN** the Telegram bot polls getUpdates and receives an update
- **THEN** the system processes the update and dispatches the supported command
