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
