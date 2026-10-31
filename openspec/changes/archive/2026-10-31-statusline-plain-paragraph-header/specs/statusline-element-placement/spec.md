# Spec Delta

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
- **THEN** they appear in the fixed element order (state, project, context, tokens, session) separated by `·`

### Requirement: Render statusline on every agent message with header and footer blocks
The system SHALL render the statusline header (statusline `paragraph` plus its `divider`) and the statusline footer (`footer` block) on each delivered rich message, at most one of each per message regardless of how many content blocks the message carries. Header and footer are rendered independently, so a chat may show only the header, only the footer, both, or neither.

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

## ADDED Requirements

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
