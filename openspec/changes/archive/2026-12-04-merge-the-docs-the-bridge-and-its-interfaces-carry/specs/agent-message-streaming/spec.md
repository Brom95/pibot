## ADDED Requirements

### Requirement: A window carries its chat's reports with its other interim blocks

For a chat whose cadence is a delivery window, the system SHALL gather report blocks in that window together with
the thinking and tool blocks it gathers, and SHALL deliver them in that window's message. For a chat whose cadence
is per-block the system SHALL deliver each report block as a message of its own.

#### Scenario: A report and a thinking block share one window message

- **WHEN** a thinking block and a compaction report arrive for a chat holding the 15-second window, and that
  window closes
- **THEN** the system sends one separated rich message carrying both, the report collapsed and silent

#### Scenario: A per-block chat is sent its report apart

- **WHEN** a thinking block and a report block arrive for a chat whose cadence is per-block
- **THEN** each is delivered as a message of its own and the system sends no window message for that chat

### Requirement: A piece of working text reaches the chat only when the agent finished it

The system SHALL deliver the agent's working text in pieces the agent finished writing. A piece the agent is
still writing SHALL NOT be delivered as content of its own, and a fragment of it SHALL NOT stand in place of what
the agent settled on.

#### Scenario: A half-written piece reaches no draft as its own block

- **WHEN** a run of a chat is mid-way through a piece of the agent's working text
- **THEN** the live draft of that chat carries no block of the unfinished piece, and the reader reads nothing
  that stands in place of the agent's settled text

#### Scenario: A finished piece arrives as one block of its own kind

- **WHEN** the agent finishes that piece of working text
- **THEN** the system delivers it as one block in the kind the piece is - thinking, tool action, heading or
  answer - and the reader reads the whole piece, not parts of it
