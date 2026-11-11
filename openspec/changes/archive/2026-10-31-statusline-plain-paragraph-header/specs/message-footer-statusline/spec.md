# Spec Delta

## MODIFIED Requirements

### Requirement: Render a footer statusline on every agent message
The system SHALL render statusline blocks (header and/or footer) on every rich message in the streaming pipeline: the start draft, each interim stream block, and the final answer message. Statusline elements are rendered in the header as a statusline `paragraph` block followed by its `divider` block when positioned in the header, or in the footer (Telegram `footer` rich block) when positioned in the footer. The statusline header SHALL NOT use the Telegram `heading` rich block type.

#### Scenario: Footer present on start draft
- **WHEN** a run starts and the start draft is created
- **THEN** the draft's blocks include the statusline paragraph plus its `divider` if any elements are positioned in header, and footer statusline block if any elements are positioned in footer

#### Scenario: Footer present on interim stream blocks
- **WHEN** an interim stream block (thinking or tool action) is delivered
- **THEN** the delivered rich message includes the statusline paragraph plus its `divider` if any elements are positioned in header, and footer statusline block if any elements are positioned in footer

#### Scenario: Footer present on final answer
- **WHEN** the run completes and the final answer is delivered
- **THEN** the final rich message includes the statusline paragraph plus its `divider` if any elements are positioned in header, and footer statusline block if any elements are positioned in footer

#### Scenario: Header statusline is not sized text
- **WHEN** any statusline element is positioned in the header
- **THEN** no `heading` rich block is produced for the statusline, so the statusline renders at the same size as ordinary paragraph content

### Requirement: Statusline text reflects agent state and context
The system SHALL render statusline text containing the agent state, project, context usage, tokens usage, and session name, separated by `·` per placement (header or footer). The text updates on streaming to reflect the current state at each message. Statusline blocks are rendered only when the chat's statusline toggle is enabled and at least one element has visibility=on. The session name SHALL be marked with an ellipsis when it had to be shortened, so a cut name reads as cut.

#### Scenario: Statusline shows running state
- **WHEN** the agent is processing a prompt
- **THEN** the statusline begins with the running state indicator (for example, "⏳ running")

#### Scenario: Statusline shows project and engine
- **WHEN** the statusline is rendered during a run
- **THEN** it includes the current project name and the active engine identifier when configured

#### Scenario: Statusline updates during streaming
- **WHEN** a new stream block is delivered
- **THEN** its statusline text reflects the latest agent state and progress

#### Scenario: Statusline shows session name
- **WHEN** the statusline is rendered during a run
- **THEN** it includes the session name, derived from the session's first user message, when configured

#### Scenario: A session name that had to be shortened is marked
- **WHEN** the session's first user message is longer than the session-name length limit
- **THEN** the statusline shows the shortened name followed by an ellipsis (for example `a long session title tha…`)

#### Scenario: A session name that fits is not marked
- **WHEN** the session's first user message fits within the session-name length limit
- **THEN** the statusline shows it unchanged, with no ellipsis
