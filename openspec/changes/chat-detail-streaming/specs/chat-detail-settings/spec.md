# Spec Delta

## Purpose

Gives each chat its own configurable detail level for the intermediate agent content that is streamed into the chat, and lets a user tune that level from the start screen.

## ADDED Requirements

### Requirement: Store per-chat thinking detail level
The system SHALL store, per chat, a thinking detail level chosen from off, summary, or full.

#### Scenario: Thinking level defaults to off
- **WHEN** a chat has no stored thinking preference and the agent produces thinking
- **THEN** the system delivers no thinking content

#### Scenario: User selects full thinking
- **WHEN** a user sets the thinking level to full through the menu
- **THEN** the system delivers thinking content in full for subsequent agent runs

### Requirement: Store per-chat tool-action detail level
The system SHALL store, per chat, a tool-action detail level chosen from off, summary, or full.

#### Scenario: Tool actions default to off
- **WHEN** a chat has no stored tool-action preference and the agent performs tool actions
- **THEN** the system delivers no tool-action messages

#### Scenario: User selects full tool actions
- **WHEN** a user sets the tool-action level to full through the menu
- **THEN** the system delivers a message for each tool action for subsequent agent runs

### Requirement: Persist per-chat detail levels
The system SHALL persist the per-chat thinking and tool-action detail levels so they survive a restart of the bot.

#### Scenario: Detail levels survive a restart
- **WHEN** the bot restarts
- **THEN** the previously stored per-chat detail levels are restored

### Requirement: Configure detail levels through a start-screen menu
The system SHALL expose the thinking and tool-action detail levels through an inline keyboard reachable from the start screen, and apply a new level when a user selects it.

#### Scenario: Open the settings menu
- **WHEN** a user opens the detail-levels menu from the start screen
- **THEN** the system shows the current thinking and tool-action levels with options to change them

#### Scenario: Apply a new level
- **WHEN** a user selects a thinking or tool-action level from the menu
- **THEN** the system stores the new level and confirms it
