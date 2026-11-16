# Spec Delta

## ADDED Requirements

### Requirement: The status line offers a change element and a progress element

The system SHALL make the change an OpenSpec project's work stands on, and the share of that change's task rows
closed, two elements a status line is made of, each with its own visibility and position, defaulting to visible
and in the footer like every other element.

#### Scenario: A chat that configured nothing gains both

- **WHEN** a chat that has touched no statusline setting renders a status line for a project holding an open change
- **THEN** the footer carries the change's name and the share of its rows closed, among the other default elements

#### Scenario: The progress element says what it counts

- **WHEN** the progress element is rendered for a change with 12 rows closed of 40
- **THEN** its text identifies both the closed count and the total, and reads as a share of rows rather than of any other thing

#### Scenario: A name that is not an element is refused with the names that are

- **WHEN** a setting names a status line part the machine does not hold
- **THEN** the refusal lists every element the machine holds, including the change and the progress elements

#### Scenario: Both elements switch off separately

- **WHEN** the reader turns the progress element off and leaves the change element on
- **THEN** the status line carries the change's name and no share of rows, and the choice survives a restart

## MODIFIED Requirements

### Requirement: Render a header statusline block for elements positioned in the header
The system SHALL render the statusline elements whose stored position is `header` as a statusline header at the top of the rich message: one `paragraph` block carrying the joined element text, immediately followed by one `divider` block. The system SHALL NOT render the statusline header as a `heading` rich block, and SHALL NOT vary the size of the statusline text.

#### Scenario: Header present when elements positioned in header
- **WHEN** one or more statusline elements are configured with position=header
- **THEN** the message blocks begin with a `paragraph` block carrying the header statusline text followed by a `divider` block

#### Scenario: Header absent when no elements positioned in header
- **WHEN** no statusline elements are configured with position=header
- **THEN** no header statusline block and no statusline `divider` block is rendered

#### Scenario: Statusline text is not a heading block
- **WHEN** the statusline header is rendered
- **THEN** no `heading` rich block is produced for the statusline, so its text renders at the same size as ordinary paragraph content

#### Scenario: Header elements render in stable order
- **WHEN** multiple elements are positioned in the header
- **THEN** they appear in the fixed element order (state, project, context, tokens, session, change, progress) separated by `·`

### Requirement: Expose statusline element submenus with position and visibility toggles
The system SHALL expose a statusline element submenu for each statusline element (state, project, context, tokens, session, change, progress), positioned in the statusline menu, each containing a position toggle (header/footer) and a visibility toggle (on/off).

#### Scenario: Element submenus visible in statusline menu
- **WHEN** the statusline menu is shown
- **THEN** it includes a submenu button for each statusline element

#### Scenario: Position toggle in element submenu
- **WHEN** an element submenu is shown
- **THEN** it includes a position toggle with header and footer options

#### Scenario: Visibility toggle in element submenu
- **WHEN** an element submenu is shown
- **THEN** it includes a visibility toggle with on and off options

### Requirement: Persist per-chat statusline element visibility and position
The system SHALL persist per-chat statusline element visibility and position settings so they survive a restart of the bot.

#### Scenario: Element settings persist across restart
- **WHEN** the bot restarts
- **THEN** the per-chat statusline element visibility and position settings are restored

#### Scenario: A record written before the new elements existed keeps its settings
- **WHEN** the bot restarts onto a chat document written before the change and progress elements existed
- **THEN** that chat's existing choices are read back unchanged and the two new elements read as their defaults
