## MODIFIED Requirements

### Requirement: A self-restarted host wakes its own conversation with a prompt

The system SHALL, when the host of a conversation ends by its own accepted self-restart ask, start a run of that
conversation in the next process from a wake-up prompt built from the ask that marker carries, and SHALL say in
that conversation one line naming the wake-up, the age of the window and the ask that caused it. The obligation is
owed once per accepted ask, and only to the conversation whose host ended that way. The obligation is spent at the
moment the next process of that conversation begins the run built from it, and not before: a settling process that
marks it spent while no next process has started has consumed a wake-up the conversation never received.

#### Scenario: The fresh process continues without waiting for a reader message

- **WHEN** the session of a conversation starts in the fresh process after that conversation's host ended by an
  accepted self-restart ask
- **THEN** the bridge hands the session a wake-up prompt built from the ask stored in the marker, and the run begins
- **AND** the conversation receives one line naming the wake-up, the age of the window and who asked for the restart

#### Scenario: The wake-up is owed once, not at every session start

- **WHEN** the session of that conversation starts again later for an ordinary reader message
- **THEN** no wake-up prompt is sent and no wake-up line is said, the owed fact having been consumed by the first one

#### Scenario: A wake-up is not spent by the process that armed it

- **WHEN** the run that carried the accepted ask settles and no next process of that conversation has started
- **THEN** the obligation stays owed, and the marker keeps the ask until a fresh process begins a run from it

#### Scenario: A bridge restart the reader asked for is not woken by this requirement

- **WHEN** the reader asks `/restart` or `/reboot` and the bridge's own process is replaced
- **THEN** no wake-up prompt is sent by this requirement, and the resume path the bridge already has for a cut run
  stays the only continuation it offers

## ADDED Requirements

### Requirement: An owed wake-up says what it waits for and what the reader can reach

While a self-restart obligation is owed and no fresh process has begun a run from it, the system SHALL say in that
conversation and in the journal what is owed, how long the ask has been waiting, and which systemd unit and which
control the reader can use to move the service by hand. A reader who decides the wait has run long enough SHALL be
able to learn both from the journal line the ask wrote, without searching the machine for the name of the thing to
stop.

#### Scenario: The wait is named, with its age

- **WHEN** a self-restart obligation has been owed longer than the moment the settling process that armed it
- **THEN** the conversation carries one line naming the owed wake-up and the age of the wait, and the journal
  carries the same fact with the unit name and the control

#### Scenario: A reader who stops the service is met by the wake-up, not by silence

- **WHEN** the reader stops or restarts the unit while the obligation is still owed
- **THEN** the process that starts next begins the owed run from the ask, and the conversation is told that this
  wake-up came from the ask it was already waiting on
