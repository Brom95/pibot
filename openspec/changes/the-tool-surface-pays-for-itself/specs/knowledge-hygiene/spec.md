# Spec Delta

## MODIFIED Requirements

### Requirement: The rule file of a repository holds the repository contract only

The system SHALL keep in a project rule file, where the repository carries one, only what differs in this
repository - paths, commands, named seams, bounds - and SHALL keep observations, dated findings and
machine-wide procedure out of it. A rule that would read the same in another repository SHALL live in the
machine-wide rules file the installer writes, or in a skill, in one place. A repository SHALL also be allowed
to carry no project rule file at all; that is a state the check reports as the reader's choice, not as a
failure to fix.

#### Scenario: An observation is recorded

- **WHEN** a run measures something about this machine or this repository that a later run would want to know
- **THEN** the finding is written into the change that measured it, with its date and the command or file that
  showed it, and no rule file is extended with it

#### Scenario: A machine-wide rule is restated in the project file

- **WHEN** the same obligation is written in the project rule file and in the machine-wide rules file
- **THEN** one of the two keeps it, the other names the difference it carries, and the check reports the pair as
  resolved rather than counting bytes twice

#### Scenario: The project carries no rule file

- **WHEN** the repository holds no project rule file
- **THEN** the check reports `absent` with the commit that removed it, exits without a traceback, and the
  machine-wide rules file the installer writes is named as where the shared rules live

### Requirement: Observations have one home and stay findable

The system SHALL keep a dated observation in the change that measured it - in the task row's evidence, or in a
dated research file beside that change - so that a run reaching the change later finds the number together with
the question it answered. Where a repository holds no note file, the check that once counted entries in one
SHALL report that home as absent with the commit that ended it, and SHALL NOT fail a run for it.

#### Scenario: The rule file sheds an observation block

- **WHEN** observations are moved out of the rule file the model reads every run
- **THEN** every entry arrives in the change that measured it unchanged, the entry count on both sides is
  quoted as numbers, and no rule file is left holding a copy

#### Scenario: A later run wants a number measured months earlier

- **WHEN** a run asks what a measurement said that it did not take itself
- **THEN** the number is found under the change that recorded it, together with the date and the instrument
  that produced it, and no session transcript has to be read to recover it

#### Scenario: The check expects a file the repository no longer holds

- **WHEN** the check runs against a tree where its expected note file was deliberately removed
- **THEN** it prints the absence with the commit that removed it, keeps reporting the other figures, and exits
  without a traceback

## ADDED Requirements

### Requirement: A skill pays for its place in the prompt

The system SHALL hold the catalog of skills a model may pick itself under a bound on the bytes that listing
costs, measured the way the prompt renders it rather than by counting files. A listed skill's description SHALL
let the model decide without opening the body: what it answers, and when it applies. A skill reached only by
an explicit command SHALL carry the marker that keeps it out of the listing.

#### Scenario: The catalog grows past its bound

- **WHEN** the bytes the skill listing costs cross the bound the repository names
- **THEN** the check fails, names the ten most expensive entries with their description bytes, and no run
  treats the bound as a style preference

#### Scenario: A skill routes to a tool that reads some languages only

- **WHEN** the skill's own subject is a tool that parses some languages and not others
- **THEN** its description names what the tool reads, so a run in a language it does not read never spends a
  call finding that out

#### Scenario: A skill is only ever asked for by command

- **WHEN** a skill is reached by its command and never by the model's own choice
- **THEN** it is absent from the listing and costs no request, and the command still loads it
