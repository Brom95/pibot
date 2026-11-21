## MODIFIED Requirements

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

### Requirement: Directory selection registers project
When the user asks the picker to make a project of the directory it stands in, the system SHALL register that directory as the user's project and render its session list. A press on a directory control of the picker continues the walk instead: it draws the picker over that directory and registers nothing.

#### Scenario: Select existing directory registers project
- **WHEN** the user presses the control that makes a project of the directory the picker is listing
- **THEN** the system registers that directory as the project and shows its session list

#### Scenario: A directory control walks instead
- **WHEN** the user presses a control that names one of the directories the picker listed
- **THEN** the picker is drawn over that directory and no project is registered