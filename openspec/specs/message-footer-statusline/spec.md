# message-footer-statusline Specification

## Purpose
Lets the Telegram bridge surface the agent's current state and context on every agent message via a footer statusline, so users can see what the agent is doing at a glance.

## Requirements

### Requirement: Render a footer statusline on every agent message
The system SHALL render statusline blocks (header and/or footer) on every rich message in the streaming pipeline: the start draft, each interim stream block, and the final answer message. Statusline elements are rendered in the header (Telegram `heading` rich block, size 5) when positioned in the header, or in the footer (Telegram `footer` rich block) when positioned in the footer.

#### Scenario: Footer present on start draft
- **WHEN** a run starts and the start draft is created
- **THEN** the draft's blocks include header statusline block (size 5 heading) if any elements are positioned in header, and footer statusline block if any elements are positioned in footer

#### Scenario: Footer present on interim stream blocks
- **WHEN** an interim stream block (thinking or tool action) is delivered
- **THEN** the delivered rich message includes header statusline block (size 5 heading) if any elements are positioned in header, and footer statusline block if any elements are positioned in footer

#### Scenario: Footer present on final answer
- **WHEN** the run completes and the final answer is delivered
- **THEN** the final rich message includes header statusline block (size 5 heading) if any elements are positioned in header, and footer statusline block if any elements are positioned in footer

### Requirement: Statusline text reflects agent state and context
The system SHALL render statusline text containing the agent state, project, context usage, tokens usage, and session name, separated by `·` per placement (header or footer). The text updates on streaming to reflect the current state at each message. Statusline blocks are rendered only when the chat's statusline toggle is enabled and at least one element has visibility=on.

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
- **THEN** it includes the session name (first user message truncated to 20 runes) when configured

### Requirement: Statusline toggle in bot detail sub-menu
The system SHALL expose a statusline toggle in the bot detail sub-menu, positioned next to the thinking and tooling level settings, so a user can turn the status line on or off per chat. The setting is persisted in chat state. Statusline element submenus (with position and visibility toggles) are also exposed.

#### Scenario: Statusline toggle visible in detail menu
- **WHEN** the chat detail menu is shown
- **THEN** it includes a statusline on/off toggle next to the thinking and tooling level settings

#### Scenario: Statusline element submenus visible in detail menu
- **WHEN** the chat detail menu is shown
- **THEN** it includes statusline element submenu buttons (state, project, context, tokens, session)

#### Scenario: Statusline toggle persists per chat
- **WHEN** a user selects the statusline toggle state
- **THEN** the state is persisted in chat state and survives a restart of the bot

#### Scenario: Statusline disabled per chat
- **WHEN** the chat's statusline toggle is off
- **THEN** no statusline blocks (header or footer) are rendered on any agent message for that chat
