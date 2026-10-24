# Spec

## Purpose

The system SHALL expose a single global detail level for the intermediate agent
content that is streamed into the chat (the agent's thinking and the tool
actions it performs), and let a user tune that level from the start screen.
Levels are shared across all chats instead of being stored per chat.

## ADDED Requirements

### Requirement: Store a global thinking detail level

The system SHALL store a single thinking detail level chosen from off, summary,
or full, shared by all chats.

#### Scenario: Thinking level defaults to off

- **WHEN** the global thinking level has not been set and the agent produces
  thinking
- **THEN** the system delivers no thinking content

#### Scenario: User selects full thinking

- **WHEN** a user sets the thinking level to full through the menu
- **THEN** the system delivers thinking content in full for all subsequent agent
  runs

### Requirement: Store a global tool-action detail level

The system SHALL store a single tool-action detail level chosen from off,
summary, or full, shared by all chats.

#### Scenario: Tool actions default to off

- **WHEN** the global tool-action level has not been set and the agent performs
  tool actions
- **THEN** the system delivers no tool-action content

#### Scenario: User selects full tool actions

- **WHEN** a user sets the tool-action level to full through the menu
- **THEN** the system surfaces tool actions (inside the streamed message) for all
  subsequent agent runs

### Requirement: Persist the global levels

The system SHALL persist the global thinking and tool-action detail levels so
they survive a restart of the bot.

#### Scenario: Global levels survive a restart

- **WHEN** the bot restarts
- **THEN** the previously stored global detail levels are restored

### Requirement: Configure the global level through a start-screen menu

The system SHALL expose the thinking and tool-action detail levels through an
inline keyboard reachable from the start screen, and apply a new level when a
user selects it.

#### Scenario: Open the settings menu

- **WHEN** a user opens the detail-levels menu from the start screen
- **THEN** the system shows the current thinking and tool-action levels with
  options to change them

#### Scenario: Apply a new level

- **WHEN** a user selects a thinking or tool-action level from the menu
- **THEN** the system stores the new level and confirms it
