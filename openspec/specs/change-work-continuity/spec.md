# change-work-continuity Specification

## Purpose
Keeps a run at the change it holds until that change closes or the agent names what blocks it, and hands a fresh
context window the state of the work instead of leaving it to rediscover the work cold.

## Requirements

### Requirement: A run that stops short is handed the next task

The system SHALL, at the boundary where a run would finish, ask for one more turn whenever the project the run
works in holds an open change with open rows and that change's goal is not set to `blocked` or `paused`, and the message of that turn
carries the row that is next with its Verify line and what is attached to it.

#### Scenario: Open rows and a run that ended

- **WHEN** a run finishes while the change it works in still holds open rows
- **THEN** one further turn begins, and its message names the next row's number, its Verify line and the files attached to it

#### Scenario: A change with nothing open pushes nothing

- **WHEN** a run finishes with every row of the change closed
- **THEN** no further turn begins, and the final message is the run's own

#### Scenario: An aborted run is not restarted

- **WHEN** the reader stops a run while rows are still open
- **THEN** no further turn begins, and nothing re-opens the run the reader stopped

### Requirement: The ends of the pushing are named, not counted

The system SHALL NOT end this pushing after any number of turns: the only ends are the ones it names - every row
of the change closed, the change's goal set to blocked or paused, no open row left that is actionable, the reader
stopping the run, and a question the reader has not answered.

#### Scenario: A turn that closed nothing is followed by another

- **WHEN** a pushed turn ends and no row was closed since the push before it
- **THEN** the next task is offered again, with the same counts, and no counter has ended the pushing

#### Scenario: A declared blocker ends it

- **WHEN** the agent sets the change's goal to blocked with a reason while working
- **THEN** the next boundary begins no turn, and the reason is what the reader and the next session read

#### Scenario: No actionable row is an end

- **WHEN** every open row of the change is declared blocked
- **THEN** the pushing ends and the answer says which hands each row is in

### Requirement: A question the reader has not answered comes before the pushing

The system SHALL NOT push while an answer the reader owes is open: a question put to the reader that has not been
answered holds the pushing back until the answer arrives.

#### Scenario: A parked question holds the pushing

- **WHEN** a run ends its tool calls while a question to the reader is still open
- **THEN** no pushed turn begins and no entry is added for one

#### Scenario: The pushing returns after the answer

- **WHEN** the reader answers and the run comes to its boundary with rows still open
- **THEN** the next task is offered as it would have been

### Requirement: The figures of the work are read where they live

The system SHALL answer the counts of a change's rows from the change's own checklist at the moment the question
is asked, so that the figures an agent's tool answers and the figures the reader's interface shows are the same
numbers from the same file.

#### Scenario: A row closed between two answers

- **WHEN** a row is closed between a tool answer and a reader's status question
- **THEN** the second answer carries the new count, and no answer quotes a number remembered from the first

#### Scenario: Reader and agent read one figure

- **WHEN** the reader's status line shows a share and an agent's next-task answer quotes a share for the same change at the same moment
- **THEN** both carry the same closed and total numbers

### Requirement: A first run hears the state of the work, open or quiet

The system SHALL give the first run of a session in a project holding an open change a briefing it did not ask for:
the change the work stands on, its closed, open and total row counts with their share, the goal state and the row
that is next. In a project whose OpenSpec root holds no open work, that briefing SHALL name the quiet state instead
of adding nothing. A project with no OpenSpec root gets no briefing, and a session is briefed once.

#### Scenario: A new session in a project with work open

- **WHEN** a session begins its first run in a project whose change holds open rows
- **THEN** that run carries the briefing, and the session asks no question to learn what it says

#### Scenario: A project whose changes are all archived hears the quiet state

- **WHEN** a session begins its first run in a project whose OpenSpec root holds no active change and whose archive
  holds at least one change
- **THEN** that run carries a briefing that says no change is open, names the most recent archived change with its
  closed, open and total counts, and names the doors that answer the questions about specs, changes and rows

#### Scenario: An active change with every row closed still briefs

- **WHEN** a session begins its first run in a project whose only active change holds no open rows
- **THEN** that run carries a briefing that says so, with the counts that say it, and no row is invented as next

#### Scenario: The quiet briefing is small and names where to ask

- **WHEN** the quiet briefing is read
- **THEN** it stays inside the bound the open briefing keeps, and it names the doors by the calls the session would
  make at them

#### Scenario: A project with no planning at all briefs nothing

- **WHEN** a session begins its first run in a directory with no OpenSpec root
- **THEN** no briefing of either kind is added to its first run

#### Scenario: The briefing is one run per session

- **WHEN** a second and later runs of the same session come to their boundaries
- **THEN** no further briefing of that kind is added, and the pushing still answers to the state as it is then
