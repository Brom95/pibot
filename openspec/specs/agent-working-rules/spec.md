# agent-working-rules Specification

## Purpose
Defines how a session in this repo is required to use its tools: batching independent measurements into one script, and what it must not do while doing so.

## Requirements

### Requirement: Independent tool calls run in one script

The system SHALL batch tool calls that do not depend on each other into one script run, SHALL chain a measurement into the call that consumes it inside one script, and SHALL filter large output inside the script rather than carrying it into the conversation.

#### Scenario: Several lookups answer one question

- **WHEN** a task needs a symbol search, a text search and a file read that do not depend on each other
- **THEN** they are issued as one script and the caller sees one result set

#### Scenario: Output is large

- **WHEN** a tool returns more text than the decision needs
- **THEN** the script narrows it and the conversation receives the narrowed answer

#### Scenario: A single call is enough

- **WHEN** the work is one edit or one file read
- **THEN** it is done directly, and no script is written to wrap it

### Requirement: The count of open rows comes from the tool that owns them

The project's standing rule SHALL keep asking for a count of open task rows measured in the run that reports it,
and SHALL obtain that count from the OpenSpec query tool rather than from a text count over the task file. The
rule's promise - a number quoted from this run, never from memory - SHALL NOT change with the instrument.

#### Scenario: A run writes its closing report

- **WHEN** a run is about to report and the rows of its change need counting
- **THEN** the count is taken from the query tool's answer and that answer is what the report quotes

#### Scenario: The tool is the only instrument named

- **WHEN** the standing rule is read for the instrument to count rows with
- **THEN** it names the query tool and no text-counting command
