## MODIFIED Requirements

### Requirement: A run whose agent process ended is ended at that exit

When the agent process of a non-detached run exits while that run is still running and no cut was asked of it, the
system SHALL close that run's record in the same pass that records the exit and SHALL deliver that run's own outcome
line naming it. Where the agent side stated how the run ended, an ending published at the exit carries that
statement; where none covers the run, the closing names the missing statement. A record of a gone process SHALL NOT
stand as what a chat waits behind.

#### Scenario: The exit while running closes the record it belongs to

- **GIVEN** no statement from the agent side covers that run, because its process died before writing one
- **WHEN** the process of a running, non-detached session exits and the bridge records that exit
- **THEN** that run's record is closed in the same pass, its outcome line says the process ended, and the ledger
  counts no unsettled run for that chat
- **AND** a drain asked for later finds nothing of that run to wait behind
- **AND** the ending that closing publishes names that the agent side left no statement behind

#### Scenario: The reader's next message reaches a host

- **WHEN** the reader writes to that chat after the exit and before any stop was asked
- **THEN** a fresh host reads his message and answers it, and the wait measured from his message to that answer is
  bounded by the quiet window a draft already keeps and not by the reader finding a control to pull

#### Scenario: An emergency control is not blocked behind a dead record

- **WHEN** the reader asks the emergency reboot while that record stands
- **THEN** the handling pass ends with the record given up on and the process replacement asked, or with a line to
  the chat naming why neither happened, and the journal carries that pass either way

#### Scenario: The idle exit keeps the handling it already has

- **WHEN** a session's process exits while the session is idle, with a draft mark on it and no run in flight
- **THEN** the draft mark comes off, the session is let go, and the chat is not sent a line about a process that
  exited unexpectedly
- **AND** that draft receives one ending and one only: the statement the agent side made, or the exit's own closing
  where no statement covers it

#### Scenario: A run whose ending was already delivered is not ended again at the exit

- **GIVEN** the agent side stated how the run of an open draft ended, and that ending reached the chat with the
  words the run wrote
- **WHEN** the process exits and the bridge records that exit
- **THEN** no ending composed at the exit reaches the chat for that draft, and the words the run wrote are what the
  chat keeps
- **AND** the line recording the exit says the ending was left alone, and names the kind the statement carried

#### Scenario: A statement that never reached the chat is what the exit publishes

- **GIVEN** the agent side stated how the run ended, and no ending for that draft was published before the process
  went
- **WHEN** the bridge records that exit
- **THEN** the one ending that draft receives carries the kind the agent side stated, and not a kind this side
  measured from what it could see
- **AND** the line recording the exit says the ending was published from the statement

#### Scenario: The statement is still read after the process that wrote it is gone

- **GIVEN** the process that wrote the statement is already gone when the bridge asks what that session's last run
  reached
- **WHEN** the bridge reads the record the agent keeps about its own session
- **THEN** the answer it acts on is the statement carried in that record, and the chat is not sent an ending
  composed over the words its run had already written
