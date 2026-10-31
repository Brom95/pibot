# Spec Delta

## Purpose
Defines the directory browser flow for project creation in the unified Telegram inline keyboard UI.

## MODIFIED Requirements

### Requirement: Render merged projects browser list
The projects browser SHALL render a merged list of projects: projects that have sessions (sessions-derived) unioned with the manager's meta projects that have no sessions, via `Manager.MergedProjectDirs()`, and SHALL retain the browser root path parameter only for "Add project" (new project creation browsing) and projects pagination re-render.

#### Scenario: Projects browser shows session-based and meta-only projects
- **WHEN** a user opens the projects browser
- **THEN** the browser lists both sessions-derived projects and meta-only projects, deduplicated and lexicographically sorted

#### Scenario: Add-project browsing retains root path
- **WHEN** the user invokes "Add project" for new project creation browsing
- **THEN** the projects browser root path parameter is retained to drive the directory browsing and pagination re-render

## ADDED Requirements

### Requirement: Directory browser lists subdirectories
When the user invokes "Add project", the system SHALL render a directory browser that lists the subdirectories of the browser root path.

#### Scenario: Directory browser lists subdirectories
- **WHEN** the user presses "🆕 Add project" on the projects browser
- **THEN** the system renders a menu listing each subdirectory of the browser root as a selectable button

### Requirement: Directory browser supports new project creation
The directory browser SHALL provide a button that creates a new subdirectory for a new project.

#### Scenario: New project button creates a directory
- **WHEN** the directory browser shows a "new project" button
- **THEN** pressing it creates a new subdirectory under the browser root and registers it as a project

### Requirement: Directory browser supports back navigation
The directory browser SHALL provide a back button to return to the projects browser.

#### Scenario: Directory browser has back button
- **WHEN** the user is on the directory browser
- **THEN** a back button returns to the projects browser list

### Requirement: Directory selection registers project
When the user selects an existing subdirectory in the directory browser, the system SHALL register it as the user's project and render its session list.

#### Scenario: Select existing directory registers project
- **WHEN** the user selects a subdirectory button in the directory browser
- **THEN** the system registers that directory as the project and shows its session list

### Requirement: New project registration reattaches
When the user creates a new project directory, the system SHALL register it and reattach a session to it.

#### Scenario: New project creates session
- **WHEN** the user creates a new project directory via the directory browser
- **THEN** the system registers the project and reattaches a session to it
