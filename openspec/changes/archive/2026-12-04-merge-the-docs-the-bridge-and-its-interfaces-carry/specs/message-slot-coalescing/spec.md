## REMOVED Requirements

### Requirement: Accumulate blocks into a 30-second slot

This requirement is removed with its heading: the figure the heading promises is not what the requirement holds.
Its own body has read "for as long as the window that chat chose — 15 seconds or 30 seconds" since
`2026-12-03-the-chat-chooses-15-or-30-second-delivery-windows`, which changed the body and left the title. The
accumulation it describes is re-added unchanged as "Accumulate blocks into the window the chat chose", and nothing
a reader receives changes.

### Requirement: Flush slot after 30 seconds

Removed for the same reason: the body already flushes "15 seconds for a chat holding the 15-second window, 30
seconds for a chat holding the 30-second window". Re-added unchanged as "A slot closes when the window its chat
chose has run".

## ADDED Requirements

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
