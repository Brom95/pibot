# Spec Delta

## ADDED Requirements

### Requirement: A moment is named by what happens, not by where one project keeps its files

A trigger SHALL name a situation the machine can observe in any repository it is installed in. A declaration that
names a path inside a particular project is not a moment: the skill is installed machine-wide, and a rule written for
one repository's layout stops existing in every other one, quietly.

#### Scenario: the skill fires in a project it was not written for

- **WHEN** a session works in a repository whose directories are named differently from the ones this repository
  uses, and the run changes a file of that repository
- **THEN** the pipeline skill fires there as it fires here, and the same rule that made it fire is the same text the
  skill declares

#### Scenario: a declaration tries to name a project's layout

- **WHEN** a skill of this repository declares a trigger whose argument is a path inside one project
- **THEN** the repository's test fails and names the moment that observes the same thing everywhere

### Requirement: The machine declares the areas it owns, and the skills read them

The areas a run may be touching without that counting as work on the product - the change artifacts, the skills, the
agent's own directory, what a package manager installed, what a build produced - SHALL be declared once by the
machine, and installed from this repository. A skill SHALL NOT hold its own copy of that list: the installer knows
which areas a deploy brings, and the day it brings another one, the moments have to follow without a skill being
edited.

#### Scenario: the installer brings a new area

- **WHEN** a deploy starts installing something the machine owns and that was not there before
- **THEN** the moments that exclude owned areas change with the declaration, and no skill file was touched

#### Scenario: a skill wants a different boundary

- **WHEN** a skill needs a moment narrower than the machine's list gives
- **THEN** the skill narrows it by what the call is doing, not by a path it hopes the project keeps

### Requirement: The words of a declaration survive a move to another machine

A skill installed by this repository SHALL behave the same on a machine it has never been tested on, and the
repository's tests SHALL say so by running the skill's moment against a repository that is not this one.

#### Scenario: a second machine is rehearsed

- **WHEN** the repository is installed on a machine with no history and the test repository is a fixture with its own
  layout
- **THEN** the trigger fires in the fixture, and a test that expects it to fire here and there is the one that says so
