## MODIFIED Requirements

### Requirement: Show a compact status line

The system SHALL answer `/status` with a compact status line combining state and
bound project, and - when the project the chat works in holds an open OpenSpec
change - with the change the work stands on, the rows of its checklist closed
over their total with their share, and the state of that change's goal. The
figures are read from the project's own files at the moment the question is
asked. A chat whose project holds no open change is answered exactly as before.

#### Scenario: Compact status line

- **WHEN** the user requests status
- **THEN** the system replies with one line showing the state and the bound
  project (for example `⏳ running · /a/b`), or the state alone when no project
  is bound

#### Scenario: Status names the change and how far its rows have come

- **WHEN** the user requests status for a chat whose project holds one open change whose checklist carries 12
  closed rows of 40
- **THEN** the answer names that change, carries a figure for 12 closed rows of 40 with its share, and says the
  goal of that change is being worked

#### Scenario: Status names the store the change stands in

- **WHEN** the user requests status for a chat whose project holds its OpenSpec roots in the directories under it,
  and the change the work stands on lives in one of them
- **THEN** the answer names that store beside the change, so the reader can name the root to a tool without
  guessing it

#### Scenario: A blocked change says so and says in whose hands

- **WHEN** the user requests status while the change's goal is recorded as blocked with a reason
- **THEN** the answer says the work is blocked, quotes the reason, and names the hands the record names

#### Scenario: A change another session holds is named as held

- **WHEN** the user requests status while the change's record names a different session as the one that took it
- **THEN** the answer carries the change and its counts and says which session holds it

#### Scenario: A project with no open change is answered as before

- **WHEN** the user requests status for a chat whose project holds no open change, whether it has no OpenSpec
  directory at all or only archived changes
- **THEN** the answer carries the state and the bound project and says nothing about changes
