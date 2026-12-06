# Spec Delta

## ADDED Requirements

### Requirement: An interim block of a run enters the chat's history once

The system SHALL deliver each interim block of a run into the chat's delivered messages once. A block
whose delivery the chat's transport took SHALL NOT be delivered again by another door of the same run,
whichever accumulator — the live draft, the delivery window or the safety net — holds its copy.

#### Scenario: The safety net does not send what the window already sent

- **WHEN** a window message carrying a thinking block was taken by the transport, and the safety net's window expires later in the same run with a copy of that block in it
- **THEN** the safety net sends no message containing that thinking block

#### Scenario: The window's copy and the draft's copy are one delivery

- **WHEN** a chat's live draft and its delivery window both hold the same tool block, and a door closes that draft
- **THEN** the chat is sent one message containing that tool block, and the other door sends nothing for it

#### Scenario: A block whose delivery was refused is still owed

- **WHEN** the message that carried a block was refused by the transport and the retry was refused too
- **THEN** the block is not counted as delivered, and the door that still holds its copy owes it to the chat
