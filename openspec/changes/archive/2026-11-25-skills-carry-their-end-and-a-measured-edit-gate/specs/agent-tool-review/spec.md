## ADDED Requirements

### Requirement: A machine skill states its three parts

Every skill the repository installs for the machine MUST state three parts in natural language: when the skill
applies, what following it consists of, and where it ends - the fact that makes the session stop following the
skill and return to plain work. A standing measure MUST print, per installed skill, whether all three are
present, and a skill missing one is a failed check, not a style note.

#### Scenario: A skill with no end fails the standing check

- **WHEN** the standing measure runs over a skill whose front matter says when to load it and whose body never
  says where following it stops
- **THEN** the skill's row names the missing part, and the check exits non-zero

### Requirement: A skill edit is measured on both sides

A change that edits a machine skill MUST record the same measurement taken with the old text and with the new:
the skill's row from the standing measure. An edit whose record names only the after side is an unguarded edit.

#### Scenario: An edit recorded with one side

- **WHEN** a closed row about a skill edit names the shape after the edit and no number measured before it
- **THEN** the standing check over the change's rows reports the row as missing its before side

### Requirement: The installed skill copy is the repository's copy

The standing surface check MUST report, for each machine skill, whether the installed copy equals the repository
source: same, differs, or not installed, naming both paths. Closing a difference means installing from the
repository, not editing the installed file.

#### Scenario: An installed skill edited in place

- **WHEN** a session writes to the machine's installed skill file without changing the repository's source of
  the same skill
- **THEN** the surface answer names that skill as differing from its source, with the two paths