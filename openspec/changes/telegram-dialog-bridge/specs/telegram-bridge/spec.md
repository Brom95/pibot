## ADDED Requirements

### Requirement: A dialog the agent asks reaches the reader of the chat

The bridge SHALL deliver a user-facing dialog the agent asked for, and return the reader's answer to the agent. A dialog that reaches the bridge is not answered by the bridge on the reader's behalf, and a reader is not left with a run that waits without being told it waits.

#### Scenario: choices are offered as buttons

- **WHEN** the agent asks the reader to choose between options
- **THEN** the chat shows one control per option, each carrying the option it names
- **AND** an option the asking side marked as recommended is shown as recommended rather than as just another option
- **AND** choosing one returns that option to the agent and closes the dialog

#### Scenario: a free answer is given as the next message

- **WHEN** the agent asks the reader for text
- **THEN** the chat says what is being asked and that the next message in that chat is the answer
- **AND** the next message is delivered to the agent as the answer once

#### Scenario: a reader refuses

- **WHEN** the reader chooses not to answer
- **THEN** the agent receives a refusal, not an invented answer
- **AND** the run continues along the path the asking side defined for a refusal

#### Scenario: the asking side times out first

- **WHEN** the asking side set a timeout and it expires before the reader answers
- **THEN** the bridge does not send an answer of its own
- **AND** the chat records that the question was asked and is no longer open

#### Scenario: a question the asking side gave no deadline stays open

- **WHEN** the asking side asked without setting a timeout
- **THEN** the bridge holds the question open until the reader answers it, the reader refuses it, or the
  conversation ends
- **AND** the bridge never closes a live question because a clock of its own ran out

#### Scenario: an accepted tap marks the question it answered

- **WHEN** the reader taps a control and the centre accepts it as the answer
- **THEN** the question message is rewritten: its controls are taken away and the accepted choice is named
  in the words of the numbered line the reader tapped
- **AND** a refusal the reader gave is named as a refusal, not left as a silent control
- **AND** a tap the centre accepted for no open question leaves the question message as it stands and is
  answered with the notice that the question is closed

#### Scenario: what a chat already accumulated arrives before the question asked in it

- **WHEN** a question is asked in a chat that still holds buffered run content
- **THEN** the bridge delivers the buffered content first and the question after it
- **AND** the reader is not left with a stream arriving after the question that reads like an answer to it

### Requirement: The answer reaches the question it belongs to

The bridge SHALL route an answer to the open question it was given, and only that one, and SHALL refuse an answer for a question that is no longer open.

#### Scenario: two questions are open

- **WHEN** two dialogs are open in the same chat and the reader answers one
- **THEN** only that dialog is resolved, and the other stays open and remains answerable

#### Scenario: a chat is shown one question at a time

- **WHEN** a question is asked while the chat already holds a question it was shown
- **THEN** the centre holds the new question and does not put it in front of the reader until the question
  the chat was shown is answered, refused, or closed
- **AND** a message the chat types answers the question the chat was shown, not a question the chat never saw
- **AND** a question that is held stays answerable by the handle the centre issued for it

#### Scenario: an answer arrives after the run ended

- **WHEN** the reader answers a dialog whose run has already ended
- **THEN** the bridge refuses the answer and says why in that chat
- **AND** nothing is written to the agent for that question

### Requirement: A dialog this bridge cannot forward is named, not swallowed

The bridge SHALL report a dialog its transport cannot render, and SHALL NOT block the agent forever waiting for an answer that cannot arrive.

#### Scenario: a dialog needs the asking side's own interface

- **WHEN** the agent asks with a dialog this transport does not carry
- **THEN** the chat says that this question cannot be answered from the chat and names what the reader can do instead
- **AND** the agent is not left waiting on this bridge for it

### Requirement: Dialog wording and keys belong to the interface

The words a reader reads on a dialog, and the shape of its controls, SHALL be composed by the interface adapter; the centre SHALL carry the question and the answer, not the wording; the agent adapter SHALL carry the harness's protocol detail and not the reader's sentences.

#### Scenario: a long option does not outgrow its control

- **WHEN** an option name is too long for the control the transport allows
- **THEN** the interface adapter addresses the control by an index rather than by the option's own text
- **AND** the full option name is shown where it is read, not cut to fit

#### Scenario: an option name is a harness detail

- **WHEN** a harness sends an internal identifier as an option
- **THEN** the reader is shown the words the interface carries for it, or the identifier unchanged with a stated reason
- **AND** the identifier the agent receives back is the one it sent