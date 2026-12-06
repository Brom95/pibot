## MODIFIED Requirements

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
