# Spec Delta

## MODIFIED Requirements

### Requirement: Render tool actions with a summary

The system SHALL deliver each tool action as a `details` block whose summary names the tool and says
how the call stands - still running, or how it ended and how long it took - and whose nested content
carries the call itself: every argument the call carried, each named, in one stable order, and the
result the tool returned. No argument is dropped, reworded or cut short to fit a line.

#### Scenario: Tool action shows a one-line summary

- **WHEN** the agent runs a tool and the tool-action level is summary or full
- **THEN** the system delivers a `details` block whose one-line summary names the tool and says how
  the call stands, and whose nested content carries the call: each argument the call carried with the
  value the call gave it, and once the call closed, what the tool returned

#### Scenario: Tool action without a summary

- **WHEN** the agent runs a tool that gives the interface nothing to summarise
- **THEN** the system still adds a valid `details` block, its summary naming the tool and saying how
  the call stands, and its nested content carrying the arguments the call did carry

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

#### Scenario: A call still running says it is running

- **WHEN** the tool call has opened and has not finished
- **THEN** the summary says the call is running and the block carries its arguments and no result

#### Scenario: A finished call says how it ended

- **WHEN** a tool call has finished and the tool-action level is full
- **THEN** the summary says whether it made it and how long it ran, and the nested content carries
  what the tool returned as it was returned

#### Scenario: A tool call without arguments

- **WHEN** the agent runs a tool that takes no arguments
- **THEN** the block still names the tool and carries what came back, with no empty argument list

## REMOVED Requirements

### Requirement: Stream tool actions as silent messages

**Reason for removing.** The delivery model this requirement described is what this change retires:
each tool action arriving as its own separate silent message, and an action that did not fit one
message being split across two of them. The call is now one block that opens in the draft while the
call runs, and a block whose text does not fit states what it left out rather than spilling into
another message.

**Migration.** The per-chat detail levels and their meaning carry over unchanged into "Stream one tool
call as one block", which also carries the off, summary and full scenarios in the same words. What no
longer holds is the separate message per action and the split of an over-long action; the reader who
was reading two messages of one action now reads one block carrying the part that fits, the size the
whole text runs to, and where the whole text is kept.

## ADDED Requirements

### Requirement: Stream one tool call as one block

The system SHALL carry each tool call of a run in one block of its own, gated by the per-chat
tool-action detail level (off, summary, or full) and collapsed by default. That block arrives when the
call opens, while the call is still going, and the finished rendering takes the place the open line
held. Where the text of a tool block does not fit what carries it, the block states how much it left
out and where the whole text can be read.

#### Scenario: Tool actions are suppressed

- **WHEN** the tool-action detail level is off and the agent performs tool actions
- **THEN** the system delivers no tool-action blocks

#### Scenario: Tool actions are summarized

- **WHEN** the tool-action detail level is summary and the agent performs tool actions
- **THEN** the system describes the current tool action in its own one line, naming no result

#### Scenario: Tool actions are detailed

- **WHEN** the tool-action detail level is full and the agent performs tool actions
- **THEN** the system delivers one block for each tool call, beginning when that call opens

#### Scenario: An over-length tool block says what it left out

- **WHEN** the text of a tool block does not fit the message that carries it
- **THEN** the system delivers the part that fits
- **AND** the delivered block states how much was left out and where the whole text can be read

#### Scenario: Nothing is left out without saying so

- **WHEN** any part of a tool call's arguments or result is not delivered
- **THEN** the delivered block states that fact and its measured size
