# Spec Delta

## Purpose

Adds the reader-visible rules for two endings the daemon today describes with one sentence, and the rule
that a question this chat can answer reaches the chat instead of a refusal.

## ADDED Requirements

### Requirement: The line a chat reads is chosen from the cause
The system SHALL choose the line a chat reads at the end of a run from the cause the agent adapter named,
and SHALL keep one distinct line per cause: an ending whose tool call was never executed, an ending that
wrote no words and asked nothing, and an ending the daemon itself ended.

#### Scenario: An unexecuted call
- **WHEN** a run ended because the agent wrote its tool call as text and nothing executed
- **THEN** the chat reads a line that names that cause and no 🏁 line, and that line says how the reader
  continues the work

#### Scenario: No words and no question
- **WHEN** a run ended with no words and with no question outstanding
- **THEN** the chat reads the existing 🏁 line unchanged

#### Scenario: The daemon ended the run
- **WHEN** a drain or a restart ended the run
- **THEN** the chat reads the existing interruption line, and this change does not alter it

### Requirement: A question the chat can answer is carried to the chat
The system SHALL ask the reader in the chat a question the adapter recognised as answerable there, on the
existing dialog mechanism, with one control per option resolved by position and the reader own refusal
control left in place.

#### Scenario: A question arrives on an unfamiliar carrier
- **WHEN** an agent question reaches the bridge on a carrier the adapter has never seen and asks for a
  choice, a yes or no, or text
- **THEN** the reader is asked with controls, the answer the centre stored goes back to the asking side, and
  the refusal line is not published for it

#### Scenario: The reader refuses
- **WHEN** the reader closes the question instead of choosing
- **THEN** the asking side is told the question was refused, no option is invented, and the refusal is
  reported with the reason the reader gave

### Requirement: A held question is not answered by the daemon
The system SHALL leave a held question unanswered while it waits for the reader, and MUST NOT answer it
from the daemon own judgement about what the reader meant.

#### Scenario: A run closes while its question is held
- **WHEN** the run that asked a question ends while that question is still open
- **THEN** the question keeps its controls, the daemon sends no answer for it, and the next run re-asks it
  the way the existing re-ask rule states

### Requirement: A report an ending owed survives the process that owed it
The system SHALL tell, once it starts again, that a conversation last reached an ending which owes the reader a
report, and SHALL ask for that report without waiting for the reader to say anything. The evidence it reads is the
run record it already keeps together with the session record the agent owns; the system keeps no second copy of an
ending, and only the agent side answers what its own record says the last turn reached.

#### Scenario: The process that held the ending is gone
- **WHEN** the daemon starts again and a conversation's last recorded turn is an ending that wrote no report words
- **THEN** that session's agent is asked for the report on the ordinary prompt door, with no reader message having
  arrived

#### Scenario: The ending whose call was written as text is named as what it was
- **WHEN** the record ends with a turn whose whole text was a tool call written as text and nothing executed it
- **THEN** the agent is told that measured fact and asked either to re-issue the call in the form this harness takes
  calls or to write the final message the reader waits for

#### Scenario: One ending is not asked for twice
- **WHEN** the report the ask produced has reached the chat
- **THEN** the record's last turn is no longer an ending that owes words, and a later start asks nothing

#### Scenario: The ask is carried by the run it starts
- **WHEN** the woken agent answers the ask
- **THEN** its words travel to the chat as an ordinary run's answer, and the daemon adds no line of its own

### Requirement: A restart is not made slower by what a start reads
The system SHALL read what it needs about an unfinished run when it starts, and SHALL read no session record, wake
no session and ask no agent on the path that stops or restarts it. The drain keeps spending its window on the run
in flight and the answer being written, exactly as it did before this reading existed.

#### Scenario: A stop is asked for while a run is in flight
- **WHEN** the daemon is asked to stop or restart with a run in flight
- **THEN** no session record is opened, no agent is asked anything, and the drain window is spent on the run and
  its answer as before

#### Scenario: A record that cannot be read stops nothing
- **WHEN** the starting daemon asks about a session record and cannot read it
- **THEN** it falls back to the sentence it spoke before this reading existed, and the start continues

## MODIFIED Requirements

### Requirement: A session woken after a restart tells its agent
The centre SHALL wake every conversation its state file remembers with a working session, in the directory the
state file recorded, and SHALL put a sentence in front of that session agent through the same door a reader message
travels on. Whether a session is woken SHALL be conditioned on nothing about how the previous run ended. Which
sentence is spoken SHALL be read from the record the agent owns for that session: a conversation whose last
recorded turn reached an ending that owes the reader a report is asked for that report, and every other
conversation is told the reboot sentence it was told before.

#### Scenario: A remembered session is woken with no run records at all
- **WHEN** the centre starts and its state file remembers a conversation with a working session while nothing is
  known about any run of that conversation
- **THEN** the session is started in its own recorded directory and its agent receives the reboot sentence

#### Scenario: The notice is not duplicated by a later prompt
- **WHEN** a wake-up notice already carries a restart the bridge owed to that session
- **THEN** a later reader prompt does not tell the agent about the same restart a second time

#### Scenario: The last recorded turn closed without writing its report
- **WHEN** the woken session own record ends with a turn that reached its end and wrote no report words
- **THEN** the agent is asked for the report that ending owes, and is told neither that its turn was cut nor that a
  turn is missing from its record
