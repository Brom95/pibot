# Spec Delta

## ADDED Requirements

### Requirement: Draft carries exactly one statusline header
The system SHALL keep exactly one statusline header (one statusline `paragraph` block followed by its `divider` block) at the top of an accumulating draft, replacing the previous statusline header on each incremental update instead of accumulating one per update. When no element is positioned in the header, the draft SHALL carry no statusline header and no statusline `divider`.

#### Scenario: Multiple updates keep one statusline header
- **WHEN** a run streams multiple blocks into a draft message and elements are positioned in the header
- **THEN** the draft has a single statusline paragraph and a single statusline `divider` at the top, not one per block

#### Scenario: Header text refreshes on each update
- **WHEN** the statusline text changes between two draft updates (for example state or token usage changes)
- **THEN** the draft's statusline paragraph reflects the latest statusline text and the previous statusline paragraph is gone

#### Scenario: Header-only chats keep the draft header-only at the top
- **WHEN** elements are positioned in the header and the draft accumulates content
- **THEN** the statusline paragraph and its `divider` remain the first two blocks of the draft, above all content blocks

### Requirement: Draft content is never consumed as a statusline marker
The system SHALL treat accumulated agent content as content, not as statusline structure: refreshing the statusline on a draft update SHALL remove only the leading statusline header run and trailing statusline `footer` blocks, and SHALL preserve every content block, including agent-authored `heading`, `paragraph`, `details`, `preformatted`, `list`, and `quote` blocks.

#### Scenario: Agent heading in the draft survives a statusline refresh
- **WHEN** a draft contains an agent-authored `heading` content block and a later draft update refreshes the statusline header
- **THEN** the agent-authored `heading` block is still present in the delivered draft at the same position relative to the other content blocks

#### Scenario: Statusline refresh is idempotent on content
- **WHEN** a draft update refreshes the statusline and the content is unchanged
- **THEN** the content blocks of the delivered draft are byte-for-byte the same set and order as before the refresh

#### Scenario: Content blocks are not trimmed when there is no statusline header
- **WHEN** the statusline master toggle is off and a draft accumulates content
- **THEN** all content blocks are delivered and no block is removed as statusline structure
