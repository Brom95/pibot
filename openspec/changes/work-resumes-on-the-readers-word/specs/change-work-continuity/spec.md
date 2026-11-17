# change-work-continuity delta

## ADDED Requirements

### Requirement: A reader's message resumes work that stopped short

The system SHALL begin a run carrying the row that is next with its Verify line and what is attached to it whenever
a reader's message arrives in a conversation whose project holds a change with an active goal and open rows and
whose work stopped short - whatever ended the run before it, that run's own boundary or the death of its process.
A conversation whose change holds no open row gets no such carry, and a run the reader stopped is not begun again.

#### Scenario: A message arrives after the death of a run's process

- **WHEN** the process of a run dies while the change it works in still holds open rows, and the reader then writes
  to the conversation
- **THEN** that run carries the next row's number, its Verify line and the files and notes attached to it, and the
  session is not left to ask for them

#### Scenario: Nothing open carries nothing

- **WHEN** a reader's message arrives while every row of the change is closed
- **THEN** the run carries the reader's message alone, and no row is offered

#### Scenario: An answer to a question resumes the row it waited on

- **WHEN** the reader answers a question the work was waiting on and the answer arrives as his message
- **THEN** the run that carries his answer also carries the next row and its context

### Requirement: The reader's word clears a block the agent named

The system SHALL return to `active` a goal the agent set to `blocked` or `paused`, when the reader next speaks to
the conversation that holds the work: the answer of that moment SHALL quote the reason the agent wrote, and the row
that was waiting SHALL be offered again with what is attached to it. A goal state the reader set himself, and a row
whose block names his hands, SHALL NOT be cleared by his words; the answer names whose hands each of them is in.

#### Scenario: A block the agent judged ends at his word

- **WHEN** the agent has set the change's goal to blocked with its own reason, and the reader writes to the
  conversation
- **THEN** the goal is active again, the reason the agent wrote is quoted in the answer, and the row the goal was
  waiting on is offered with its context

#### Scenario: A pause the reader chose survives his next message

- **WHEN** the reader set the goal to paused himself, and later writes anything to the conversation
- **THEN** the goal stays paused, and the answer says the pause is his own setting

#### Scenario: A block in the reader's hands is named, not cleared

- **WHEN** an open row is declared blocked with the reader's hands named
- **THEN** his next message leaves that row blocked, and the answer names his hands as the reason it waits

### Requirement: A goal state names the hand that set it

The record beside a change's checklist SHALL carry, for its goal state, the hand that set that state and the moment
it was set, and every answer that reports a blocked or paused goal SHALL quote both. Clearing a state leaves the
trail of what was cleared in the record.

#### Scenario: A blocked goal says who blocked it

- **WHEN** a change's goal is reported as blocked
- **THEN** the answer names the hand that set it and the moment it was set, and the reason stands beside them

#### Scenario: A cleared state leaves its trail

- **WHEN** a goal the agent set is returned to active
- **THEN** the record still holds the state that was cleared, its reason, its setter and its moment

### Requirement: A run is met with the goal it works under

The system SHALL meet every run that begins in a project holding an active goal with that goal, the open row the
work stands on, and the age of the goal, and it SHALL do so on each such run of the session rather than on its
first alone. A run whose change holds no open rows, or whose goal is paused, or blocked with the reader's hands
named, is met with nothing.

#### Scenario: A later run of one session is met too

- **WHEN** a session's second run begins in a project whose record holds an active goal and the change holds open rows
- **THEN** that run is handed the goal, the number of the open row with its attached files and notes, and the age of the goal in hours

#### Scenario: A goal at rest is not repeated

- **WHEN** the goal is paused, or blocked with the reader's hands named, or every row of the change is closed
- **THEN** the run is met with no reminder at all, and the answer that would have carried it says why there is none

#### Scenario: The meeting is provable after the fact

- **WHEN** a run is met with the reminder
- **THEN** the journal carries one line naming the run met, the change and the row, so a later reading can count which runs were met and which were not

### Requirement: The age of a goal and its way out are said where the work is reported

The status line of a change and the reminder that meets a run SHALL name how long the active goal has stood, the
open row it stands on, and the closed share of the checklist, and SHALL offer the two controls that rest the work
and resume it. Age, row and share are read from the record beside the checklist and from the checklist itself,
never estimated.

#### Scenario: A standing goal shows its age

- **WHEN** the reader asks the status of a change whose goal was set two hours earlier and whose checklist holds open rows
- **THEN** the line names the two hours, the number of the open row, and the closed share of the checklist

#### Scenario: The way out is in the same line

- **WHEN** the status line or the reminder speaks of an active goal
- **THEN** it quotes the call that pauses the work and the call that resumes it, so an active goal is never read as a door with no handle

## MODIFIED Requirements

### Requirement: The ends of the pushing are named, not counted

The system SHALL NOT end this pushing after any number of turns: the only ends are the ones it names - every row of
the change closed, the change's goal set to blocked or paused by the reader, no open row left that is actionable,
the reader stopping the run, and a question the reader has not answered. A goal the agent set to blocked or paused
is an end only until the reader next speaks to the conversation that holds the work, and the answer that clears it
quotes the reason the agent wrote.

#### Scenario: A turn that closed nothing is followed by another

- **WHEN** a pushed turn ends and no row was closed since the push before it
- **THEN** the next task is offered again, with the same counts, and no counter has ended the pushing

#### Scenario: A declared blocker ends it

- **WHEN** the agent sets the change's goal to blocked with a reason while working
- **THEN** the next boundary begins no turn, and the reason is what the reader and the next session read, until the
  reader speaks to that conversation again

#### Scenario: The reader's word ends an agent's block

- **WHEN** the reader writes to a conversation whose change holds an agent-set blocked goal and open rows
- **THEN** the goal is active again with its earlier reason quoted, and the pushing speaks at its next boundary as
  if the block had been lifted

#### Scenario: No actionable row is an end

- **WHEN** every open row of the change is declared blocked
- **THEN** the pushing ends and the answer says which hands each row is in
