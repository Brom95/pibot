## MODIFIED Requirements

### Requirement: A self-restarted host wakes its own conversation with a prompt

The system SHALL, when the host of a conversation ends by its own accepted self-restart ask, start a run of that
conversation in the next process from a wake-up prompt built from the ask that marker carries, and SHALL say in
that conversation one line naming the wake-up, the age of the window and the ask that caused it. The obligation is
owed once per accepted ask, and only to the conversation whose host ended that way. The obligation is spent at the
ending of a run that reached the conversation with something delivered, and not at the moment the drive picks the
debt up: a woken process that exits with an empty ending has delivered no wake-up, whatever it began.

#### Scenario: The fresh process continues without waiting for a reader message

- **WHEN** the session of a conversation starts in the fresh process after that conversation's host ended by an
  accepted self-restart ask
- **THEN** the bridge hands the session a wake-up prompt built from the ask stored in the marker, and the run begins
- **AND** the conversation receives one line naming the wake-up, the age of the window and who asked for the restart

#### Scenario: The wake-up is owed once, not at every session start

- **WHEN** the session of that conversation starts again later for an ordinary reader message
- **THEN** no wake-up prompt is sent and no wake-up line is said, the owed fact having been consumed by the first one

#### Scenario: A woken process that ends with nothing delivered does not spend the debt

- **WHEN** the process started from the wake-up prompt exits while its run is still running, and the ending that
  reaches the chat for that run carries no text
- **THEN** the debt is owed again rather than spent, and the marker keeps the ask
- **AND** the next start of that conversation offers the same wake-up, inside the window the accepted ask wrote

#### Scenario: The retry stays inside the window one accepted ask wrote

- **WHEN** a woken process ends without delivering, twice for one accepted ask
- **THEN** the ask is not re-offered a third time while the window of that accepted ask still stands, and the
  conversation is told that this ask's wake-up was given up on

#### Scenario: A bridge restart the reader asked for is not woken by this requirement

- **WHEN** the reader asks `/restart` or `/reboot` and the bridge's own process is replaced
- **THEN** no wake-up prompt is sent by this requirement, and the resume path the bridge already has for a cut run
  stays the only continuation it offers

## ADDED Requirements

### Requirement: An owed wake-up says what it waits for and what the reader can reach

While a self-restart obligation is owed and no run of that conversation has been woken from it to a delivered
ending, the system SHALL say in that conversation and in the journal what is owed and how long it has stood, and
SHALL name in the journal the unit that runs the bridge and the control the reader can use for it. A reader who
decides the wait has run long enough SHALL be able to learn both from the journal of the moment, without searching
the machine for the name of the thing to stop.

#### Scenario: The wait is named with its age and its door

- **WHEN** a self-restart obligation has stood owed past the settling of the run that armed it
- **THEN** the conversation carries one line naming the owed wake-up and the age of the wait
- **AND** the journal carries the same fact with the unit name and the control named in words

#### Scenario: A reader who moves the service by hand is met by the wake-up, not by silence

- **WHEN** the reader stops or restarts that unit while the obligation is still owed
- **THEN** the process that starts next begins the owed run from the ask, and the conversation is told that this
  wake-up answers the ask it was already waiting on
