# Spec Delta

## ADDED Requirements

### Requirement: Render session list with unified layout
The system SHALL render the session list with: a "New session" button as the first button, the session entries, a pagination row (when pages > 1) containing Prev, page indicator, Next, and Manage buttons on a single row, and a single back button to the project list.

#### Scenario: Session list shows new session first
- **WHEN** the user opens a project's session list
- **THEN** the first button is "New session"

#### Scenario: Session list has pagination row with manage
- **WHEN** the session list has more than 3 sessions
- **THEN** the pagination row contains Prev, Manage, and Next buttons on a single row (no separate page indicator button; page context is implied by Prev/Next availability)

#### Scenario: Session list has single back button
- **WHEN** the user is on the session list
- **THEN** the screen provides a single back button returning to the project list

### Requirement: Render project list with pagination
The system SHALL paginate the project list when the number of projects exceeds 5, showing a bounded number of projects per page with a pagination row and a back button to the start menu.

#### Scenario: Project list paginates when large
- **WHEN** the number of projects exceeds 5
- **THEN** the system shows a bounded number of projects per page with pagination controls

#### Scenario: Project list has back button
- **WHEN** the user is on the project list
- **THEN** the screen provides a single back button returning to the start menu

### Requirement: Render detail menu with unified back navigation
The system SHALL render the detail (settings) menu with a consistent back button to the start menu using the unified navigation scheme.

#### Scenario: Detail menu has back button
- **WHEN** the user is on the detail settings menu
- **THEN** the screen provides a single back button returning to the start menu
