# Spec Delta

## ADDED Requirements

### Requirement: Relay user prompts to Telegram agent
The system SHALL route Telegram chat prompts to the appropriate agent session.

#### Scenario: Route prompt to attached session
- **WHEN** user sends a prompt to a chat with an attached session
- **THEN** the system forwards the prompt to that session

#### Scenario: Route prompt to current session
- **WHEN** user sends a prompt to a chat without an attached session
- **THEN** the system forwards the prompt to the current session

### Requirement: Provide Telegram bot commands
The system SHALL expose Telegram bot commands for session and project management.

#### Scenario: Start command
- **WHEN** user sends the /start command
- **THEN** the system replies with the command help text

#### Scenario: Create session command
- **WHEN** user sends the /new command
- **THEN** the system starts a new agent session for the chat
