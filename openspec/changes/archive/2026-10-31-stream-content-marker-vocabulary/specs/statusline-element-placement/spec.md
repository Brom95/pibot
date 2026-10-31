# statusline-element-placement delta

## MODIFIED Requirements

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
