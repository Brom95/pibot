## MODIFIED Requirements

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

## ADDED Requirements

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
