# Spec Delta

## MODIFIED Requirements

### Requirement: The installed surface names the repository it comes from

An answer reachable from any project on the machine SHALL name the repository that is the source of the agent-side
files this repository installs machine-wide, and the map from each installed file to its source. Where that checkout
is absent from the machine, the answer SHALL say so plainly and SHALL NOT invent a path. The same answer SHALL name
where the harness that runs the session is installed, so that a session reading that program's own code reaches it
without writing the path from memory, and SHALL NOT name a harness path it has not read. The same door SHALL also
answer the installed machine itself in one call: what the harness lists as the packages of the machine, what this
repository's own check says about its installed files, and what a session started after that install registers,
with its counts.

#### Scenario: A session in another project finds the source without a hunt

- **WHEN** a session running in a project that is not this repository asks where the tool surface it is using comes
  from
- **THEN** one answer names the source repository and the installed-file to source map, and no filesystem search
  was needed to get there

#### Scenario: Absent checkout is an honest answer

- **WHEN** the machine carries the installed files but not the repository they came from
- **THEN** the answer names the installed paths and says the source is absent from this machine

#### Scenario: A defect found elsewhere reaches its source

- **WHEN** a session in another project finds a defect in the installed surface and records the finding in its own
  work
- **THEN** the answer it got names the source repository, so the finding can be carried there instead of dying in
  the other project's checklist

#### Scenario: The program running the session is named, not guessed

- **WHEN** a session asks the surface answer where the harness that runs it is installed
- **THEN** one line names that installation path as read from the machine, and the session can read code there
  without a search or a remembered path

#### Scenario: The installed machine is answered in one call

- **WHEN** a session asks the surface door what the installed surface of this machine is after an install
- **THEN** one answer carries the package listing, this repository's check line and the counts a session started
  after the install registers, and each line names where it was read

## ADDED Requirements

### Requirement: The machine reading of the agent surface is asked away from any project

The reading that asks a harness what a fresh session registers SHALL be started by the door in a scratch
directory, never in a project directory, under a timeout the door owns, and the caller SHALL NOT be able to
choose either. The answer SHALL name the directory it was started in. A reading the door could not take SHALL
be named with the command it asked and what came back, and SHALL NOT arrive as an empty answer.

#### Scenario: A measurement does not become work on the project

- **WHEN** a session in this repository asks for the machine reading of its own surface
- **THEN** the fresh harness it asked for was started in a scratch directory, the answer names that directory,
  and no turn of that fresh session ran against this repository's checklist

#### Scenario: A reading that failed is a named failure

- **WHEN** the harness the door asked for is not on the machine, or answers nothing inside the timeout
- **THEN** the answer names the command it asked, what it got back, and says nothing was read, and it prints no
  number it did not read