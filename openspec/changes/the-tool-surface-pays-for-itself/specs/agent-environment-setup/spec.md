# Spec Delta

## Purpose

Describes the agent environment this repository runs its sessions in: what the installer puts where a
session looks, what the project configures for the tools a session is given, and how the machine says
whether it still carries what the repository declares.

## ADDED Requirements

### Requirement: The installer brings up the agent environment the repository declares

The system SHALL bring up, from a clone alone, every part of the agent environment the repository owns: the
machine-wide rules file it writes, the skills it ships, the tools it registers, and the project-scoped
configuration those tools read. It SHALL do so without a network round trip to any service the repository
does not name, and SHALL state for each part where it placed it.

#### Scenario: A fresh machine deploys the repository

- **WHEN** a clone that has never been installed is installed on a machine that holds none of these parts
- **THEN** the rules file, the skills and the tools are where a session started in that clone finds them, and
  the run names each destination it wrote

#### Scenario: The installer runs a second time

- **WHEN** the same installer is run again over an environment it already brought up
- **THEN** it reports every part as already in place, writes nothing, and leaves the daemon's running state
  exactly as it found it

#### Scenario: The destination holds something the installer did not write

- **WHEN** a destination differs from the copy the repository ships
- **THEN** the run stops with the difference shown, keeps the machine's copy, and says what would make it
  take the repository's copy

#### Scenario: The machine cannot provide a part

- **WHEN** a part needs a program this machine does not have
- **THEN** the run names that program and what stops working without it, and says nothing about the parts it
  did bring up as though they depended on it

### Requirement: The machine reports drift between what the repository declares and what it carries

The system SHALL answer, for every part of the agent environment the repository declares, one of
`installed`, `differs`, `missing` or `unowned`, naming the paths it compared, and SHALL exit non-zero when
anything is `missing` or `differs` - so a deploy that only looks complete cannot pass as complete, and a part
edited by hand on one machine is never kept silent.

#### Scenario: A skill was tuned by hand on one machine

- **WHEN** the copy of a declared skill on the machine no longer matches the copy the repository ships
- **THEN** the report names that skill as `differs` with both paths, and exits non-zero

#### Scenario: A rules file the repository does not own

- **WHEN** the machine carries a rules file at a declared location that the repository never wrote
- **THEN** it is reported as `unowned`, is not touched, and the report says who else could have written it

#### Scenario: The deploy was run on an untouched machine

- **WHEN** the drift report is asked immediately after a first install on a fresh machine
- **THEN** every declared part answers `installed` and the report exits zero

### Requirement: A command a session must resolve is put where that session looks

When a tool the agent is given needs an external program to answer in a given language, the system SHALL
make that program resolvable by the processes that ask for it — a console session and a session the daemon
raises — rather than by one of them only, and SHALL report the path that resolves and the version it
reports. Where the machine built the program somewhere no process looks, the system SHALL bring it onto the
path rather than leave the caller failing.

#### Scenario: The language server was built but sits off the path

- **WHEN** the program exists inside a toolchain's own bin directory that neither the console nor the daemon
  resolves
- **THEN** after the installer runs, both resolve it, and the report names the resolved path and the version

#### Scenario: The caller answers through the machine's own configuration report

- **WHEN** the language server is asked which server serves a file of that language
- **THEN** the answer names that server as selected, and no failed spawn for it is written afterwards

#### Scenario: The program is not on the machine at all

- **WHEN** nothing installed the program and the installer cannot build it without a source the repository
  does not name
- **THEN** the drift report carries it as `missing` with the consequence named, and no guidance in the
  repository tells the agent to reach for it as though it were there

### Requirement: The configuration a project declares for its tools travels with the project

The system SHALL keep the project-scoped configuration of the tools it hands its sessions — which analyzers
run, which declared tools a session is given — inside the repository, and a clone SHALL need no hand-edit on
the machine for it to apply. Configuration that belongs to the whole machine SHALL stay out of that file and
be brought by the installer instead.

#### Scenario: A runner that cannot apply to this repository's files

- **WHEN** the configuration names a runner whose language this repository does not hold
- **THEN** that runner never starts for a file of this repository, on a machine that has never seen this
  repository before

#### Scenario: A declared tool answers no question this project asks

- **WHEN** the project turns that tool off in its configuration
- **THEN** a session of this project is not given its declaration, while the tools the project kept stay
  given and their rules stay present
