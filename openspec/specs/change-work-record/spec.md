# change-work-record Specification

## Purpose
Keeps, beside a change's checklist, one record of that change's work: which task is next, what is attached to
it, what blocks it, and whether the change is being worked at all - so a session picks the work up cold.

## Requirements

### Requirement: A change keeps one work record beside its checklist

The system SHALL keep, in the change's own directory, one record of that change's work: the goal state of the
change with the reason it was set and the session that holds the change, and for each task row what is attached
to it. The record is written by this machine's tools; a change with no record keeps its checklist's meaning
unchanged, and asking a question never creates the record.

#### Scenario: A row carries the files it touches

- **WHEN** context is attached to a row naming the files it touches and the trap it holds
- **THEN** the record holds both beside that row's number, and the next-task answer repeats them

#### Scenario: A record entry that names no row of the checklist is reported

- **WHEN** the record carries an entry for a row number the checklist does not hold
- **THEN** the answer names that entry as stale and leaves both files as they are, removing nothing

#### Scenario: A read creates nothing

- **WHEN** a question is asked about a change that has no work record
- **THEN** the answer says the change has no record, and no file is written

### Requirement: One call hands the next task with what is attached to it

The system SHALL answer in one call which row of a change is next to work: its number and title, its Verify line
in full, everything attached to it, and the counts of closed, open and total rows with their share counted from
the checklist. The answer names the change it is about.

#### Scenario: Next in the checklist's own order

- **WHEN** rows 3.1 and 4.2 are open and 3.1 comes first in the file
- **THEN** the next task named is 3.1

#### Scenario: The whole criterion travels

- **WHEN** a row's Verify line is written over a label line and lines indented deeper below it
- **THEN** the answer carries every line of it, and stops nowhere short of the sentence's end

#### Scenario: A row with nothing attached still travels

- **WHEN** the next row has no context attached to it
- **THEN** the answer says the row carries no attached context and still carries its Verify line whole

#### Scenario: The share is the number the file holds

- **WHEN** an answer quotes a share of rows closed
- **THEN** that share is the closed rows over the total the checklist holds at that moment

### Requirement: A blocked row is named, not silently skipped

The system SHALL let a row be declared blocked with a reason and the hands it is in, and SHALL NOT offer a
blocked row as the next task while it stays blocked. An answer about a change names how many of its rows are
blocked and quotes the reason of each.

#### Scenario: A blocked row is not the next task

- **WHEN** the first open row of a change is blocked and a later row is open
- **THEN** the next task names the later row, and the answer quotes the blocked row's reason with the hands it names

#### Scenario: Everything left is blocked

- **WHEN** every open row of a change is blocked
- **THEN** the answer says no row of the change is actionable and names whose hands each row is in

#### Scenario: A lifted block offers the row again

- **WHEN** the block on a row is cleared
- **THEN** that row is offered as the next task again

### Requirement: The goal of a change is one state the tools own

The system SHALL hold a change's work goal as one of three states - active, blocked, or paused - each with the
reason it was set, and at most one change of a project may hold an active goal at a time. Setting a second
change's goal active while another change holds one is refused, naming both. The holder written with an active
goal SHALL be the session this machine's tool is running in, read from the name the harness gives its own
session. A call SHALL NOT refuse an active goal because no such name is to be had: the goal is written, and the
answer says in words that the change is held by an unnamed session until a call names one.

#### Scenario: One open change names itself

- **WHEN** a project holds exactly one open change
- **THEN** the work answers name that change without being asked which

#### Scenario: Two open changes are not guessed between

- **WHEN** a project holds two open changes and neither holds an active goal
- **THEN** the answer names both and spells out the call that picks one

#### Scenario: The holder of a change is recorded

- **WHEN** a session takes a change to work on
- **THEN** the record names that session as the holder, and another chat reading the same project is told who holds it

#### Scenario: A pause says why and since when

- **WHEN** a change's goal is set to paused with a reason
- **THEN** the answer carries that reason and the moment it was set

#### Scenario: A restarted process takes the change up again

- **WHEN** a process that was given no session name asks for this change's goal to be active, and no other change
  of the project holds an active goal
- **THEN** the record holds the goal as active, and the answer says in words that the holder is an unnamed session
  until a call names one

#### Scenario: The session the harness names is the holder

- **WHEN** the harness names the session the tool is running in
- **THEN** that id is written as the holder of the active goal, whether or not the session id also sits in the
  environment of any subprocess the tool starts

### Requirement: A preflight says whether the change can be carried to its close

The system SHALL answer, before work on a change begins, whether that change is workable to its last row: its
artifacts present, the change valid in the CLI's strict words, every open row carrying a Verify line, every open
row carrying attached context or saying that it has none, and no open row waiting on another open row of the same
change.

#### Scenario: A row nobody can close

- **WHEN** an open row of the change carries no Verify line
- **THEN** the preflight names that row and says that a row without a criterion cannot be closed by anybody

#### Scenario: A row waits on a row still open

- **WHEN** the text of a row names another row of the same change that is still open
- **THEN** the preflight names both rows and calls that the checklist carries a dependency it should not carry

#### Scenario: The change does not validate

- **WHEN** the CLI refuses the change under its strict check
- **THEN** the preflight quotes the CLI's own reason rather than a sentence of its own

#### Scenario: A workable change answers ready

- **WHEN** every part of the preflight holds
- **THEN** the answer says the change is ready and carries its counts and the row that is next

### Requirement: Attaching context refuses a row that is not there

A call that attaches context to a row, declares a row blocked or lifts a block SHALL name the change and the row,
and SHALL refuse a row the checklist does not hold by offering the row numbers it does hold. No such call writes
to the checklist.

#### Scenario: A row number that is not in the checklist

- **WHEN** context is attached to row 9.9 of a change whose highest row is 4.2
- **THEN** the call refuses, names 9.9, and lists the nearest row numbers the checklist holds

#### Scenario: The checklist is untouched by a context write

- **WHEN** any of these writes runs
- **THEN** the bytes of the checklist are unchanged and only the record moved

### Requirement: Advancing the work carries the goal back to active

When a call closes a row of a change or lifts a block on one of its rows, and that change's goal is paused or
blocked, the system SHALL set the goal active with the reason naming the call that returned it, and SHALL say in
its answer that it did so. The system SHALL NOT return the goal while the change still holds open rows declared
blocked, and SHALL name those rows in the answer instead.

#### Scenario: A closed row resumes a paused change

- **WHEN** a row of a change whose goal is paused is closed with its evidence
- **THEN** the goal is active, its reason names the row that closed, and the answer carries the sentence saying the
  goal was returned

#### Scenario: A blocked row holds the goal down

- **WHEN** a row is closed on a change that still holds another row declared blocked
- **THEN** the goal keeps the state it had and the answer names the row that is blocked and whose hands it is in

### Requirement: A change whose rows are being closed holds a goal

When a call closes a row of a change whose record holds no goal, the system SHALL record the goal as active with
the session that closed the row as its holder, so that a change being worked is never left saying nothing about
whether it is being worked.

#### Scenario: The first closed row of a change speaks for it

- **WHEN** a row of a change whose record holds no goal is closed
- **THEN** the record gains a goal whose state is active and whose holder is the session that closed the row
