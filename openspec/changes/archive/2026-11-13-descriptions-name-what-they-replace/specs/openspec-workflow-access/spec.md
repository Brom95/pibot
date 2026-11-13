# openspec-workflow-access — delta

## MODIFIED Requirements

### Requirement: The wrapper works wherever OpenSpec lives

The system SHALL take the repository as an argument and answer for that repository, so that the same tool serves
projects other than the one it was written in, and SHALL say plainly when the given directory holds no OpenSpec root.
The command the answer is built from SHALL run in the repository the call named, so that one answer never carries
counts from one project and words from another. That argument is not named `path`, which other tools of this
machine use for a file.

#### Scenario: A different repository

- **WHEN** the call names another repository that uses OpenSpec
- **THEN** the counts and statuses come from that repository

#### Scenario: No OpenSpec root

- **WHEN** the named directory has no OpenSpec root
- **THEN** the answer says that, and creates nothing

#### Scenario: The command runs where the call pointed

- **WHEN** the call names a repository that is not the one this process works in
- **THEN** the command producing the answer runs in the named repository, and the answer carries neither the process's
  own directory nor its change names

#### Scenario: The name of the repository argument is the machine's own

- **WHEN** the agent looks for the argument that names a repository
- **THEN** it is not called `path`, and no argument of these tools reads as a file

## ADDED Requirements

### Requirement: A tool description names the call it replaces

Each tool this project adds to an agent session SHALL say in its own description which call, or which shell
command, the tool stands in for. The sentence SHALL name what the agent would otherwise reach for, so that the
agent learns the door before it wastes a call on the other side of it.

#### Scenario: A wrapper over a command-line program

- **WHEN** the agent reads the description of a tool that answers what a command-line program would answer
- **THEN** the description names that program and the questions it answers, in words, before any refusal would be
  needed

#### Scenario: The reader's question tool

- **WHEN** the agent reads the description of the tool that asks the reader
- **THEN** the description names the calling form it replaces, and says in words what an answer written as text
  fails to do

#### Scenario: The pointer is read before the wasted call

- **WHEN** a session asks a question these tools answer, and its log is read afterwards
- **THEN** the log holds no shell run of the replaced command for that question

### Requirement: A wrong argument is answered with the arguments that action takes

When a call reaches these tools with an argument the chosen action does not use, or without one it requires, the
answer SHALL name the arguments that this action takes, in the answer the agent reads, and SHALL NOT answer by
describing the whole tool again.

#### Scenario: An action asked without its change

- **WHEN** the agent asks a per-change action and gives no change name
- **THEN** the answer names that action's own arguments and runs nothing

#### Scenario: An argument meant for another action

- **WHEN** the agent passes an argument the chosen action does not read
- **THEN** the answer says which arguments this action reads, and no command runs

### Requirement: A tool name says what the tool is about

The tools that report on, or plan the update of, the OpenSpec installation SHALL be named for that installation, so
that a name cannot be read as a statement about the tool itself.

#### Scenario: The agent chooses between reading state and planning an update

- **WHEN** the agent looks at the names of the two tools that speak about the OpenSpec install
- **THEN** each name carries the installation as its subject, and neither reads as the state or the update of the
  tool being called

#### Scenario: Nothing points at the old names

- **WHEN** the rules, the skills and the specs of this project are searched for the names the two tools carried
  before
- **THEN** the search returns nothing
