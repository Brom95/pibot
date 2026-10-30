# Spec Delta

## ADDED Requirements

### Requirement: Telegram slash commands forwarded without [telegram] prefix
The system SHALL forward Telegram messages that begin with `/` (slash commands such as OpenSpec commands) to the pi agent without the `[telegram]` source prefix, so the pi agent's prompt-template and slash-command detection (which requires the message to start with `/`) recognizes and expands them.

#### Scenario: Slash command reaches pi agent unprefixed
- **WHEN** a Telegram user sends `/opsx-explore "add project"`
- **THEN** the pi agent receives a prompt message starting with `/opsx-explore` (no `[telegram]` prefix) and enters explore mode

#### Scenario: Non-command Telegram message keeps [telegram] prefix
- **WHEN** a Telegram user sends a regular text message that does not start with `/`
- **THEN** the pi agent receives the message with the `[telegram]` prefix preserved for session labeling and source tracking
