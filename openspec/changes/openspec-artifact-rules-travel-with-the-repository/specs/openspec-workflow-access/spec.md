## ADDED Requirements

### Requirement: The shape of an artifact is written down once, where the agent reads it

The system SHALL keep the shape of a change's artifacts - the files a change carries, the sections each
of them holds, how a requirement and a task row are named, what a Verify line has to promise, what a
MODIFIED requirement repeats - in one skill this repository ships, and SHALL keep no second copy of it in
a rule file, a comment or a tool's output.

#### Scenario: An agent is about to write a task row

- **WHEN** the skill is read before or while the artifacts of a change are written
- **THEN** it names the four artifacts and the sections of each, the naming rule, the Verify rule and the
  copy rule, with a worked example of each, and the agent needs nothing else to write them

#### Scenario: A rule is asked about from somewhere else

- **WHEN** a row, a comment or a tool's answer states one of these rules
- **THEN** it points at the skill instead of repeating the rule, so the skill stays the only home of it

### Requirement: A pointer meets the agent at the artifact it is writing

The system SHALL add one short line to the result of a read, a write or an edit that touched one of a
change's artifact files: the rule that file earns in a sentence, and the name of the skill that holds the
whole rule. The line SHALL be added once per change and per kind of artifact while a process lives, and
SHALL NOT carry the rule in full.

#### Scenario: A change's task rows are being written

- **WHEN** a tool result comes back from touching that change's `tasks.md`
- **THEN** the result carries its own content first and one pointer line after, naming the skill, and a
  second touch of the same file of the same change adds nothing

#### Scenario: The file touched is not an artifact

- **WHEN** a read, a write or an edit touched a source file, a main spec, or a file of an archived change
- **THEN** the result is returned as it came, with no line added

#### Scenario: The call that touched the file failed

- **WHEN** the tool returned an error
- **THEN** nothing is added to its result

### Requirement: The artifact rules travel with the repository

The system SHALL install the skill and the pointer into pi's own directory through the installer this
repository already runs for its agent tools, SHALL leave the choice to skip them to the same switch that
skips the tools, and SHALL refuse to overwrite an installed file that differs from the repository's copy
without the reader saying so.

#### Scenario: A checkout is installed on another machine

- **WHEN** the installer runs there
- **THEN** the skill appears in pi's skills directory and the pointer appears as its own extension
  directory, and pi reads a module file at the top of the extensions directory as no extension at all

#### Scenario: The switch says skip

- **WHEN** the installer is told not to install the agent's tools
- **THEN** neither the skill nor the pointer is written, and the directory they would land in is untouched

#### Scenario: The installed copy is not the repository's copy

- **WHEN** a file the installer would write differs from the one in the repository
- **THEN** the installer stops with the difference named, and writes nothing unless the reader asked for
  the replacement
