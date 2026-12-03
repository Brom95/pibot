# telegram-bridge

## ADDED Requirements

### Requirement: A question card is measured against the message it is drawn on

The interface SHALL measure the card it composes for one question - its heading, the question, and every
numbered option line - against the message budget the transport declares, before anything is drawn. The
budget is read from the one place the transport states it, and a card that would not fit one message is
never sent half.

#### Scenario: The card would not fit one message

- **WHEN** a question with its heading and its numbered options composes to more text than one message
  carries
- **THEN** no message is sent and no controls are offered, and the reader is never shown half a question

#### Scenario: A long question still fits

- **WHEN** a question of several thousand characters composes with its numbered options to a card within that
  budget
- **THEN** the reader is asked it whole, on the same controls and the same numbered lines as any other
  question

### Requirement: A question the interface will not draw releases the asking side and is named in the daemon's own account

When the composed question card would not fit one message, the interface SHALL leave the reader unasked, SHALL
release the asking side from its wait instead of leaving it standing, and SHALL name the card length and the
message budget it went over where the daemon keeps its own account. The frame the asking side reads carries a
refusal and no reason, so those two numbers stay in the journal rather than in the answer.

#### Scenario: The asking side is left waiting

- **WHEN** the card is refused while a run stands on the question
- **THEN** the run is released with a refusal, no dialog stays open in the centre, and no controls are left
  standing in the chat

#### Scenario: A refused card is read back later

- **WHEN** a reader of the journal asks why a question never reached the chat
- **THEN** the line the daemon wrote names the card length and the budget it went over
