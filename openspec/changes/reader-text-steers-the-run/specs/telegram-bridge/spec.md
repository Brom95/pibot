# telegram-bridge Specification Delta

## ADDED Requirements

### Requirement: A bridge control is worked while the prompt lane is busy

The system SHALL recognise a command it answers itself before it chooses the lane an update is worked on, and
SHALL work that command on a lane that a reader message in handover cannot hold. Two reader messages of one
chat are still worked in the order they arrived.

#### Scenario: A control arrives while a reader message is mid-handover

- **WHEN** a reader message of a chat is being handed over and the reader sends a bridge command
- **THEN** the command is worked without waiting for that handover, and the chat is told what the command did

#### Scenario: The reader's own order is kept

- **WHEN** two reader messages of one chat are fetched in one batch
- **THEN** they are worked in the order they arrived, whatever lane a control took between them

#### Scenario: An answer to an open question still answers

- **WHEN** a chat has a question open and the reader answers it while a run is in flight
- **THEN** the answer is worked on the lane that answers questions use, and is not delayed behind the run it
  waits for
