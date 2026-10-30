# telegram-ui-menu Specification

## Purpose
Provides a unified Telegram inline keyboard UI with consistent navigation, pagination, and layout wrapping that respects Telegram's 5-row by 10-button limit.

## Requirements

### Requirement: Render consistent inline keyboards
The system SHALL render Telegram inline keyboards using a unified builder that always produces a `inline_keyboard` structure with rows of buttons.

#### Scenario: Keyboard has consistent structure
- **WHEN** a screen renders an inline keyboard
- **THEN** the keyboard is a map with an `inline_keyboard` key containing an array of row arrays

### Requirement: Provide unified navigation callback scheme
The system SHALL route stateless navigation callbacks using a unified scheme: `nav:back:<screen>` for parent navigation, `nav:forward:<screen>:<id>` for child navigation, and `nav:page:<screen>:<id>:<n>` for pagination.

#### Scenario: Back navigation uses unified scheme
- **WHEN** a user presses a back button on a submenu
- **THEN** the callback uses the `nav:back:<screen>` scheme to return to the parent screen

#### Scenario: Forward navigation uses unified scheme
- **WHEN** a user selects a child screen (e.g., a project or session)
- **THEN** the callback uses the `nav:forward:<screen>:<id>` scheme

#### Scenario: Pagination uses unified scheme
- **WHEN** a user moves to a previous or next page
- **THEN** the callback uses the `nav:page:<screen>:<id>:<n>` scheme

### Requirement: Apply pagination when items exceed threshold
The system SHALL paginate any list screen when the number of items exceeds the pagination threshold, using a bounded number of items per page.

#### Scenario: General list paginates at 5 items
- **WHEN** a general list screen has more than 5 items
- **THEN** the system paginates the list with a bounded number of items per page

#### Scenario: Session list paginates by row constraint
- **WHEN** a project's session list has more than 3 sessions
- **THEN** the system paginates at 2 sessions per page, fitting within Telegram's 5-row limit

### Requirement: Wrap layout to respect Telegram limits
The system SHALL ensure every inline keyboard fits within Telegram's 5-row by 10-button limit, wrapping or paginating content as needed.

#### Scenario: Keyboard fits Telegram limit
- **WHEN** a screen renders an inline keyboard
- **THEN** the keyboard has at most 5 rows with at most 10 buttons per row

### Requirement: Provide consistent back button per screen
Every screen except the root start screen SHALL provide a single consistent back button to its parent screen.

#### Scenario: Submenu has back button
- **WHEN** a user is on a submenu (project list, session list, detail menu, manage menu)
- **THEN** the screen provides a single back button to the parent screen

### Requirement: Render merged projects browser list
The projects browser SHALL render a merged list of projects: projects that have sessions (sessions-derived) unioned with the manager's meta projects that have no sessions, via `Manager.MergedProjectDirs()`, and SHALL retain the browser root path parameter only for "Add project" (new project creation browsing) and projects pagination re-render.

#### Scenario: Projects browser shows session-based and meta-only projects
- **WHEN** a user opens the projects browser
- **THEN** the browser lists both sessions-derived projects and meta-only projects, deduplicated and lexicographically sorted

#### Scenario: Add-project browsing retains root path
- **WHEN** the user invokes "Add project" for new project creation browsing
- **THEN** the projects browser root path parameter is retained to drive the browsing and pagination re-render
