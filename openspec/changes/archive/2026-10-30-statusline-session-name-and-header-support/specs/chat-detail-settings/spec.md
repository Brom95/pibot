# Spec Delta

## ADDED Requirements

### Requirement: Store per-chat statusline element visibility
The system SHALL store, per chat, the visibility (on or off) for each statusline element: state, project, context, tokens, session.

#### Scenario: Element visibility stored per chat
- **WHEN** a user sets the visibility of a statusline element in the element submenu
- **THEN** the chat's element visibility state is stored and applies to that chat

#### Scenario: Element visibility persists across restart
- **WHEN** the bot restarts
- **THEN** the chat's statusline element visibility state is restored from the state store

### Requirement: Store per-chat statusline element position
The system SHALL store, per chat, the position (header or footer) for each statusline element: state, project, context, tokens, session.

#### Scenario: Element position stored per chat
- **WHEN** a user sets the position of a statusline element in the element submenu
- **THEN** the chat's element position state is stored and applies to that chat

#### Scenario: Element position persists across restart
- **WHEN** the bot restarts
- **THEN** the chat's statusline element position state is restored from the state store
