## ADDED Requirements

### Requirement: An open question reaches the reader, or its report is carried again

A question the centre opens SHALL reach the reader's chat as its controls, or — when the report that carries it
is lost on the way — SHALL be carried again until it is drawn. The reader SHALL NOT be left waiting on a
question he cannot see, and the run SHALL NOT wait on an answer to a question the reader was never shown.

A report the bridge has already drawn SHALL NOT be drawn twice: a carried report for a question already in the
chat is recognised and ignored before any stream is closed for it, so a re-carry never stacks a second card and
never re-delivers the run content that preceded the first card.

A loss on the output bus SHALL be written to the journal, so a question dropped on the way is visible in the
journal instead of silent.

#### Scenario: A question's report is delivered

- **WHEN** the centre opens a question and its report reaches the bridge
- **THEN** the reader is asked that question in the chat, with one control per option, and the run waits on his answer

#### Scenario: A question's report is lost and carried again

- **WHEN** the centre opens a question and its first report is dropped before it reaches the bridge
- **THEN** the question is carried again and drawn, and the reader is asked it

#### Scenario: A carried report for a question already drawn

- **WHEN** a question the bridge has already drawn is carried to the chat again
- **THEN** the bridge does not draw it a second time and does not close the stream or re-deliver run content for it

#### Scenario: The bus drops an event because a subscriber is full

- **WHEN** the output bus throws away an event because a subscriber's buffer is full
- **THEN** the loss is written to the journal, naming what was lost
