# Spec Delta

## MODIFIED Requirements

### Requirement: A shell run of a covered question meets the tool pointer first

The system SHALL notice a shell run that puts an OpenSpec CLI verb the tools already answer at a command position, and
on its first attempt SHALL NOT let it run: the answer returned instead names the tool and the exact call that asks the
same question. A verb the tools do not answer SHALL never be blocked, and a repeated run of the same command SHALL go
through with one journal line saying the pointer was read and the run was made anyway. The answer SHALL also say that
the whole command line was refused, and SHALL name what did not run after the guarded verb in that line, so that a
state change chained after a guarded verb is not lost in silence.

#### Scenario: validate asked of the shell

- **WHEN** a shell run executes `openspec validate <change> --type change --strict`
- **THEN** nothing spawns, and the answer carries `openspec_query` with `action: "validate"` and the change
  name inside its own `args`

#### Scenario: the same run is repeated

- **WHEN** the identical command is attempted again in the same process
- **THEN** it runs, and the journal carries one line naming the command and the action that was offered first

#### Scenario: a verb that is not the tool's

- **WHEN** a shell run executes `openspec init`, `openspec update`, or `openspec store list`
- **THEN** nothing is blocked and no pointer is written

#### Scenario: a grep over the skills text

- **WHEN** a shell command mentions `openspec validate` inside a quoted search pattern rather than at a command
  position
- **THEN** the run is not blocked

#### Scenario: a state change chained after the guarded verb

- **WHEN** one shell line carries a guarded OpenSpec verb and, chained to it, a command that would change state
- **THEN** the refusal names the tool and the exact call to use instead
- **AND** it says that the whole line was refused, so the chained command did not run either

### Requirement: A written row joins the shape of its checklist

The writing door SHALL take the group, the row number, the checkbox and the indent of the Verify continuation from
the checklist file it writes into, and it SHALL place the row in the group the call names or, when the call names
none, in the last group the file holds. When several rows are written into one checklist, each SHALL sit under the
heading of the group its call named, in the order that file's groups are written in, and the strict check of the
checklist SHALL find nothing to say about a row number and a group that disagree.

#### Scenario: A file that indents its Verify line keeps that indent

- **WHEN** a row is written into a checklist whose Verify lines are indented by two spaces
- **THEN** the new row's Verify line carries the same two spaces, and the file parses as it did before

#### Scenario: The number follows the group

- **WHEN** a row is added to a group that already holds three rows
- **THEN** the new row carries the group's next number, and no existing row is renumbered

#### Scenario: rows written across two groups in one checklist

- **WHEN** one run writes a row into the second group of a checklist and a row into its third group, in either
  order
- **THEN** each row appears under the heading of the group its call named, and the file's own order of groups is
  not disturbed

#### Scenario: the strict check agrees with the file

- **WHEN** the checklist is checked strictly after rows were written through the door
- **THEN** the check reports no mismatch between a row's leading number and the group heading over it
