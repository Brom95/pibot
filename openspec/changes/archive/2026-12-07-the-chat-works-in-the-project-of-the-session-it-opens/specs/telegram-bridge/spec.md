## MODIFIED Requirements

### Requirement: Navigate sessions within a project
The system SHALL, after the user selects a project, show a paginated list of the project's sessions read from the pi session store, together with an option to start a new session, instead of immediately starting a session on selection. Opening a session makes its project the project the chat works in, so the file command and the status answer for the project the chat's agent works in and not for the one it left.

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

#### Scenario: A session of another project takes the chat with it
- **WHEN** the reader opens a session that belongs to a project the chat does not work in
- **THEN** the chat's project directory becomes that session's project, and a file command pressed afterwards lists that directory
