## MODIFIED Requirements

### Requirement: A check that reads the project's own work files survives the work finishing

A check that reads the project's own work files - a task checklist, a work record - SHALL ask about the shape of
those files, not about the state of the work in them, and SHALL NOT fail because the work it reads has finished.
Where nothing is left open, the check SHALL read the finished artifact whole, or say the work is finished and pass.
A change that carries a written proposal and no rows at all SHALL be read as a queued item and named as such, not
as a failure, while a change that carries neither a proposal nor a checklist SHALL still fail by name.

#### Scenario: the last row closed today

- **WHEN** such a check runs on the day its own change reached every row closed
- **THEN** it answers from the finished checklist's rows, or states that the work is finished and passes
- **AND** no test fails for want of open work

#### Scenario: a wrong path is not mistaken for finished work

- **WHEN** the check finds no work file at all where it looks
- **THEN** it fails, naming the directory it read
- **AND** finished work and a wrong path are told apart

#### Scenario: A queued item is read as queued

- **WHEN** the check meets a change directory holding a proposal and no task rows
- **THEN** the answer names that change as a backlog item and its exit does not call it a failure
- **AND** a directory holding neither a proposal nor a checklist is still named as a failure