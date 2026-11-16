# Spec Delta

## ADDED Requirements

### Requirement: The open-row answer is bounded and says what it bounded

The system SHALL accept a bound on how many open rows the answer lists for one change, and SHALL state the whole
counts of that change regardless of the bound. Rows the bound leaves out are counted out loud, with the call that
lists the rest.

#### Scenario: A bound under the open count

- **WHEN** the open rows of a change are asked for with a bound of 5 and the change holds 23 open rows
- **THEN** the answer lists 5 rows whole, names 23 as the open count, and says how many were left out

#### Scenario: No bound keeps today's answer

- **WHEN** the open rows of a change are asked for with no bound
- **THEN** every open row is listed with its Verify line, as the answer does today

#### Scenario: A bound cannot hide a count

- **WHEN** an answer under a bound quotes the rows of a change
- **THEN** the closed, open and total figures it carries are the figures the checklist holds, not the rows listed

### Requirement: The two doors say which questions belong to which

The system SHALL declare, in the description and the argument list of the door that answers where the work
stands, what it answers, the hand reading of the checklist it replaces, and which questions belong to the door
that asks the project's OpenSpec questions; and the same about this door in that other one. The question that
door cannot answer is not offered there, and its argument list names the door that answers it and the call that
asks it.

#### Scenario: An agent looking for the next task reads the project door first

- **WHEN** the questions and arguments of the door that answers the project's OpenSpec questions are read by a
  session hunting for the next row to work
- **THEN** that text names the work door and spells out the call that asks the next task there

#### Scenario: An agent looking for validation reads the work door first

- **WHEN** the questions and arguments of the door that answers where the work stands are read by a session
  hunting for the change's strict validation
- **THEN** that text names the project door and spells out the call that asks the validation there

#### Scenario: Neither door answers the other's question

- **WHEN** the two doors' argument lists are read together
- **THEN** no question appears in both lists, and each list names the door where the missing question lives
