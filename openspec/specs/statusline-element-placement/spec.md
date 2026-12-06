# statusline-element-placement Specification

## Purpose
Lets users configure statusline elements (state, project, context, tokens, session name) with independent visibility and position (header or footer), rendered in a statusline header line (a plain paragraph followed by a rule) and/or a footer block.

## Requirements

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
The system SHALL render footer statusline text containing the elements configured with position=footer and visibility=on, separated by `·`, and, while a reader message of this chat is in flight, one final word naming which of the two became of it: the message joined the run that was already going, or it waits for a run to end. That word is the run's own statement about the reader's message, not a configurable element, and it never creates a footer block of its own.

#### Scenario: Footer shows configured elements
- **WHEN** elements are positioned in the footer and visible
- **THEN** the footer statusline text includes those elements, in their configured order

#### Scenario: Footer names what became of the reader's last message
- **WHEN** the reader's last message joined the run in flight, or waits for a run to end, and the chat has elements positioned in the footer
- **THEN** the footer text carries the word for which of the two it was, after the configured elements, and no separate message is sent about it

#### Scenario: Footer unchanged while nothing of the reader's is in flight
- **WHEN** the reader's message started its own run, or the run a message joined has closed
- **THEN** the footer text carries the configured elements and nothing else

#### Scenario: No footer is created for the word alone
- **WHEN** no statusline element is configured with position=footer for the chat
- **THEN** no footer statusline block is rendered, whatever became of the reader's message

### Requirement: Render statusline on every agent message with header and footer blocks
The system SHALL render the statusline header (statusline `paragraph` plus its `divider`) and the statusline footer (`footer` block) on each delivered rich message, at most one of each per message regardless of how many content blocks the message carries. Header and footer are rendered independently, so a chat may show only the header, only the footer, both, or neither. When an interim update re-lays-out the blocks it already delivered, the system SHALL remove every statusline block that layout placed — a footer block wherever it sits, not only the trailing one, and a header run wherever it sits, not only the leading one — before placing the current statusline, so a message never accumulates a statusline block per block or per update.

#### Scenario: Statusline blocks present on start draft
- **WHEN** a run starts and the start draft is created
- **THEN** the draft's blocks include the statusline paragraph plus its `divider` and/or a `footer` statusline block based on configuration

#### Scenario: Statusline blocks present on interim stream blocks
- **WHEN** an interim stream block is delivered
- **THEN** the delivered rich message includes the statusline paragraph plus its `divider` and/or a `footer` statusline block

#### Scenario: Statusline blocks present on final answer
- **WHEN** the run completes and the final answer is delivered
- **THEN** the final rich message includes the statusline paragraph plus its `divider` and/or a `footer` statusline block

#### Scenario: Only footer present
- **WHEN** every enabled element is positioned in the footer
- **THEN** the delivered rich message has no statusline header, no statusline `divider`, and ends with a `footer` block

#### Scenario: Statusline disabled
- **WHEN** the statusline master toggle is off
- **THEN** no statusline paragraph, statusline `divider`, or statusline `footer` block is rendered on any agent message

#### Scenario: An interim update keeps one footer
- **WHEN** a run streams several blocks into one draft message, every interim update re-applying the statusline
- **THEN** each delivered draft carries exactly one `footer` statusline block, as the message's last block
- **AND** no `footer` statusline block is carried among the content blocks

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

### Requirement: Statusline labels are self-describing
The system SHALL render every statusline element so that its label identifies what it measures without relying on surrounding context. The state label SHALL combine its state emoji with its state word (for example `⏳ running`, `✅ idle`, `🛑 stopped`) in the statusline header and the statusline footer, and SHALL NOT render the state element as a bare emoji alone.

#### Scenario: State label carries its word in the header
- **WHEN** the state element is positioned in the header and the agent is processing a prompt
- **THEN** the statusline paragraph contains `⏳ running` rather than `⏳` alone

