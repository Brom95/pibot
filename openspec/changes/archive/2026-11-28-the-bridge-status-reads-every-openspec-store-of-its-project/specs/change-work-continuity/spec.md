## MODIFIED Requirements

### Requirement: The figures of the work are read where they live

The system SHALL answer the counts of a change's rows from the change's own checklist at the moment the question
is asked, so that the figures an agent's tool answers and the figures the reader's interface shows are the same
numbers from the same file. Where a project directory holds its OpenSpec roots in the directories under it, the
reading covers every one of them and names which store a change stands in.

#### Scenario: A row closed between two answers

- **WHEN** a row is closed between a tool answer and a reader's status question
- **THEN** the second answer carries the new count, and no answer quotes a number remembered from the first

#### Scenario: Reader and agent read one figure

- **WHEN** the reader's status line shows a share and an agent's next-task answer quotes a share for the same change at the same moment
- **THEN** both carry the same closed and total numbers

#### Scenario: A project whose roots stand in the directories under it

- **WHEN** the project a chat is bound to holds no `openspec/` of its own and two directories under it each hold one
- **THEN** the answer carries the open changes of both, each named by the store it stands in, in the order those
  directories sort
- **AND** no change is invented for a store the project does not hold

#### Scenario: A store registered on the machine but not held by the project is not read

- **WHEN** the machine knows a store whose root stands outside the project directory this chat is bound to
- **THEN** the answer says nothing about that store, and its figures come from the project's own directories
