# chat-detail-settings Specification

## Purpose
The system exposes a single global detail level for the intermediate agent
content that is delivered during the run (the agent's thinking and the tool
actions it performs), and lets a user tune that level from the start screen.
Levels are shared across all chats instead of being stored per chat.

## Requirements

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
- **THEN** the system delivers no tool-action messages

#### Scenario: User selects full tool actions
- **WHEN** a user sets the tool-action level to full through the menu
- **THEN** the system delivers tool actions as separate silent messages for all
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

### Requirement: Back navigation sends valid Telegram MarkdownV2 text
The system SHALL send menu back-navigation edits through the Telegram MarkdownV2 converter so that markdown-significant characters are escaped before the edit is delivered.

#### Scenario: Back navigation from the detail menu returns to the start menu
- **WHEN** a user presses the back button from the detail-levels menu
- **THEN** the system edits the message with escaped Telegram MarkdownV2 text

#### Scenario: Back navigation from the project list returns to the start menu
- **WHEN** a user presses the back button from the project list
- **THEN** the system edits the message with escaped Telegram MarkdownV2 text

### Requirement: Detail levels persist through the state file binding
The system SHALL bind the detail-levels store to the state file directory so
persisted detail levels apply to settings changes.

#### Scenario: Changing a detail level when no state file is configured
- **WHEN** user changes a detail level in the settings menu and no state file is
  configured
- **THEN** the change is persisted and applied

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

### Requirement: Store per-chat delivery cadence

The system SHALL store, per chat, a delivery cadence: each block delivered as a message of its own, or blocks
delivered in windows of the length that chat chose — 15 seconds or 30 seconds. A chat that never chose has the
per-block cadence. The system SHALL persist the cadence so it survives a restart of the bot, and SHALL read it
when a block arrives, so a chat that changes cadence mid-run changes with its next block.

#### Scenario: Cadence stored per chat

- **WHEN** a user chooses a delivery cadence in the detail menu
- **THEN** the chat's cadence is stored and applies to that chat alone

#### Scenario: A chat that never chose streams each block

- **WHEN** a block arrives for a chat that never chose a cadence
- **THEN** the system delivers it in the per-block cadence

#### Scenario: Cadence persists across restart

- **WHEN** the bot restarts
- **THEN** the chat's delivery cadence is restored from the state store

#### Scenario: A change applies from the next block

- **WHEN** the reader changes the cadence while a run of that chat is streaming
- **THEN** the run continues with no interruption and its next block is delivered in the cadence now stored

#### Scenario: A chat holds the 15-second window

- **WHEN** the reader chooses the 15-second window for a chat
- **THEN** that chat's cadence is stored as the 15-second window, and its blocks are gathered into windows of 15
  seconds until the reader chooses another cadence

### Requirement: Delivery cadence toggle in detail menu

The system SHALL expose a delivery cadence control in the chat detail menu, positioned with the thinking,
tool-action and statusline settings, showing which cadence the chat holds and applying the choice when the
reader selects it. It offers each block as its own message, the 15-second window and the 30-second window. Its
wording comes from the interface's own table of sentences, and every word of the control stays in that table.

#### Scenario: Cadence control shows the state held

- **WHEN** the reader opens the detail menu of a chat
- **THEN** the delivery cadence control names each block as its own message, the 15-second window and the
  30-second window, and shows which one the chat holds

#### Scenario: Cadence chosen from the menu

- **WHEN** the reader selects a cadence in the detail menu
- **THEN** the chat's cadence is stored and the messages that follow arrive in it

#### Scenario: Back navigation stays valid text

- **WHEN** the reader leaves the cadence control by going back
- **THEN** the text the chat is sent is valid Telegram MarkdownV2, with no unescaped control characters
