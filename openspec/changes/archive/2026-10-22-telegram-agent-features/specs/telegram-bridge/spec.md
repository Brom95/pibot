# Spec Delta

## ADDED Requirements

### Requirement: Create project through Telegram
The system SHALL register a Telegram-selected directory as a project.

#### Scenario: Create project through Telegram command
- **WHEN** user creates a project through a Telegram command
- **THEN** the system registers the selected directory as a project

#### Scenario: Create project through Telegram inline keyboard
- **WHEN** user confirms a directory through a Telegram inline keyboard
- **THEN** the system registers that directory as a project

### Requirement: Navigate projects through Telegram
The system SHALL update the current project context based on Telegram navigation.

#### Scenario: Navigate project through Telegram
- **WHEN** user selects a directory through Telegram inline keyboards
- **THEN** the system updates the current project context

### Requirement: Create session through Telegram
The system SHALL start a new agent session for a Telegram user.

#### Scenario: Create session through Telegram
- **WHEN** user creates a session in the current project
- **THEN** the system starts a new agent process for that session

### Requirement: Attach session through Telegram
The system SHALL route Telegram chat prompts to an attached session.

#### Scenario: Attach session through Telegram
- **WHEN** user attaches to a session through Telegram
- **THEN** the system routes subsequent prompts to that session

### Requirement: Detach session through Telegram
The system SHALL return Telegram chat routing to the session list after a session detach.

#### Scenario: Detach session through Telegram
- **WHEN** user detaches from a session through Telegram
- **THEN** the system stops routing prompts to that session

### Requirement: Send rich messages
The system SHALL deliver agent responses to a Telegram chat using rich message formatting.

#### Scenario: Deliver rich agent response
- **WHEN** agent produces rich content
- **THEN** the system delivers the response with rich formatting

### Requirement: Stream rich message drafts
The system SHALL stream partial rich messages to Telegram as ephemeral drafts.

#### Scenario: Stream rich draft
- **WHEN** agent streams partial rich content
- **THEN** the system delivers an ephemeral draft preview

### Requirement: Deliver silent agent thinking
The system SHALL deliver agent thinking without user notifications.

#### Scenario: Deliver silent thinking
- **WHEN** agent produces thinking
- **THEN** the system delivers the thinking with notifications disabled

### Requirement: Deliver agent thinking as collapsible block
The system SHALL render delivered agent thinking as a collapsible block.

#### Scenario: Deliver collapsible thinking
- **WHEN** thinking is delivered
- **THEN** the system renders it as a collapsible block
