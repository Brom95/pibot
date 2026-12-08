## ADDED Requirements

### Requirement: A growing thought reaches the live draft before it finishes

While a thinking block of a run is still being written, the system SHALL carry its accumulated raw
text to the chat's live draft promptly, without waiting for the block's end, at a pace the transport
survives. The decorated form of the block SHALL travel only in the blocks that go into history, and
the raw growth SHALL NOT be sent as a message of its own, notified, or counted as a delivery of the
block it grows into. A chat that reads reasoning at the off level receives no growth of it.

#### Scenario: A thought longer than the delivery window

- **WHEN** the agent streams a thinking block that outlasts a delivery window of the chat
- **THEN** the live draft shows the thought's growing raw text while the block is still open, and
  the window message still carries the decorated block once the block has finished

#### Scenario: The block finishes

- **WHEN** the end of the open thinking block arrives after its growth reached the draft
- **THEN** the raw growth in the draft is replaced by the decorated block in its place, and the
  thought is not shown twice in the draft

#### Scenario: Reasoning is hidden from the chat

- **WHEN** the chat reads reasoning at the off level and the agent streams a thinking block
- **THEN** no growth of that block reaches the draft, while the finished block still obeys the same
  level as before

#### Scenario: The run ends while the thought still grows

- **WHEN** the run is stopped or its draft closes while a thinking block is still growing
- **THEN** the raw growth travels nowhere further and no message carries it
