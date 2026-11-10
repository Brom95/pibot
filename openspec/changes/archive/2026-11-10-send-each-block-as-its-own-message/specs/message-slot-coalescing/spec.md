# Spec Delta

## MODIFIED Requirements

### Requirement: Accumulate blocks into a 30-second slot

The system SHALL accumulate all mid-run stream blocks (thinking, tool actions, text messages, and reports) into
a per-chat slot for a chat whose delivery cadence is windows. A slot's 30-second clock starts when the first
block arrives in that slot. For a chat whose cadence is per-block the system accumulates no slot at all, because
each block is delivered as a message of its own and a slot would deliver it again.

#### Scenario: Slot starts on first block

- **WHEN** the first mid-run stream block arrives for a chat in window cadence and no slot is active
- **THEN** the system starts a new slot, records the slot start time, and begins accumulating blocks into it

#### Scenario: Subsequent blocks join the open slot

- **WHEN** a mid-run stream block arrives while a slot is open
- **THEN** the system appends the block to the current slot's buffer

#### Scenario: A chat in per-block cadence opens no slot

- **WHEN** mid-run blocks arrive for a chat whose cadence is per-block
- **THEN** the system starts no slot and accumulates nothing for that chat
