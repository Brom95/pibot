# statusline-element-placement Specification

## Purpose
Lets users configure statusline elements (state, project, context, tokens, session name) with independent visibility and position (header or footer), rendered as a message heading block or footer block.

## Requirements

### Requirement: Render a header statusline block for elements positioned in the header
The system SHALL render a header statusline block when one or more statusline elements are positioned in the header for a chat. The header uses the Telegram `heading` rich block type with size 5.

#### Scenario: Header present when elements positioned in header
- **WHEN** one or more statusline elements are configured with position=header
- **THEN** the message blocks include a `heading` block (size 5) at the start of the message with the header statusline text

#### Scenario: Header absent when no elements positioned in header
- **WHEN** no statusline elements are configured with position=header
- **THEN** no header statusline block is rendered

### Requirement: Statusline header text reflects configured header elements
The system SHALL render header statusline text containing only the elements configured with position=header and visibility=on, separated by `·`.

#### Scenario: Header shows configured elements
- **WHEN** elements are positioned in the header and visible
- **THEN** the header statusline text includes only those elements

### Requirement: Render a footer statusline block for elements positioned in the footer
The system SHALL render a footer statusline block when one or more statusline elements are positioned in the footer for a chat. The footer uses the Telegram `footer` rich block type.

#### Scenario: Footer present when elements positioned in footer
- **WHEN** one or more statusline elements are configured with position=footer
- **THEN** the message blocks include a `footer` block at the end of the message with the footer statusline text

#### Scenario: Footer absent when no elements positioned in footer
- **WHEN** no statusline elements are configured with position=footer
- **THEN** no footer statusline block is rendered

### Requirement: Statusline footer text reflects configured footer elements
The system SHALL render footer statusline text containing only the elements configured with position=footer and visibility=on, separated by `·`.

#### Scenario: Footer shows configured elements
- **WHEN** elements are positioned in the footer and visible
- **THEN** the footer statusline text includes only those elements

### Requirement: Render statusline on every agent message with header and footer blocks
The system SHALL render statusline blocks (header and/or footer) on every rich message in the streaming pipeline: the start draft, each interim stream block, and the final answer message.

#### Scenario: Statusline blocks present on start draft
- **WHEN** a run starts and the start draft is created
- **THEN** the draft's blocks include header and/or footer statusline blocks based on configuration

#### Scenario: Statusline blocks present on interim stream blocks
- **WHEN** an interim stream block is delivered
- **THEN** the delivered rich message includes header and/or footer statusline blocks

#### Scenario: Statusline blocks present on final answer
- **WHEN** the run completes and the final answer is delivered
- **THEN** the final rich message includes header and/or footer statusline blocks

### Requirement: Expose statusline element submenus with position and visibility toggles
The system SHALL expose a statusline element submenu for each statusline element (state, project, context, tokens, session), positioned in the statusline menu, each containing a position toggle (header/footer) and a visibility toggle (on/off).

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
