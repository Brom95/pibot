# Spec Delta

## MODIFIED Requirements

### Requirement: Statusline text reflects agent state and context

The system SHALL render statusline text beginning with the icon of the agent's state and containing
project, context usage, tokens usage, and session name, separated by `·` per placement (header or
footer). No word of the state appears in that text: the icon is the state, and a line sitting under
every message of a run would otherwise say the same thing twice - the reader said on 2026-11-10 that the
icons and the time are enough. The text updates on streaming to reflect the current state at each
message. Statusline blocks are rendered only when the chat's statusline toggle is enabled and at least
one element has visibility=on. The session name SHALL be marked with an ellipsis when it had to be
shortened, so a cut name reads as cut.

#### Scenario: Statusline shows running state

- **WHEN** the agent is processing a prompt
- **THEN** the statusline begins with the icon of the running state, "⏳", and carries no word naming it

#### Scenario: Statusline shows project and engine

- **WHEN** the statusline is rendered during a run
- **THEN** it includes the current project name and the active engine identifier when configured

#### Scenario: Statusline updates during streaming

- **WHEN** a new stream block is delivered
- **THEN** its statusline text reflects the latest agent state and progress

#### Scenario: Statusline shows session name

- **WHEN** the statusline is rendered during a run
- **THEN** it includes the session name, derived from the session's first user message, when configured

#### Scenario: A session name that had to be shortened is marked

- **WHEN** the session's first user message is longer than the session-name length limit
- **THEN** the statusline shows the shortened name followed by an ellipsis

#### Scenario: A session name that fits is not marked

- **WHEN** the session's first user message fits within the session-name length limit
- **THEN** the statusline shows it unchanged, with no ellipsis

#### Scenario: The state element is the icon alone in either region

- **WHEN** the chat positions the state element in the header or in the footer
- **THEN** that region carries the icon of the state and no word of it
