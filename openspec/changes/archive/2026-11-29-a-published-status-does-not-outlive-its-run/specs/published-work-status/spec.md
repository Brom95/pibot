## MODIFIED Requirements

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