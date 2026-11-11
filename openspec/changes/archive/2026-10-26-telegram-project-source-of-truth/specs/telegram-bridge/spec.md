# Spec Delta

## MODIFIED Requirements

### Requirement: Add project through Telegram
The system SHALL support adding a project through Telegram by selecting a project directory from the source of truth session store or creating a new directory.

#### Scenario: Add project through filesystem browse
- **WHEN** user adds a project through Telegram filesystem browsing
- **THEN** the system registers the selected directory as a project

#### Scenario: Add project through source of truth selection
- **WHEN** user adds a project through Telegram using the source of truth session store
- **THEN** the system registers the selected directory as a project

#### Scenario: Create new project folder
- **WHEN** user creates a new project folder during the Telegram add-project flow
- **THEN** the system registers the newly created directory as a project
