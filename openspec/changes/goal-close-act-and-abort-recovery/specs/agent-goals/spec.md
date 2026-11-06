# agent-goals Specification Delta

## ADDED Requirements

### Requirement: The reader closes a goal with one act
The system SHALL close the focused goal of a conversation when the reader gives the close act, typed or
pressed, taking the verdict and the detail that belongs to it from the act itself. With no verdict in the act
the system SHALL ask him which verdict he gives, through the question act this host carries to him, and SHALL
close nothing while that question waits; where no question can reach him it SHALL refuse the act and name why.
The act changes no closure rule.

#### Scenario: The verdict and its detail arrive in the act
- **WHEN** the reader gives the close act with a verdict and the detail that verdict needs
- **THEN** the focused goal closes with that verdict, the chat names the verdict and what the reader gave
  with it, and no question is asked

#### Scenario: A bare close act asks for the verdict
- **WHEN** the reader gives the close act with no verdict
- **THEN** a question naming the two verdicts reaches him, no goal is closed while it waits, and the goal
  closes with the verdict he answers, the evidence or the blocker taken from what he gives next

#### Scenario: The verdict chosen has no piece to close on
- **WHEN** the verdict the reader gave has no evidence, for an achieved close, or no blocker, for an unmet
  close
- **THEN** the refusal names the missing piece, the goal stays as it was, and the reader is told what would
  close it

#### Scenario: A question that brings no verdict
- **WHEN** the question that asked for the verdict ends with no answer - a refusal, a decline, or a result
  the reading does not recognise
- **THEN** no goal closes, the goal keeps its state, and the notice says that no verdict was given

#### Scenario: Nothing to close
- **WHEN** the reader gives the close act while the conversation holds no open goal
- **THEN** the answer says no goal is open, no goal state is written, and no closure is recorded
