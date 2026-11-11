# knowledge-hygiene Specification Delta

## MODIFIED Requirements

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
