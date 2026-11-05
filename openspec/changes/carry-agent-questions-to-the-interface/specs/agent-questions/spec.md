# Spec Delta

## Purpose

Defines the question an agent asks the reader as one concept that every layer can name: how the agent
adapter recognises it, what the centre holds, and what no layer may do to it.

## ADDED Requirements

### Requirement: The kernel facade entity is what the adapter meets first
The agent adapter SHALL recognise an agent question from the facade entity the kernel defines for extension UI:
one request record with a unique identifier and a method name. The dialog methods of that facade are carried as
a question and translated into this project own question concept, which is the language the centre speaks. A
fire-and-forget record of that facade MUST NOT be answered as a question. A facade method name MUST NOT appear
in the centre own wording or in the words a reader reads.

#### Scenario: A dialog method carries a question upward
- **WHEN** a request arrives on one of the four dialog methods
- **THEN** it reaches the centre as this project own question concept with the prompt and the options the asking
  side gave, and the answer that comes back is sent on the same `id`

#### Scenario: A fire-and-forget record arrives
- **WHEN** a request arrives on `notify`, `setStatus`, `setWidget`, `setTitle` or
  `set_editor_text`
- **THEN** nothing answers it, and it is not put to the reader as a question

#### Scenario: A record the kernel does not name arrives
- **WHEN** a request arrives with a `method` the kernel does not define
- **THEN** the adapter reads the answer slot the record states (options offered, a text slot, or a stated
  yes-or-no) and carries it only when a slot is stated, the adapter says in its own log that it met a facade it
  does not know, and it invents no kernel semantics for that record

### Requirement: Recognise an agent question by the answer it asks for
The agent adapter SHALL decide that a record is a question to the reader from the answer it asks the reader to
supply — one choice out of a list, yes or no, or whatever text the reader types — and MUST NOT decide it from the
name of a tool or of a package that carried it. The kernel facade entity is read first (the requirement above);
the answer-slot decision is what the adapter applies to a record the kernel does not name.

#### Scenario: Two carriers of one answer shape
- **WHEN** two interactions ask the reader for one choice out of the same list, one through a method this
  adapter already speaks and one through a carrier the adapter has never seen
- **THEN** both reach the centre as the same question shape with the same options in the same order

#### Scenario: A name the adapter does not know carries no refusal by itself
- **WHEN** an interaction arrives on an unknown carrier name and asks the reader to supply an answer
- **THEN** the question is carried as a question, and the unknown name changes nothing about it

### Requirement: A question the chat can answer is not refused at the adapter
The system SHALL carry a question that the chat can answer up to the centre as a question, and SHALL keep
the named refusal only for what the transport truly cannot carry, stated with the reason the transport
gives.

#### Scenario: A question this chat can answer
- **WHEN** a question asks for a choice, a yes or no, or text
- **THEN** the reader is asked in the chat, the question stays open in the centre, and no refusal notice is
  published for it

#### Scenario: A question that needs the agent own interface
- **WHEN** a question needs a control this transport cannot build
- **THEN** the refusal names that limit, nothing answers the question, and the asking side is released with
  that refusal

### Requirement: A run holds the question it ended with
The system SHALL keep a run open while the question that run asked is still open, and MUST NOT classify
that ending as a run that wrote no answer.

#### Scenario: A run ends with its question outstanding
- **WHEN** the agent ends a turn having asked the reader a question that has no answer yet
- **THEN** no closing ask is sent to the agent, no line saying the run wrote no answer is published, and the
  question keeps its controls

#### Scenario: The answer arrives
- **WHEN** the reader answers that question
- **THEN** the answer reaches the question it belongs to, and the run ends on its own ending

### Requirement: An ending carries the cause the adapter measured
The agent adapter SHALL classify an ending whose assistant message carried a tool call as text while no
call executed as that kind of ending, and SHALL name that kind to the agent and to the centre. The system
MUST NOT tell the agent it finished, and MUST NOT tell the chat the run wrote no answer, when the cause is
an unexecuted call.

#### Scenario: A call written as text
- **WHEN** the assistant message carries a tool call in text, no call executed, and the agent reported no
  error
- **THEN** the agent is told its call was not executed and how to issue it, and the chat reads that same
  cause

#### Scenario: A run that truly wrote no words
- **WHEN** an ending carries no words and asked no question
- **THEN** the run is asked for the answer it owes exactly as it is asked today

### Requirement: Foreign names stay in the adapter mapping
Every question concept the adapter maps from a foreign agent SHALL appear in the shared vocabulary this
project publishes, and a foreign method or tool name MUST NOT enter the centre's own wording or the words
a reader reads.

#### Scenario: A reader asks what the daemon carried
- **WHEN** a reader reads the daemon own account of a question
- **THEN** the account names this project own concept and not a package tool name

## ADDED Requirements

### Requirement: A question that offered options also takes a typed answer
The carried question shape SHALL let the reader answer a choice question with words they typed, and the typed
words SHALL decide the answer against any option the reader also picked. The asking side is told which of the
two the reader gave. The Master decided this shape on 2026-11-05, after row 1.1 measured that dsh and opencode
both give their reader that choice.

#### Scenario: The reader types instead of choosing
- **WHEN** a choice question is open and the reader sends words instead of pressing an option control
- **THEN** the question is answered by those words, the asking side is told the answer was typed, and no option
  is invented for the reader

#### Scenario: A typed answer and a press both arrive
- **WHEN** the reader presses one option and types words for the same open question
- **THEN** the typed words decide the answer, and the press is reported as superseded rather than dropped in
  silence

#### Scenario: Several questions are open and the words name no one
- **WHEN** a chat holds more than one open question and the reader types words that name none of them
- **THEN** no question is answered, and the reader is told which questions are open

### Requirement: An interface understands that a question can arrive from the agent
The interface SHALL treat a question that arrives from the agent as something it is asked to put in front of the
reader, on the controls it already owns, and MUST NOT render it as answer text or as the outcome line of a run.
The interface SHALL keep the question open until the reader answers it or refuses it, SHALL send an answer to the
question it belongs to, and SHALL report a refusal to the asking side with the reason the reader gave.

#### Scenario: A question arrives while its run is closing
- **WHEN** the run that asked a question ends while that question has no answer
- **THEN** the question keeps its controls, the interface sends no line saying the run wrote no answer, and the
  next run re-asks it under the existing re-ask rule

#### Scenario: A question needs a control this kernel cannot carry
- **WHEN** a question needs the agent own interface, which this kernel reports as unavailable
- **THEN** the interface tells the reader that the question exists and cannot be answered from the chat, names
  the reason, and no answer is invented for it

#### Scenario: A reader reads the daemon own account of an agent question
- **WHEN** a reader reads what the daemon says about a question that came from the agent
- **THEN** the account names this project own question concept, and no kernel facade name and no package tool
  name appears in it
