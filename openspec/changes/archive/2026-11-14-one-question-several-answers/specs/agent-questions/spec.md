# Spec delta: agent-questions

## ADDED Requirements

### Requirement: A question that allows several answers is one question

The ask tool SHALL ask a question that allows several answers once: as one prompt carrying one control per
option, a done control, and the typed row the tool already offers. The tool SHALL keep the reader's marks
between taps, and it SHALL end the question only when the reader gives the done control, types an answer, or
refuses it. A single-answer question keeps the behaviour it has today.

#### Scenario: two options are chosen

- **WHEN** the reader taps two options and then the done control
- **THEN** the agent receives one answer naming both options, in the order the tool gave them
- **AND** the agent receives it as the answer to one question, not as answers to two

#### Scenario: a tap on an option that is already marked

- **WHEN** the reader taps an option that carries his mark
- **THEN** the mark is removed and the question stays open
- **AND** no answer reaches the agent from that tap

#### Scenario: the done control is tapped with nothing chosen

- **WHEN** the reader taps the done control while no option carries a mark
- **THEN** the question stays open and the chat says that nothing is chosen yet
- **AND** the reader can still choose an option, type an answer, or refuse

#### Scenario: the typed row answers a question that allows several answers

- **WHEN** the reader types an answer instead of using the controls
- **THEN** the typed text is the answer, and it ends the question
- **AND** the marks he had left on the options are not added to it

#### Scenario: the reader refuses

- **WHEN** the reader refuses a question that allows several answers
- **THEN** the agent receives a refusal with the reason the transport gave, not a partial list of marks
- **AND** the question's controls are taken away as they are for any refused question

#### Scenario: a question that allows one answer is untouched

- **WHEN** the reader is asked a question that allows one answer
- **THEN** one tap is still the answer, and the message is rewritten to name the accepted choice
