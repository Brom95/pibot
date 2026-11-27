# project-workspace-layout Specification

## Purpose
Keeps the machine's units - the bridge, the extensions and the services - under one project root as repositories of
their own, and states how a unit reaches the agent home: as one package the harness declares, with the installer's
own record beside it. A run standing at the project root is told which roots stand beneath it, and a question about
a unit is answered from that unit's own root.

## Requirements

### Requirement: The machine's units stand under one project root

The system SHALL keep the bridge, the workbench extension and the translation service under one project
root, each unit remaining a repository of its own with its own history, its own OpenSpec root, its own tests
and its own install path. Moving the units under that root SHALL NOT merge a repository, rename one, or move
one unit's tests or specs into another unit.

#### Scenario: Each unit keeps its own root under the shared one

- **WHEN** the project root is read after the units stand under it
- **THEN** each unit directory holds its own `.git`, its own `openspec/` and its own suite, and each answers
  for its own history rather than a merged one

#### Scenario: A run standing at the project root sees the roots beneath it

- **WHEN** a question about OpenSpec is asked from the project root, which holds no `openspec/` of its own
- **THEN** the answer names each sub-project that holds a root of its own with its own change counts, and
  names the one the caller must pick rather than choosing one for the run

### Requirement: Every path the machine records about a unit names its place under the project root

The system SHALL record each unit's installed source path, the agent home's package entries and the daemon's
rebuild directory as paths under the project root, and SHALL correct a record left naming a path that no
longer exists when the installer is re-run from the unit's checkout. A record that stands for a measurement -
an archived change's evidence, or a test fixture's recorded output - SHALL keep the path that measurement ran
in rather than be rewritten to the current layout.

#### Scenario: A reinstalled unit carries the new path into every record

- **WHEN** an installer runs from a unit's checkout at its place under the project root
- **THEN** that unit's installed record, its entry in the agent home's package list, and the daemon unit's
  recorded rebuild directory all name the new path, and reading the package list no longer names a directory
  that does not exist

#### Scenario: An archived measurement keeps the path it was taken in

- **WHEN** the live paths of a repository are brought onto the current layout
- **THEN** the evidence under archived changes and the recorded fixtures are left exactly as they were, since
  each names the path its own measurement ran in

### Requirement: A session of this machine is started at the project root

The system SHALL start the session a run hands off to at the project root rather than at one unit's
directory, and SHALL tell that session which roots stand under it, so that a question about a unit is
answered from that unit's own root.

#### Scenario: The next session opens where every unit is reachable

- **WHEN** a run hands off the work it did not finish
- **THEN** the session raised for that work stands at the project root, and its first briefing names each
  sub-project root below it
