# Spec delta: openspec-workflow-access

## ADDED Requirements

### Requirement: A call that asks several questions answers all of them

The query call SHALL answer every question a call carries, the call's own action first and then the questions
of its list in the order they were given, and it SHALL say in the answer what it ran. A question that appears
twice in the call SHALL be answered once. The cap on a batch SHALL count every question the call answers, and
a refusal over the cap SHALL state the number it counted and run no command.

#### Scenario: an action and a list arrive together

- **WHEN** a call carries an action of its own and a list of questions
- **THEN** the answer holds the action's question under its own heading, first, and each list question after it
- **AND** the answer says that the call's own action ran as the first question of the batch
- **AND** the number in every heading counts the whole batch the call answered

#### Scenario: the same question is in the action and in the list

- **WHEN** the call's own action and its arguments match a question already in the list
- **THEN** that question runs once
- **AND** the answer says it was already in the list

#### Scenario: a batch over the cap with the call's own action added

- **WHEN** adding the call's own action to the list puts the count over the cap
- **THEN** the call runs no command
- **AND** the refusal states the count it reached and the cap

#### Scenario: a call that asks one question

- **WHEN** a call carries an action and no list
- **THEN** the answer is what it was before this requirement: that question's answer and nothing else
