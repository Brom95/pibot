# knowledge-hygiene Specification

## Purpose
TBD - created by archiving change the-duplicated-knowledge-is-cut. Update Purpose after archive.

## Requirements

### Requirement: The rule file of a repository holds the repository contract only

The system SHALL keep in the project rule file only what differs in this repository - paths, commands, named
seams, bounds - and SHALL keep observations, dated findings and machine-wide procedure out of it. A rule that
would read the same in another repository SHALL live in the machine-wide rules file or in a skill, in one place.

#### Scenario: An observation is recorded

- **WHEN** a run measures something about this machine or this repository that a later run would want to know
- **THEN** the finding is written to the project note file with its date and the command or file that showed it,
  and the project rule file is not extended with it

#### Scenario: A machine-wide rule is restated in the project file

- **WHEN** the same obligation is written in the project rule file and in the machine-wide rules file
- **THEN** one of the two keeps it, the other names the difference it carries, and the check reports the pair as
  resolved rather than counting bytes twice

### Requirement: Observations have one home and stay findable

The system SHALL keep dated observations in the project note file, and SHALL leave in the project rule file a
pointer that says where they live, so that a run which stops carrying them in its prompt can still reach them.

#### Scenario: The rule file sheds an observation block

- **WHEN** observations are moved out of the rule file the model reads every run
- **THEN** every entry arrives in the note file unchanged, the entry count on both sides is quoted as numbers,
  and the rule file keeps a line naming the note file

### Requirement: A slash command drives its skill instead of repeating it

The system SHALL keep each project slash-command prompt a wrapper: it names the skill it drives and holds no copy
of the skill's text.

#### Scenario: A skill is rewritten

- **WHEN** the text of a skill the wrapper drives changes
- **THEN** the wrapper needs no edit, and the check still reports the pair below its similarity bound with no
  shared run of sixty characters

#### Scenario: A wrapper drifts back into a copy

- **WHEN** a wrapper grows past its bound or starts repeating its skill
- **THEN** the check fails and names the pair and the figure that broke

### Requirement: A tool installed for the whole machine is described once

The system SHALL keep one map per machine-wide tool across the skill catalogs it loads, carrying which verb
answers which kind of question, what the verb costs, and the date and build the measurement was taken against.
The check that holds that bound SHALL identify the map by what survives a rewrite of its prose - the skill's own
name - and SHALL NOT depend on a phrase written in one language, which is how a translation came to report no map
at all.

#### Scenario: The agent asks how to answer a question about a repository

- **WHEN** the question is one the tool answers
- **THEN** exactly one skill maps that verb, and that skill states the date, the machine and the build its
  numbers were measured on

#### Scenario: A second map appears

- **WHEN** a skill catalog ends up holding two maps of the same tool
- **THEN** the check fails and names both, so the pair is merged rather than kept and chosen between

#### Scenario: The map's prose is rewritten

- **WHEN** the map's text changes language or its headings are reworded
- **THEN** the check still finds exactly that one map, and a pattern that no catalog spells any more is dropped
  with its measurement quoted

### Requirement: Guidance names tools the agent can actually be given

The system SHALL refuse, in project rules and in skills, to name a tool the agent cannot be given in a session;
such a name survives only in archived notes and in journal entries that record what happened.

#### Scenario: A road closes

- **WHEN** a set of tools stops being declared to sessions of this project
- **THEN** the rules and skills that named those tools are rewritten in the same change, and the check reports
  zero such names outside archived text
