# Spec Delta

## ADDED Requirements

### Requirement: Resume polling from persisted offset after restart
The system SHALL persist the last processed Telegram update id and resume polling from it after a restart, so no user message is lost across reboots.

#### Scenario: First message after reboot is not lost
- **WHEN** the bot restarts and a user sends a message
- **THEN** the bot resumes polling from the persisted offset and processes the message

#### Scenario: Offset updated after each update
- **WHEN** the bot processes a Telegram update
- **THEN** the offset is persisted as the processed update id + 1
