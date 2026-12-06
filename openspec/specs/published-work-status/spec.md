# published-work-status Specification

## Purpose

What a reader sees of a state an extension publishes, as opposed to a news he is told once: the state is
held by the centre per chat and per key, drawn as an element of the one live status line under the run's
messages, switched and placed by the same settings the other elements have, and cleared by restatement or
by an empty text. It also holds the boundary between that mechanism and the reports that stay messages of
their own - a notice, a long operation, a wait that keeps going, the report of a session that ended - so
a status reaches the reader one way and nothing stands beside it as a second status mechanism.

## Requirements

### Requirement: A status an extension publishes stands in the one live line

The bridge SHALL carry a status an extension publishes as part of the live status line the reader sees
under the messages of a run: it appears while it holds a value, is replaced when the extension restates
it, leaves when it is cleared, and leaves when a run starts, because a status carried from a finished run
would claim work that is not happening. Identical restatements contribute one line, not a stack.

#### Scenario: A published status reaches the line

- **WHEN** an extension publishes the status `reading the checklist` and a message of the run is composed
- **THEN** the status line carries that text among its elements

#### Scenario: A restatement replaces the text

- **WHEN** the extension publishes `writing the test` after `reading the checklist`
- **THEN** the status line carries the second text and no trace of the first

#### Scenario: A cleared status leaves the line

- **WHEN** the extension clears the status it published
- **THEN** the status line carries no part for it, and every other element stands as it was

#### Scenario: A new run starts

- **WHEN** a run starts on a chat that still holds a status a finished run published
- **THEN** the line carries no part for it, because the new run has published nothing yet
