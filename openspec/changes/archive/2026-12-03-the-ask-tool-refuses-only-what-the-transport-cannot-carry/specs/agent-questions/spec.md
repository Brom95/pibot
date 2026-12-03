# agent-questions

## MODIFIED Requirements

### Requirement: The tool enforces the transport limits and leaves the asking style to prose

The ask tool SHALL refuse what this transport cannot render - an empty question, an option list shorter than
two, an option without its description, a field over the bound its controls and its wording need - and SHALL
NOT refuse the length of a question text by a bound of its own, because the chat draws a question of any
length it can hold whole. It SHALL NOT try to enforce by code the rules a reader reads as prose, which stay
in the asking skill.

#### Scenario: A question arrives that the transport cannot carry

- **WHEN** the agent calls the tool with a single option or with an option that has no description
- **THEN** the call is refused with the reason named, and no message reaches the reader

#### Scenario: A question text carries no bound of the tool's own

- **WHEN** an agent asks one question of fifteen hundred characters carried by four options
- **THEN** the call is not refused, and the reader is asked that question

#### Scenario: A style rule is broken

- **WHEN** an agent asks two questions in one call, or numbers its own options
- **THEN** the tool does not decide the matter, and the reading of the question stays with the asking skill
  and the reader judgement

## ADDED Requirements

### Requirement: A question reaches the reader with the lines it was written with

The ask tool SHALL carry the question, its preview and the answer the reader typed with the line breaks they
were written with, so a question of several paragraphs is read as several lines, a preview written as
markdown is read as blocks, and the words the reader typed come back as he typed them. A control label is
one line, and a label written across lines reaches the reader on one line.

#### Scenario: A question is written in several lines

- **WHEN** an agent asks a question whose text carries line breaks
- **THEN** the message the reader is shown keeps those line breaks, and every option still begins on its own
  numbered line

#### Scenario: A preview is written as markdown

- **WHEN** a question carries a preview of several blocks
- **THEN** the preview reaches the reader with its block breaks kept

#### Scenario: The reader answers in several lines

- **WHEN** the reader types an answer of more than one line
- **THEN** the words the run receives keep the line breaks he typed, and the answer is still the one act of
  his own it is today

### Requirement: The answer says the shape it arrives in

The ask tool SHALL carry the reader's answer in the text it returns - one line per question, in the order the
questions were asked, naming the label the reader tapped, the words he typed, or why no answer came - and SHALL
state that shape in the text an agent reads before it calls. No field of the returned value carries the answer.

#### Scenario: A run reads the answer where the tool says it travels

- **WHEN** a run asks a question and reads the value the call hands back
- **THEN** the text carries the line naming his tap or his words, and that line reads as the tool's own text
  promised it

#### Scenario: No answer came

- **WHEN** the wait runs out or the interface closes before the reader answers
- **THEN** the text carries the line naming why nothing came, and the asking side is not left holding a value
  that says nothing
