# agent-goals Specification Delta

## ADDED Requirements

### Requirement: The reader closes a goal with one act
The system SHALL close the focused goal of a conversation when the reader gives the close act, typed or
pressed, and SHALL take the verdict and the detail that belongs to it from the act itself. With no verdict in
the act the system SHALL ask the reader which verdict he gives, through the question act this host carries to
him, and SHALL close nothing while that question waits. Where no question can reach him the system SHALL
refuse the act and name why. The act changes no closure rule: a goal closes as achieved only with evidence
recorded in the goal state, and as unmet only with a blocker named.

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

### Requirement: An aborted run carries the goal again
When an agent run ends aborted while a goal is focused and that goal is neither closed nor waiting on a
person, the system SHALL keep the goal open with its budget and its recorded evidence unchanged, SHALL
record the abort against the goal, and SHALL have the goal carried again. The system SHALL carry an aborted
goal again no more than a bounded number of times in a row; once that bound is spent it SHALL carry it no
further, SHALL name in the goal state that the goal waits for the reader, and SHALL say so in the chat rather
than falling silent.

#### Scenario: An aborted run leaves the goal carried
- **WHEN** the agent run ends aborted while the focused goal is active
- **THEN** the goal stays open with its budget and evidence unchanged, the chat names the abort, and the
  goal is carried again without the reader speaking

#### Scenario: The carry-again bound is spent
- **WHEN** a goal has been carried again after aborts as many times in a row as the bound allows and the
  run ends aborted again
- **THEN** no further carry-again is asked for, the goal state names the reader as the one the goal waits
  for, the chat says so, and the goal stays open with no closure claimed

#### Scenario: An abort reaches a goal that already waits for the reader
- **WHEN** the run ends aborted while the focused goal is paused waiting on the reader
- **THEN** the goal is not carried again, the wait stays named, and no notice asks the reader to do what
  he is being asked to do already

#### Scenario: The reader speaks and the bound starts over
- **WHEN** a reader message or a reader act has a goal that an abort stopped running again
- **THEN** the carry-again bound starts over from its first use for that goal

#### Scenario: A carry-again opens nothing and closes nothing
- **WHEN** a goal is carried again after an abort
- **THEN** no second goal opens, the focused goal keeps its identity, and no evidence, no blocker and no
  closure is recorded by the carry itself
