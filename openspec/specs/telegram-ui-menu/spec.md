# telegram-ui-menu Specification

## Purpose
Provides a unified Telegram inline keyboard UI with consistent navigation, pagination, and layout wrapping that respects Telegram's 5-row by 10-button limit.

## Requirements

### Requirement: Render consistent inline keyboards
The system SHALL render Telegram inline keyboards using a unified builder that always produces a `inline_keyboard` structure with rows of buttons. Each row of a menu keyboard carries exactly one control: a menu is read as a column, and no control is packed beside another control.

#### Scenario: Keyboard has consistent structure
- **WHEN** a screen renders an inline keyboard
- **THEN** the keyboard is a map with an `inline_keyboard` key containing an array of row arrays

#### Scenario: Every row carries one control
- **WHEN** any menu screen of the bridge is rendered
- **THEN** every row of its keyboard holds one control and nothing else
- **AND** controls that today share a row — the two emergency controls, the detail levels of one stream, a confirmation and its refusal, the paging controls — each occupy their own row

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
The system SHALL paginate any list screen when the number of items exceeds the pagination threshold, using a bounded number of items per page, and that bound SHALL come from the screen's row budget: the rows its own controls do not need. A screen that lists a directory tree carries the longer budget, and no list screen takes its bound from a number written into the pagination code.

#### Scenario: General list paginates at 5 items
- **WHEN** a general list screen has more than 5 items
- **THEN** the system paginates the list with a bounded number of items per page, inside the row budget

#### Scenario: Session list paginates by row constraint
- **WHEN** a project's session list has more than 7 sessions, the number that fits alongside the sessions screen's own controls within a ten-row keyboard
- **THEN** the system paginates at 5 sessions per page, the rows left after New session, Back, Manage and the paging controls

#### Scenario: A directory screen paginates by the longer budget
- **WHEN** a directory screen lists a directory wider than one page of its own budget carries
- **THEN** the page holds the number of entries the longer budget leaves after that screen's own controls, and the screen continues with its paging controls

### Requirement: Wrap layout to respect Telegram limits
The system SHALL keep every menu screen within its own row budget, paginating a list rather than packing controls beside one another to fit it: ten controls for a menu, and the longer budget of a directory walk for a screen that lists a directory tree. Telegram states no row count and no per-row button count for an inline keyboard (the `InlineKeyboardMarkup` type page, core.telegram.org/bots/api/types/inlinekeyboardmarkup.md, read 2026-11-14; the same address answers Page not found on 2026-11-20, and the Bot API page of Bot API 10.4 dated 2026-11-09 states no row count either), so the budget is this project's own screen rule: a keyboard over it is reported in the log rather than refused, because a refused keyboard is a screen the reader never gets. The report names the budget of the screen that built the keyboard, so a screen that legitimately carries the longer column is not reported as over its budget.

#### Scenario: Keyboard fits Telegram limit
- **WHEN** a screen renders an inline keyboard
- **THEN** the keyboard carries at most the row budget of that screen — ten rows for a menu, the directory budget for a directory walk — one control each

#### Scenario: A screen over the budget is reported, not dropped
- **WHEN** a rendered keyboard carries more rows than the budget of the screen that built it
- **THEN** the keyboard is still shown to the reader
- **AND** the log names the row count, the budget it was measured against, and the screen it belongs to

### Requirement: Provide consistent back button per screen

Every screen except the root start screen SHALL provide a single consistent back button to its
parent screen.

#### Scenario: Submenu has back button

- **WHEN** a user is on a submenu (project list, session list, detail menu, manage menu, management submenu)
- **THEN** the screen provides a single back button to the parent screen

### Requirement: Render merged projects browser list
The projects browser SHALL render a merged list of projects: projects that have sessions (sessions-derived) unioned with the manager's meta projects that have no sessions, via `Manager.MergedProjectDirs()`, and SHALL retain the browser root path parameter only for "Add project" (new project creation browsing) and projects pagination re-render.

#### Scenario: Projects browser shows session-based and meta-only projects
- **WHEN** a user opens the projects browser
- **THEN** the browser lists both sessions-derived projects and meta-only projects, deduplicated and lexicographically sorted

#### Scenario: Add-project browsing retains root path
- **WHEN** the user invokes "Add project" for new project creation browsing
- **THEN** the projects browser root path parameter is retained to drive the directory browsing and pagination re-render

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
When the user asks the picker to make a project of the directory it stands in, the system SHALL register that directory as the user's project and render its session list. A press on a directory control of the picker continues the walk instead: it draws the picker over that directory and registers nothing.

#### Scenario: Select existing directory registers project
- **WHEN** the user presses the control that makes a project of the directory the picker is listing
- **THEN** the system registers that directory as the project and shows its session list

#### Scenario: A directory control walks instead
- **WHEN** the user presses a control that names one of the directories the picker listed
- **THEN** the picker is drawn over that directory and no project is registered

