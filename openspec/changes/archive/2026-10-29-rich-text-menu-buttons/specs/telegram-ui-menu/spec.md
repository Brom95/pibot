# Spec Delta

## ADDED Requirements

### Requirement: Render menus with rich-text buttons
The system SHALL render Telegram menus (start screen, project list, session list) using Telegram rich-text buttons (`RichMessageButton`/`RichTextButton`/`RichBlockButtons`) instead of legacy `InlineKeyboardMarkup`, so menu buttons are consistent with rich-text messaging.

#### Scenario: Start screen uses rich-text buttons
- **WHEN** the user requests the start/help screen
- **THEN** the system delivers it via rich message with rich-text buttons for commands

#### Scenario: Project list uses rich-text buttons
- **WHEN** the user requests the project selection list
- **THEN** the system delivers it via rich message with rich-text buttons for each project