#### Scenario: State label carries its word in the footer
- **WHEN** the state element is positioned in the footer
- **THEN** the statusline footer text contains the state emoji followed by the state word

#### Scenario: Placement of the state element remains user-configured
- **WHEN** a user sets the state element position to `footer` in the element submenu
- **THEN** the state label appears only in the statusline footer and not in the statusline header

### Requirement: Statusline header is delimited by its divider
The system SHALL delimit the statusline header from message content by the statusline `divider` block, and SHALL NOT identify the statusline header by looking for a `heading` block. Content blocks SHALL NOT contain a `divider` block.

#### Scenario: Header is replaced rather than duplicated
- **WHEN** a message's blocks are re-emitted with a new statusline header
- **THEN** the leading run of blocks up to and including the first `divider` is removed and exactly one new statusline header is prepended

#### Scenario: Content after the divider is preserved
- **WHEN** the blocks of a message are processed for statusline replacement
- **THEN** every block after the first `divider` is kept unchanged in its relative order

#### Scenario: Absent divider means no statusline header
- **WHEN** the blocks carry no `divider` block
- **THEN** no blocks are removed as a statusline header

#### Scenario: Content never produces a divider
- **WHEN** agent content is rendered into rich blocks (interim stream blocks or the final answer)
- **THEN** none of the produced blocks is a `divider` block

### Requirement: The status line offers a change element and a progress element

The system SHALL make the change an OpenSpec project's work stands on, and the share of that change's tasks
closed, two elements a status line is made of, each with its own visibility and position, defaulting to
visible and in the footer like every other element. The count is spoken as tasks, because the checklist the
reader sees is `tasks.md` and the workflow calls its entries tasks; the figures it counts do not change.

#### Scenario: A chat that configured nothing gains both

- **WHEN** a chat that has touched no statusline setting renders a status line for a project holding an open change
- **THEN** the footer carries the change's name and the share of its tasks closed, among the other default elements

#### Scenario: The progress element says what it counts

- **WHEN** the progress element is rendered for a change with 12 tasks closed of 40
- **THEN** its text identifies both the closed count and the total, and reads as a share of tasks rather than of any other thing

#### Scenario: A name that is not an element is refused with the names that are

- **WHEN** a setting names a status line part the machine does not hold
- **THEN** the refusal lists every element the machine holds, including the change and the progress elements

#### Scenario: Both elements switch off separately

- **WHEN** the reader turns the progress element off and leaves the change element on
- **THEN** the status line carries the change's name and no share of tasks, and the choice survives a restart

### Requirement: What a status line waits on is named a task

The system SHALL name a checklist entry a task in every sentence a status line or a `/status` answer speaks
to the reader: the line that says what a paused or blocked goal waits on, and the line that says a change
has no checklist written yet. A change whose checklist holds nothing is told to the reader as holding no
tasks written yet, and not as holding no rows.

#### Scenario: A goal that waits names the task it waits on

- **WHEN** a change's goal is blocked on an entry of its checklist and the reader asks for the project's work
- **THEN** the answer names that entry as the task the work waits on, in the words the checklist holds it in

#### Scenario: A change with nothing written yet says so about tasks

- **WHEN** the reader asks for the work of a change whose `tasks.md` holds no entries
- **THEN** the answer says no tasks are written yet, and no line of it calls the missing entries rows

### Requirement: A change with no checklist written yet is still named

The status line SHALL name the open change a project's work stands on when that change holds a proposal and
no checklist yet, and SHALL say it holds no tasks written yet. No share of tasks is drawn for a checklist
that does not exist.

#### Scenario: The only open change holds no checklist

- **WHEN** the status line is rendered for a project whose only open change holds a proposal and no checklist
- **THEN** the change element carries that change's name, the line says it holds no tasks written yet, and the progress element contributes nothing

#### Scenario: A project with no open change stays as it is

- **WHEN** the status line is rendered for a project holding no open change
- **THEN** the line carries neither a change name nor a share of tasks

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
