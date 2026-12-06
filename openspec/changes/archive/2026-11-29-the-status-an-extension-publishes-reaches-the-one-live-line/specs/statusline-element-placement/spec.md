## ADDED Requirements

### Requirement: The published status is an element the reader switches and places

The bridge SHALL hold a published status as a named element of the status line with its own visibility and
position, offered in the same settings as every other element, defaulting to visible and in the footer,
and honoured after a restart.

#### Scenario: The element is named where elements are named

- **WHEN** the reader asks for the status line elements this bridge holds, or names one it does not hold
- **THEN** the published status appears among the names given, beside state, project, context, tokens, session, change and progress

#### Scenario: The reader moves it and the choice stands

- **WHEN** the reader puts the published status in the header and turns it off, and the bridge restarts
- **THEN** the line carries no part for it and the stored choice reads back as header and off