# openspec-workflow-access Specification Delta

## ADDED Requirements

### Requirement: A shell run of a covered question meets the tool pointer first

The system SHALL notice a shell run that puts an OpenSpec CLI verb the tools already answer at a command position, and
on its first attempt SHALL NOT let it run: the answer returned instead names the tool and the exact call that asks the
same question. A verb the tools do not answer SHALL never be blocked, and a repeated run of the same command SHALL go
through with one journal line saying the pointer was read and the run was made anyway.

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

### Requirement: The generated skills stay the CLI's own files

A change that answers OpenSpec questions SHALL NOT carry a local edit to a generated `openspec-*` skill, and the
findings about those files - the commands they name that the installed CLI does not have, and how far behind the
generator they are - SHALL be recorded in the project's dated observations together with the measured leakage that
produced them.

#### Scenario: a measurement points at a generated skill

- **WHEN** the answer to a measurement looks like editing a generated skill
- **THEN** the change puts the pointer where this repository owns the file instead, and the skill keeps its generated
  text

#### Scenario: the number is quoted

- **WHEN** an answer claims the tools did or did not remove the shell habit
- **THEN** it names the measurement window, the count of tool calls, and the count of shell runs that stayed
