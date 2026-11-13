# agent-tool-evaluation — delta

## Purpose

Answers, on demand and in four numbers, whether a change to a tool's description or names made the agent reach for
the right door more often - run by a hand at the moment of the change, and installed in no session's context
between those moments.

## ADDED Requirements

### Requirement: One run prints the four numbers a tool change is judged by

The system SHALL provide one run that takes a set of realistic tasks, records for each of them how many tool calls
the session made, how many of those calls were wasted - refused, retried after a wrong argument, or made in the
shell for a question a tool exists to answer - how many refusals arrived that the task expected, and how many
tokens the answers carried; and it SHALL print those four numbers per task and in total.

#### Scenario: A description is about to change

- **WHEN** a tool's description or names are being changed
- **THEN** the run answers with the four numbers for every task, before and after, and the change's report quotes
  both

#### Scenario: A task expects a refusal

- **WHEN** a task's expected outcome is that the tool refuses and runs nothing
- **THEN** the run counts the refusal as expected only when nothing ran

#### Scenario: Nothing runs it by itself

- **WHEN** no session has asked for the run
- **THEN** no part of it executes, and no file of the repository is written by it

### Requirement: The tasks come from how the tools were really asked

The task set SHALL live in the repository, each task stated as the ask a person would make rather than as a command
to run, each paired with an outcome a script can decide - the tool called, the answer's content, or the refusal that
was owed - and the set SHALL NOT state which tool the session must call in order to pass.

#### Scenario: A task is written from a real ask

- **WHEN** a task is added to the set
- **THEN** it is phrased as the reader or an agent would phrase it, and its expected outcome is decidable without
  reading the session's prose

#### Scenario: A weaker path still passes

- **WHEN** a session solves a task by a path the task set never anticipated
- **THEN** the run scores the outcome it reached and not the path it took
