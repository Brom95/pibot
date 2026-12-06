## ADDED Requirements

### Requirement: A run opens its record in the run journal when its stream opens

The bridge keeps one record of the runs it believes are in flight, and its decisions about a chat's draft, its
drain and its resume are read out of that record. That record SHALL be opened by the fact that a run of a chat has
begun, and SHALL NOT wait for the door the run arrived through.

#### Scenario: A run that a wake began counts as in flight

- **WHEN** the bridge sees a run of a chat begin, and no record of that chat is open - the run came from a wake at
  a restart, from the wake-up a self-restart asked for, or from any door that is not an incoming message
- **THEN** the journal holds an open run for that chat from that moment
- **AND** the pass that keeps a run visible replays that chat's draft instead of closing it

#### Scenario: A record already open is not reopened

- **WHEN** a run of a chat begins and the door that raised the prompt already opened that chat's record
- **THEN** the record keeps the start it was given and the session reference it carries
- **AND** the bridge does not write a second open run for that chat

#### Scenario: The record still closes once, at the ending

- **WHEN** that run reports its ending
- **THEN** the record is closed by the ending, as a record opened by an incoming message is
- **AND** no open run is left behind for a chat whose run is over

### Requirement: A run that is live keeps a live view after its draft was closed

A draft can stop being a run's live view for reasons of the bridge's own. A block or an ending that reaches the
bridge for a chat holding no open draft SHALL NOT be dropped on the assumption that its run had already finalised:
a block reopens the live view, and an ending delivers its answer.

#### Scenario: A block arriving with no draft open reopens the live view

- **WHEN** a block of a run arrives for a chat whose draft the bridge has deleted
- **THEN** the bridge opens a draft for that chat again
- **AND** the block reaches that draft rather than being logged as an update after a finalised run

#### Scenario: An ending arriving with no draft open still delivers its answer

- **WHEN** a run reports its ending for a chat that holds no open draft
- **THEN** the answer of that ending is delivered to the chat as a message of its own
- **AND** the delivery is recorded in the journal the way any other delivery of a run's answer is

#### Scenario: A run that really did finalise is not revived

- **WHEN** the blocks of a chat whose run the bridge recorded as settled arrive no more and its ending was already
  delivered
- **THEN** the bridge holds no open draft and no open record for that chat
