# Spec Delta

## ADDED Requirements

### Requirement: Store per-chat statusline enabled state
The system SHALL store, per chat, a statusline enabled state (on or off).

#### Scenario: Statusline state stored per chat
- **WHEN** a user toggles the statusline in the detail menu
- **THEN** the chat's statusline enabled state is stored and applies to that chat

### Requirement: Persist per-chat statusline state
The system SHALL persist the per-chat statusline enabled state so it survives a restart of the bot.

#### Scenario: Statusline state persists across restart
- **WHEN** the bot restarts
- **THEN** the chat's statusline enabled state is restored from the state store

### Requirement: Statusline toggle in detail menu
The system SHALL expose a statusline toggle in the chat detail menu, positioned next to the thinking and tool-action level settings, and apply the new state when a user selects it.

#### Scenario: Statusline toggle applied from menu
- **WHEN** a user selects the statusline toggle in the detail menu
- **THEN** the chat's statusline enabled state is updated and subsequent messages reflect it
