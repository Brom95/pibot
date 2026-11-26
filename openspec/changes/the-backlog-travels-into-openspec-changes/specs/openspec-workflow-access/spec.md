## ADDED Requirements

### Requirement: A backlog item is opened as a change

An item of work the project has accepted but does not intend to work today SHALL enter the project as an active
change whose proposal names the problem and the capability it will touch, and SHALL carry no task rows until it is
picked up. The project SHALL NOT keep a list of such items in a file its tools do not read.

#### Scenario: An idea is queued rather than written into a file

- **WHEN** a run is asked to record work the project wants but will not start now
- **THEN** it opens a change carrying a proposal, and the project's change list names that change
- **AND** no checklist row is written for work nobody has taken

#### Scenario: The change answer tells a queued item from worked business

- **WHEN** the active-change answer is taken over a project holding one change with rows and one change with a proposal and no rows
- **THEN** each line says which of the two it is, and the counts of open rows are not mixed between them

#### Scenario: A queued item is picked up

- **WHEN** a run takes a queued change and writes its first row
- **THEN** the row arrives through the row door with the files it touches and the notes it needs, and the change reads as work in progress from that write