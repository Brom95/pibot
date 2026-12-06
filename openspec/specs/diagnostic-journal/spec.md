# diagnostic-journal Specification

## Purpose
Keep the daemon's journal an observable the operator can read. The journal carries one record for each thing that changed and no record for progress that changes nothing, a successful interface answer is recorded by method, outcome and size while a failed one keeps the reason the interface named, and one switch restores the whole agent stream when a human asks for it.

## Requirements

### Requirement: The journal carries one record per signal

The system SHALL write at most one journal record for each thing that changed, and SHALL NOT write a record for
progress that changes nothing. Where an operator needs the dropped detail, the system SHALL offer one switch that
restores it. A successful interface answer SHALL be recorded as its method, its outcome and its size; a failed one
SHALL keep the reason the interface named.

#### Scenario: A streamed delta is not a signal

- **WHEN** the agent streams partial output of a message or a tool argument
- **THEN** the journal carries no record for that delta

#### Scenario: A state change is a signal

- **WHEN** a turn, a message or a tool execution opens or closes
- **THEN** the journal carries exactly one record naming it

#### Scenario: The stream is asked for

- **WHEN** the operator starts the daemon with the agent-event switch on
- **THEN** every agent event is recorded, as it was before the switch existed

#### Scenario: An interface answer fails

- **WHEN** the interface answers a call with a failure
- **THEN** the record carries the method, the size of the answer and the reason the interface named, because that
  reason is the only witness

### Requirement: The journal carries what the agent process writes to its error stream

The system SHALL read the agent process error stream as it arrives and write each line into the daemon's own log naming
the process it came from, and SHALL keep enough of the tail of that stream for the message that reports the process
gone. An extension's one-line message SHALL be findable in the journal of the process that ran it.

#### Scenario: An extension logs one line while the run is alive

- **WHEN** the agent process writes one line to its error stream during a run
- **THEN** `journalctl --user -u pibot.service` carries that line, named by the process that wrote it, before the run
  ends

#### Scenario: The process dies

- **WHEN** the agent process exits with something on its error stream
- **THEN** the exit answer still carries the tail of that stream, as it does today

#### Scenario: The stream says nothing

- **WHEN** the agent process writes nothing to its error stream
- **THEN** the journal gains nothing from this plumbing

### Requirement: The journal states what happened, not what was intended

The system SHALL state, in a record about its own action, the outcome that action returned rather than the outcome
it set out to reach. Where an interface refused that action, the record SHALL carry the reason the interface named
and the shape of what the bridge sent - including what the bridge took off for a second offer and which shape the
interface took - so that the next refusal names the thing the interface would not take.

#### Scenario: A closing says what its delivery did

- **WHEN** the system closes a draft and sends what that draft carried
- **THEN** the record of that closing answers with the transport's own outcome - the message taken, or the
  refusal with the reason the transport named

#### Scenario: A record does not contradict the refusal above it

- **WHEN** the transport refused the message a closing sent
- **THEN** no record of that same closing states that the content was delivered

#### Scenario: A refusal names what was sent to it

- **WHEN** the transport refuses a rich message
- **THEN** the record carries the kinds of block the payload held, so the reason reads against something concrete

#### Scenario: A healthy delivery stays one line

- **WHEN** a closing's message is taken by the transport
- **THEN** the journal holds one record of that closing, and no second record about the same send

#### Scenario: The record names what was taken off

- **WHEN** the bridge offers a refused message again with part of its own making removed
- **THEN** the record names the kinds of block it took off, so the reader of the journal can see which kind the
  transport would not accept

#### Scenario: The record says which shape was taken

- **WHEN** the transport takes one shape of a message and refused the other
- **THEN** the journal says which of the two shapes arrived, and a reader of it does not have to infer that the
  decoration is what is missing from the message

### Requirement: An agent-side journal line is written where a reader of the stream exists

A unit that runs inside the harness process SHALL write its journal line to that process's error stream when the session runs in a mode whose streams the daemon reads and logs, and SHALL NOT write such a line when the session runs in the terminal the reader is working in. Where nothing states which mode the session runs in, the line SHALL be written.

#### Scenario: The session is the one the bridge launched

- **WHEN** the bridge runs the harness in its rpc mode and the unit has a line to journal about the run
- **THEN** the line reaches the daemon's log naming the process it came from, word for word as it reads today

#### Scenario: The session is the terminal the reader works in

- **WHEN** the harness runs in the reader's own terminal and the unit has a line to journal about the run
- **THEN** nothing is written to the terminal's streams, and the area the terminal is drawing is left whole

#### Scenario: Nothing states which mode the session runs in

- **WHEN** neither the harness nor the run's boundary hands the unit a mode for the session
- **THEN** the line is written as it is today, and no journal a machine reads loses it

### Requirement: A fact a journal line states reaches its reader by the path that already carries it

Where a unit writes no journal line, the fact that line stated SHALL stand in the record entry the unit appends to the session's own record, and in the answer of the tool call the fact came from. A unit SHALL NOT open a second channel - a published status, a notification, a message of its own - to repeat a fact those two already carry.

#### Scenario: A run ends in the reader's terminal

- **WHEN** a run of the unit ends in a session whose error stream no reader logs
- **THEN** the ending is readable as the entry the session keeps, and no second copy of it is drawn for the reader

#### Scenario: An ask is refused in the reader's terminal

- **WHEN** the unit's own tool refuses an ask in such a session
- **THEN** the refusal reaches the reader as the answer of that call, and the line the daemon would have logged is not written

### Requirement: An agent-side fact reaches the daemon journal once

Where a unit's journal line reaches the daemon through the harness process's error stream, the unit SHALL NOT also write that line to the daemon's journal by a path of its own. One agent-side fact SHALL appear once in the journal the machine reads, and the record of the process it came from SHALL stay with it.

#### Scenario: A line the daemon already logs

- **WHEN** a session runs in a mode whose error stream the daemon logs, and the unit has a line to journal
- **THEN** the journal holds that line once, carrying the record of the process it came from, and holds no second copy of it written by the unit

#### Scenario: The line is not lost with the second path

- **WHEN** the unit's own journal path is removed from a unit that writes to the error stream
- **THEN** the line still reaches the journal the machine reads, and the reading that names which process wrote it is unchanged
