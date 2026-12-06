# message-slot-coalescing Specification

## Purpose
Coalesce mid-run stream blocks into fixed 30-second slots so bursts of agent output are delivered as readable grouped messages instead of a rapid-fire stream of individual blocks.

## Requirements

### Requirement: Render accumulated blocks as one message
The system SHALL render all accumulated blocks for a slot as one rich message containing multiple blocks, with the footer statusline attached when enabled.

#### Scenario: Slot renders as one multi-block message
- **WHEN** a slot flushes
- **THEN** the system delivers a single rich message containing all accumulated blocks for that slot, with the statusline footer

### Requirement: Flush immediately on run completion

The system SHALL flush any open slot immediately when the run completes (`agent_end`), rather than waiting for the
window that chat chose to close.

#### Scenario: Run-end immediate flush

- **WHEN** the run completes and a slot is still open
- **THEN** the system flushes the active slot immediately and delivers it as one rich message

### Requirement: Accumulate blocks into the window the chat chose

The system SHALL accumulate all mid-run stream blocks (thinking, tool actions, text messages, and reports) into a
per-chat slot for a chat whose delivery cadence is windows, for as long as the window that chat chose — 15 seconds
or 30 seconds. A slot's clock starts when the first block arrives in that slot. For a chat whose cadence is
per-block the system accumulates no slot at all, because each block is delivered as a message of its own and a slot
would deliver it again.

#### Scenario: Slot starts on first block

- **WHEN** the first mid-run stream block arrives for a chat in window cadence and no slot is active
- **THEN** the system starts a new slot, records the slot start time, and begins accumulating blocks into it

#### Scenario: Subsequent blocks join the open slot

- **WHEN** a mid-run stream block arrives while a slot is open
- **THEN** the system appends the block to the current slot's buffer

#### Scenario: A chat in per-block cadence opens no slot

- **WHEN** mid-run blocks arrive for a chat whose cadence is per-block
- **THEN** the system starts no slot and accumulates nothing for that chat

#### Scenario: A slot in the 15-second window holds 15 seconds

- **WHEN** mid-run blocks arrive over 20 seconds for a chat whose cadence is the 15-second window
- **THEN** the system holds them in two slots of 15 seconds, not in one slot of 30 seconds

### Requirement: A slot closes when the window its chat chose has run

The system SHALL flush a slot exactly when the window its chat chose has elapsed since the slot's first block
arrived — 15 seconds for a chat holding the 15-second window, 30 seconds for a chat holding the 30-second window —
regardless of new arrivals during the window.

#### Scenario: A chat holding the 30-second window closes its slot at 30 seconds

- **WHEN** 30 seconds have elapsed since the slot's first block arrived for a chat holding the 30-second window
- **THEN** the system closes the slot and prepares its accumulated blocks for delivery

#### Scenario: A 15-second window flushes its slot at 15 seconds

- **WHEN** 15 seconds have elapsed since the slot's first block arrived for a chat holding the 15-second window
- **THEN** the system closes the slot and prepares its accumulated blocks for delivery
