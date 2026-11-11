# Spec Delta

## ADDED Requirements

### Requirement: Back navigation sends valid Telegram MarkdownV2 text
The system SHALL send menu back-navigation edits through the Telegram MarkdownV2 converter so that markdown-significant characters are escaped before the edit is delivered.

#### Scenario: Back navigation from the detail menu returns to the start menu
- **WHEN** a user presses the back button from the detail-levels menu
- **THEN** the system edits the message with escaped Telegram MarkdownV2 text

#### Scenario: Back navigation from the project list returns to the start menu
- **WHEN** a user presses the back button from the project list
- **THEN** the system edits the message with escaped Telegram MarkdownV2 text
