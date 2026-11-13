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

### Requirement: A third-party extension's settings follow the machine, and this project's voice stays in the project

For a tool this repository does not own, the system SHALL keep the two kinds of fact that reach its settings
apart: what this machine has installed is generated by the environment layer and written where the machine keeps
its own settings, never into a project's file; what this repository considers correct about its own files is
held in the repository and travels with a clone. The generated settings SHALL be produced by asking the same
question the tool asks when it resolves a program - not the narrower question a shell asks - and SHALL write
back untouched every setting they do not own.

#### Scenario: A linter this machine does not have

- **WHEN** the extension dispatches a runner for a file type this repository holds, and no binary that runner
  needs exists anywhere the extension itself looks
- **THEN** after the environment layer runs, that runner is off in the machine's settings, and the report of a
  file of that type names the runner as denied by configuration rather than dispatching it again

#### Scenario: The machine gains the binary later

- **WHEN** the reader installs a linter the layer had turned off for want of its binary
- **THEN** the next run leaves that runner on, and no file of any project was involved in the change

#### Scenario: The binary lives where only the extension looks

- **WHEN** a runner's binary resolves inside a directory the extension fills for itself and no shell path
  contains it
- **THEN** the generated settings leave that runner on, because the answer was measured the way the extension
  measures it

#### Scenario: Someone else wrote those settings first

- **WHEN** the machine's settings file carries no mark of the layer that would rewrite it
- **THEN** it is named as not the layer's, nothing is written, and the word that overrides this is stated

#### Scenario: A rule about this repository's own files

- **WHEN** the repository says that a report script printing to the console is its own voice and not a
  leftover
- **THEN** the exemption applies under the project's own path, and another project opened on the same machine
  keeps the rule whole

### Requirement: The extension packages a session is built on are declared where the host reconciles them

The system SHALL bring the extension packages a session of this repository is built on into the host's own
declaration list through the host's command, so that a host update keeps reconciling them, and SHALL report
each as `installed` with its version, `undeclared` when a copy sits in the host's package directory with no
declaration behind it, or `missing` with the capability a session loses. It SHALL NOT take ownership of a
package no session of this repository calls, and the reporting verb SHALL install nothing.

#### Scenario: A fresh machine after the installer

- **WHEN** the environment layer is run on a machine whose host has declared none of these packages
- **THEN** each assumed package is declared through the host's own command, and the report names the
  declaration file it read and the version installed

#### Scenario: A copy sits where the host loads packages with no declaration

- **WHEN** a package the repository assumes is present in the host's package directory but absent from the
  declaration list, so the host neither loads nor updates it
- **THEN** the report names it `undeclared`, exits non-zero, and carries the command that would declare it

#### Scenario: A package this repository does not assume

- **WHEN** another program or an earlier hand left a pi extension in that directory, and no session of this
  project calls it
- **THEN** it is named as an extra with the way to declare it, no action is taken, and the exit stays clean

#### Scenario: The host command is not on the machine

- **WHEN** the step cannot ask the host to declare anything
- **THEN** it says what cannot be brought up and exits non-zero, having written nothing

### Requirement: The installer tells its own bytes from a file it did not write

The system SHALL keep, beside what it installs, a record of the bytes it wrote, and use that record to tell an
update from a foreign file: a copy that still matches the record is replaced on a plain re-run, and a copy that
does not match stops the run and keeps its bytes.

#### Scenario: The repository has moved on since the machine was installed

- **WHEN** the sources changed and the installed bytes are still the bytes the record says were left there
- **THEN** the re-run installs the new bytes, says the file was updated, and asks for no force switch

#### Scenario: Someone else wrote into the installed copy

- **WHEN** the bytes at a destination differ from what the record says was left there, and no force is given
- **THEN** the run stops, names the hash it left and the hash it found, prints the difference, and the file
  keeps what it holds

#### Scenario: Force means replaced, and the record follows

- **WHEN** the same refusal is met with the force switch
- **THEN** the file is replaced, the record is rewritten to the new bytes, and the next plain re-run reports the
  tree unchanged rather than refusing it again

#### Scenario: The record describes the tree it wrote

- **WHEN** an install finished
- **THEN** the record carries one row per installed file, naming the destination, the source it came from and a
  hash equal to the bytes on disk, and no file in the installed tree is missing from it
