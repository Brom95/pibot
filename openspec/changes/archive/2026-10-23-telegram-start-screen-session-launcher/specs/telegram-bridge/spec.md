# Spec Delta

## ADDED Requirements

### Requirement: Start session through Telegram start screen
The system SHALL support starting an agent session through a start-screen inline keyboard in Telegram.

#### Scenario: Start session via start screen launch button
- **WHEN** user taps a launch button on the Telegram start screen
- **THEN** the system starts a new agent session or attaches to the appropriate session

#### Scenario: Start session via projects button
- **WHEN** user taps the Projects button on the Telegram start screen
- **THEN** the system opens the project selector

#### Scenario: Start session via last working session button
- **WHEN** user taps the Last working session button on the Telegram start screen
- **THEN** the system starts or attaches to the last working session

### Requirement: Add project through Telegram
The system SHALL support adding a project through Telegram by browsing the filesystem and selecting or creating a directory.

#### Scenario: Add project through filesystem browse
- **WHEN** user adds a project through Telegram filesystem browsing
- **THEN** the system registers the selected directory as a project

#### Scenario: Create new project folder
- **WHEN** user creates a new project folder during the Telegram add-project flow
- **THEN** the system registers the newly created directory as a project
