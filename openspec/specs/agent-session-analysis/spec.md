# agent-session-analysis Specification

## Purpose
Keep the end-of-session analysis useful outside the project it was written in: the friction is quoted from the
session's own record, and the remedy is placed where another project on the machine would reach it.

## Requirements

### Requirement: A session analysis states the shape that transfers

When a session is analysed for what slowed it down, the analysis SHALL quote the friction from the session's own
record rather than from memory, and SHALL name the shape that another project would meet, with where the remedy
would live so that other projects reach it. A project-local remedy MAY be offered, and SHALL NOT be the only one.
The analysis SHALL also take stock of what the session already used - the tools, skills and rules it reached for -
and SHALL say for each whether it is kept, reworked, narrowed, widened or retired, and what would change in it.
Offering only new things SHALL NOT satisfy this requirement.

#### Scenario: The friction is quoted, not recalled

- **WHEN** an analysis states how many steps a kind of work took
- **THEN** that number is read from the session's own record and the reading is named

#### Scenario: A narrow proposal is not the whole answer

- **WHEN** an analysis proposes a tool bound to one repository
- **THEN** it also states the shape that transfers and the remedy that sits where another project would read it

#### Scenario: Every proposal carries its own check

- **WHEN** an analysis offers a tool, a skill or a rule
- **THEN** it says what the offer improves and what number would show that it improved, in words the next analysis
  can re-measure

#### Scenario: What already exists is examined, not skipped past

- **WHEN** an analysis proposes something new while the session was already using a tool, skill or rule that
  reaches the same friction
- **THEN** it names that existing one, says what would be reworked, narrowed, widened or retired in it, or says
  why leaving it unchanged is the right answer
