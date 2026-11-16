## MODIFIED Requirements

### Requirement: The tool answers what artifact a unit runs and whether the process carries it

The tool SHALL report the artifact the unit's start command runs, when that artifact was last written, whether the
unit builds or replaces anything as it starts, and when the running process entered its active state; and SHALL
state the derived fact of whether the artifact now on disk is newer than the process that was started from it. The
answer SHALL name the program it ran to read the unit and the scope flag it passed, so that any number in the answer
can be traced to a machine command.

#### Scenario: A restart that rebuilds nothing says so

- **WHEN** the session asks the state of a unit whose start has no build step
- **THEN** the answer says the restart rebuilds nothing
- **AND** it carries the artifact path with its build time beside the process' own start time

#### Scenario: The fix on disk is not the fix in the process

- **WHEN** the artifact on disk was written after the running process entered its active state
- **THEN** the answer says plainly that the running process does not carry what is on disk

#### Scenario: A unit that is not loaded is answered as not loaded

- **WHEN** the named unit does not exist in the scope asked about
- **THEN** the tool says that, names the scope it read, and offers the units that do match the name

#### Scenario: The answer says which program it ran

- **WHEN** the state of a unit is read
- **THEN** the answer carries the program and the scope flag it passed, in the form it was run
- **AND** no answer is offered that was reached through another program

## ADDED Requirements

### Requirement: A reading runs the program it names

The tool SHALL start `journalctl` to read a journal window and `systemctl` to read a unit's own state, as programs of
the machine, and SHALL NOT route either through the argument line of another program. A machine that does not offer
one of them SHALL be refused with that program named, and no reading shall be invented for it.

#### Scenario: The journal window is read by journalctl

- **WHEN** a window of a unit's journal is asked
- **THEN** the program the tool started is `journalctl`, and the answer names it
- **AND** the answer is not the words of a program that holds no journal

#### Scenario: The unit's own state is read by systemctl

- **WHEN** a unit's state or the list of units is asked
- **THEN** the program the tool started is `systemctl`, with the scope flag the call asked for

#### Scenario: A machine without systemctl is refused by name

- **WHEN** the state of a unit is asked where `systemctl` cannot be started
- **THEN** the answer names `systemctl` as the program it could not start
- **AND** no unit state is reported for that machine

### Requirement: The artifact on disk can be asked whether it carries a marker

The tool SHALL, when asked with a marker, read the bytes of the artifact named by the unit's start command and report
how many times the marker occurs in them, naming the artifact path and its size. The reading SHALL read the file on
disk and not the running process, and SHALL say plainly when the file cannot be read.

#### Scenario: The marker is counted, not inferred

- **WHEN** the state of a unit is asked with a marker
- **THEN** the answer carries the marker's occurrence count and the artifact path
- **AND** it still carries the verdict on whether the artifact on disk is newer than the process started from it

#### Scenario: A marker that is absent is an answer

- **WHEN** the marker does not occur in the artifact's bytes
- **THEN** the answer states the count as 0 and says the artifact does not carry it

#### Scenario: An artifact that cannot be read says so

- **WHEN** the artifact path cannot be read
- **THEN** the answer says the marker was not read and names the path it tried
