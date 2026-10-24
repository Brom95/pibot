# telegram-bridge Specification Delta

## ADDED Requirements

### Requirement: Render project list as a vertical column
The system SHALL render the project selector with one project per row (a vertical column) instead of grouping multiple projects into a single horizontal row.

#### Scenario: Projects render one per row
- **WHEN** the user opens the project selector through Telegram
- **THEN** each project occupies its own row in the inline keyboard

### Requirement: Navigate sessions within a project
The system SHALL, after the user selects a project, show a paginated list of the project's sessions read from the pi session store, together with an option to start a new session, instead of immediately starting a session on selection.

#### Scenario: Selecting a project opens its session list
- **WHEN** the user selects a project through the project selector
- **THEN** the system registers the project as the current project and displays a list of that project's sessions

#### Scenario: Session list shows sessions with identifiers
- **WHEN** the system displays a project's session list
- **THEN** each entry is labeled with its session identifier

#### Scenario: Open an existing session
- **WHEN** the user selects an existing session from the project's session list
- **THEN** the system switches the chat's pi session to that session

#### Scenario: Start a new session from a project
- **WHEN** the user starts a new session from a project's session list
- **THEN** the system starts a new agent session for that project

#### Scenario: Sessions are listed most-recent first
- **WHEN** the system displays a project's session list
- **THEN** the sessions are ordered from the most recently updated to the oldest

#### Scenario: Paginate a long session list
- **WHEN** a project has more sessions than fit on one screen
- **THEN** the system shows a bounded number of sessions per page and lets the user move to the previous and next page

### Requirement: Navigate back to the previous submenu
The system SHALL provide back navigation to the previous submenu: from the project list back to the Telegram start menu, and from the project's session list back to the project list.

#### Scenario: Back from the project list
- **WHEN** the user presses back on the project list
- **THEN** the system returns to the Telegram start menu

#### Scenario: Back from the session list
- **WHEN** the user presses back on a project's session list
- **THEN** the system returns to the project list

### Requirement: Manage project sessions
The system SHALL provide a project management submenu, available from every session-list page, that lets the user delete all sessions of the project except active ones, i.e. sessions that currently have a running pi instance (attached to a live client).

#### Scenario: Open the project management submenu
- **WHEN** the user opens the project management submenu from a session list
- **THEN** the system shows the project management options

#### Scenario: Delete completed sessions of a project
- **WHEN** the user confirms deletion of completed sessions
- **THEN** the system deletes all sessions of the project except sessions that currently have a running pi instance (a live client)

#### Scenario: Confirm deletion of sessions
- **WHEN** the user initiates deletion of completed sessions
- **THEN** the system requires a second explicit confirmation before deleting any session
