# agent-questions Specification

## Purpose
This capability is the question an agent asks the reader and the answer he gives it: the asking tool's own
shape - what a questionnaire must carry, which fields it measures before anyone is asked, and what it refuses
because this transport cannot render it - together with how the question reaches the chat as controls, how his
tap or his typed words travel back, and which wording rules stay prose for the asking skill to hold.

## Requirements

### Requirement: The question the agent asks is carried by the wrapper own ask tool

The ask tool that reaches the reader SHALL be a file this repository carries and can read in one screen, and
it SHALL hold no state of its own: the question and its options go to the harness dialog, and the answer the
reader chose comes back as the tool result. The wrapper SHALL NOT depend on a package it does not own for
the question surface a reader drives this project with.

#### Scenario: The agent asks with the wrapper own tool

- **WHEN** an agent working through this bridge asks the reader a question with 2 to 4 options
- **THEN** the reader gets one message with one control per option, the run waits, and the run resumes with
  the option the reader chose

#### Scenario: The harness gives no dialog to the tool

- **WHEN** the tool is called where the harness has no user interface to ask through
- **THEN** the tool says the dialog is unavailable and asks nothing, rather than opening another channel to
  the reader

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

### Requirement: A waiting question is known from the harness, not inferred

The daemon SHALL take the waiting state of a run from the harness events that fire around a blocking
question, SHALL keep the state open while a nested question is asked inside it, and SHALL clear it when the
harness says the prompt ended.

#### Scenario: A question opens while the run is going

- **WHEN** the harness reports a question prompt starting for a run in flight
- **THEN** the chat is marked as waiting for the reader, with the question title shown where the running
  state is shown

#### Scenario: The reader answers or refuses

- **WHEN** the harness reports the prompt ended, by an answer or by a refusal
- **THEN** the waiting state clears and the run either resumes or ends as the harness decides

### Requirement: The asking skill names the calling form the session can take

The skill that carries the asking rules of this project SHALL state which calling form a run uses to ask, and
SHALL say that a run without direct tool calls asks through the form its harness does execute. A question that
is written as prose instead of called reaches no dialog and no reader-side control, so the skill SHALL NOT
leave the calling form to be guessed from the run's own habits.

#### Scenario: A codemode-only run asks the Master

- **WHEN** an agent works in a run whose harness gives it no direct tool calls and asks the Master a question
- **THEN** the skill it reads names the script-callable form as the one that reaches the bridge, and the agent
  does not write the call into its answer text

#### Scenario: A run with direct calls asks the same question

- **WHEN** an agent works in a run that is given the question tool directly and asks the Master
- **THEN** the skill names that direct call as the form to use, and the same dialog reaches the reader

### Requirement: The kernel facade entity is what the adapter meets first
The agent adapter SHALL recognise an agent question from the facade entity the kernel defines for extension UI:
one request record with a unique identifier and a method name. The dialog methods of that facade are carried as
a question. A fire-and-forget record of that facade MUST NOT be answered as a question.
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

### Requirement: An option of a question is stated as the object it is

The asking skill of this project and the tool that asks the reader a question SHALL both state one option as it is
typed: an object carrying a label and a description. A harness refuses an option written as a bare string or with a
mis-named field before any dialog opens, and this project composes neither refusal.

#### Scenario: A run writes an option as a bare string

- **WHEN** a run composes its first question from the text the skill or the question tool states
- **THEN** the option it writes is an object carrying a label and a description, and no call of that question is refused
  for the shape of an option

#### Scenario: The two statements disagree

- **WHEN** the skill and the question tool name different shapes for an option
- **THEN** the test that reads both texts fails naming which one drifted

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
