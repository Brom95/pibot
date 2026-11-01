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
