# Spec Delta

## Purpose

Lets the Telegram bridge surface the agent's current state and context on every agent message via a footer statusline, so users can see what the agent is doing at a glance.

## ADDED Requirements

### Requirement: Render a footer statusline on every agent message
The system SHALL render a footer statusline block on every rich message in the streaming pipeline: the start draft, each interim stream block, and the final answer message. The footer uses the Telegram `footer` rich block type.

#### Scenario: Footer present on start draft
- **WHEN** a run starts and the start draft is created
- **THEN** the draft's blocks include a `footer` block with the current statusline text

#### Scenario: Footer present on interim stream blocks
- **WHEN** an interim stream block (thinking or tool action) is delivered
- **THEN** the delivered rich message includes a `footer` block with the current statusline text

#### Scenario: Footer present on final answer
- **WHEN** the run completes and the final answer is delivered
- **THEN** the final rich message includes a `footer` block with the current statusline text

### Requirement: Statusline text reflects agent state and context
The system SHALL render statusline text containing the agent state, project, engine, and token progress, separated by `·`. The text updates on streaming to reflect the current state at each message. The statusline is rendered only when the chat's statusline toggle is enabled.

#### Scenario: Statusline shows running state
- **WHEN** the agent is processing a prompt
- **THEN** the statusline begins with the running state indicator (for example, "⏳ running")

#### Scenario: Statusline shows project and engine
- **WHEN** the statusline is rendered during a run
- **THEN** it includes the current project name and the active engine identifier

#### Scenario: Statusline updates during streaming
- **WHEN** a new stream block is delivered
- **THEN** its footer statusline text reflects the latest agent state and progress

### Requirement: Statusline toggle in bot detail sub-menu
The system SHALL expose a statusline toggle in the bot detail sub-menu, positioned next to the thinking and tooling level settings, so a user can turn the status line on or off per chat. The setting is persisted in chat state.

#### Scenario: Statusline toggle visible in detail menu
- **WHEN** the chat detail menu is shown
- **THEN** it includes a statusline on/off toggle next to the thinking and tooling level settings

#### Scenario: Statusline toggle persists per chat
- **WHEN** a user selects the statusline toggle state
- **THEN** the state is persisted in chat state and survives a restart of the bot

#### Scenario: Statusline disabled per chat
- **WHEN** the chat's statusline toggle is off
- **THEN** no footer statusline is rendered on any agent message for that chat