### Requirement: New project registration reattaches
When the user creates a new project directory, the system SHALL register it and reattach a session to it.

#### Scenario: New project creates session
- **WHEN** the user creates a new project directory via the directory browser
- **THEN** the system registers the project and reattaches a session to it

### Requirement: A menu is redrawn on the message its control was pressed on
The system SHALL, when the reader presses a control of one of its own menu screens, draw the resulting screen on the message that carried the pressed control instead of putting another message in front of him. A screen he reached by typing a command is drawn in a message of its own, and a press whose outcome is a word rather than a screen keeps the shape it has today.

#### Scenario: A setting re-rendered after a tap

- **WHEN** the reader presses a control of a settings screen and that screen is drawn again with its state moved
- **THEN** the message that carried the pressed control is rewritten with the new marks and live controls
- **AND** no second copy of that screen is put in the chat

#### Scenario: A press that opens another screen

- **WHEN** the reader presses a control that opens a child screen, or moves a list to another page
- **THEN** the message he pressed on carries that screen and its controls
- **AND** no new message is sent for it

#### Scenario: A screen asked for by a typed command

- **WHEN** the reader types a command that shows a menu screen
- **THEN** that screen reaches the chat as a message of its own, since there is no message of his to rewrite

#### Scenario: A rewrite the transport refuses

- **WHEN** the edit of the pressed message is refused, because that message is gone or the chat moved
- **THEN** the screen reaches the reader as a message of its own, with its controls
- **AND** the log names the message id that could not be rewritten

#### Scenario: A press that answers with a word is not a screen

- **WHEN** a press starts a session, registers a project, or removes sessions
- **THEN** the word it answers with goes on the message he pressed on, and that message's controls are taken away
- **AND** the redraw of screens does not turn that word into a menu

#### Scenario: An older copy of a screen is pressed

- **WHEN** the chat holds more than one copy of a menu screen and the reader presses a control on an older copy
- **THEN** the copy he pressed on is the one that is rewritten
- **AND** the control answers the same thing it answers on the newest copy

### Requirement: A control carries the state it changes

A menu control that changes state SHALL carry that state in its label as a mark: `☑` when the state is held or kept, `☐` when it is not. The mark SHALL NOT travel in the callback payload, which names the control by its key as today. The screen's own text still names the state in words.

#### Scenario: A switch shows its state as a mark

- **WHEN** a reader is shown a switch that is on
- **THEN** its control label begins with `☑` and carries no word for on or off
- **AND** a switch that is off carries `☐`

#### Scenario: A group of choices marks the held one

- **WHEN** a screen offers several values for one setting, a delivery cadence or a detail level
- **THEN** exactly one control of that group carries `☑`
- **AND** each other control of that group carries `☐`

#### Scenario: The mark stays out of the callback

- **WHEN** the reader presses a marked control
- **THEN** the payload the daemon receives is the payload that control carried before any mark was added to its label
- **AND** no mark character reaches it

#### Scenario: The screen text still names the state in words

- **WHEN** a screen shows a setting's state
- **THEN** the body of that screen names the state in words
- **AND** those words are the state the marks on its controls carry

### Requirement: The start screen hides the emergency controls in a management submenu

The start screen SHALL carry one Management control in place of the Stop and Reboot controls, and the
submenu that control opens SHALL carry the Update control, Stop, Reboot now and Back - one control per
row, the column the reader chose. The emergency controls leave the start screen; their handlers are
unchanged.

#### Scenario: The start screen carries the Management control

- **WHEN** the start screen is drawn
- **THEN** its keyboard carries the Management control and neither of the two emergency controls

#### Scenario: The management submenu carries the emergency controls

- **WHEN** a press opens the management submenu
- **THEN** the submenu carries Stop, Reboot now and Back, each on its own row
- **AND** a press on Stop or Reboot now takes the reader where the control has always taken him

#### Scenario: The management submenu carries the update control

- **WHEN** a press opens the management submenu
- **THEN** the submenu carries the Update control on its own row
- **AND** a press on it checks GitHub for the latest release and installs it when fresher

#### Scenario: The way back

- **WHEN** a press on the management submenu's Back lands
- **THEN** the message is redrawn as the start screen

### Requirement: The start screen's text names the current project

The text the start screen sends SHALL name the project the chat is bound to - its short name beside
the full path - or state that the chat is bound to no project. The command help text SHALL NOT
stand on the start screen.

#### Scenario: The chat is bound to a project

- **WHEN** the start screen is drawn for a chat whose bindings hold a project directory
- **THEN** the text names the project by its short name with its full path beside it

#### Scenario: The chat is bound to no project

- **WHEN** the start screen is drawn for a chat whose bindings hold no project
- **THEN** the text states that the chat is bound to no project, and no project is invented for it
