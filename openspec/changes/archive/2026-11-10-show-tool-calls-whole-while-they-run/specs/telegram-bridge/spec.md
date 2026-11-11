# Spec Delta

## MODIFIED Requirements

### Requirement: Render tool actions with a summary

The system SHALL deliver each tool action as a `details` block whose summary names the tool and says
how the call stands - still running, or how it ended and how long it took - and whose nested content
carries the call itself: every argument the call carried, each named, in one stable order, and the
result the tool returned. No argument is dropped, reworded or cut short to fit a line.

#### Scenario: Tool action shows a one-line summary

- **WHEN** the agent runs a tool and the tool-action level is summary or full
- **THEN** the system delivers a `details` block whose summary line names the tool and carries the icon
  of how the call stands - and the time the agent measured, once it measured one - and whose nested
  content carries the arguments the call was made with
- **AND** once the call has closed, the same block carries what the tool returned

#### Scenario: Tool action without a summary

- **WHEN** the agent runs a tool that leaves the bridge nothing to say about how it ended
- **THEN** the system still adds a valid `details` block with the tool name as its summary, carrying the
  icon of a call that was made and no time

#### Scenario: Every argument of the call is shown

- **WHEN** the agent runs a tool with several arguments and the tool-action level is full
- **THEN** the delivered block names the tool and carries each of those arguments with the value the
  call gave it

#### Scenario: The same call is shown in the same order

- **WHEN** one tool call is shown twice during a run, once open and once finished
- **THEN** its arguments appear in the same order both times, so the reader is not shown what reads as
  a different call

#### Scenario: A program the agent wrote is shown as the program

- **WHEN** the agent calls a tool whose argument is a program it wrote, such as a script
- **THEN** the block carries that program and not a list of the tools the program mentions

#### Scenario: A call still running carries the icon of a running call

- **WHEN** the tool call has opened and has not finished
- **THEN** the summary carries the icon of a call that is going, and the block carries its arguments and
  no result

#### Scenario: A finished call carries the icon of how it ended and the time it ran

- **WHEN** a tool call has finished and the tool-action level is full
- **THEN** the summary carries the icon of how it ended together with the time the agent measured, and
  the nested content carries what the tool returned as it was returned

#### Scenario: No word spells out the state a line already shows

- **WHEN** the line of a tool call is shown, in either of its states
- **THEN** it carries no word naming that state: the icon carries it, and the measured time rides with
  the icon once the call reported

#### Scenario: A tool call without arguments

- **WHEN** the agent runs a tool that takes no arguments
- **THEN** the block still names the tool and carries what came back, with no empty argument list

#### Scenario: The state is set apart from the tool's name

- **WHEN** the line of a tool call is shown, open or finished
- **THEN** the tool's name comes first and the state the call is in follows it in brackets, so the line
  cannot be read as one phrase

#### Scenario: The call's own text reaches the reader as it was said

- **WHEN** a call's arguments or result carry characters this interface escapes in prose - an underscore,
  a bracket, a dot after a digit, a backslash, or a program with line breaks of its own
- **THEN** the block shows those characters unchanged and adds no escaping of its own

#### Scenario: A part of a nested argument is named, not encoded

- **WHEN** a call carries an argument that is a list or an object rather than a piece of text
- **THEN** each part of it is shown on a line naming that part, and a value with line breaks of its own
  begins on the line under its name
- **AND** a part that holds nothing says it is empty rather than disappearing

### Requirement: Stream tool actions as silent messages

The system SHALL stream agent tool actions during a turn, gated by the per-chat tool-action detail
level (off, summary, or full), each rendered as a collapsible `details` block that stays collapsed by
default. At the full level one call occupies one block, which arrives when the call opens and is
replaced by the finished rendering when the call closes. Text of a tool block that does not fit the
message is cut, and the cut says how much was left out and where the whole text can be read.

#### Scenario: Tool actions are suppressed

- **WHEN** the tool-action detail level is off and the agent performs tool actions
- **THEN** the system delivers no tool-action messages

#### Scenario: Tool actions are summarized

- **WHEN** the tool-action detail level is summary and the agent performs tool actions
- **THEN** the system delivers a single updating status describing the current tool action

#### Scenario: Tool actions are detailed

- **WHEN** the tool-action detail level is full and the agent performs tool actions
- **THEN** the system delivers one block for each tool call, beginning when that call opens

#### Scenario: Over-length tool action is split

- **WHEN** a tool-action message does not fit in one message
- **THEN** the system splits it into multiple messages without truncating the content

#### Scenario: An over-length tool block says what it left out

- **WHEN** the text of a tool block runs past what this presentation can carry
- **THEN** the system delivers the part that fits
- **AND** the delivered block states how much was left out and where the whole text can be read

#### Scenario: Nothing is left out without saying so

- **WHEN** any part of a tool call's arguments or result is not delivered
- **THEN** the delivered block states that fact and its measured size
