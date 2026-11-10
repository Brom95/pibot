# Spec Delta

## ADDED Requirements

### Requirement: Typing is not renewed while the reader holds the answer

The system SHALL stop putting the typing indicator back for a chat that holds an unanswered question of its own
run, and SHALL put it back again once that question is answered and the run is still working. The rule reads
whether the chat holds an open question; it does not depend on which tool of the agent's asked it.

#### Scenario: A run parked on the reader's answer is not shown typing

- **WHEN** a question the run asked has reached the reader and no answer has arrived
- **THEN** the system sends no further typing action for that chat while the renewal loop runs

#### Scenario: The indicator returns with the answer

- **WHEN** the reader answers the question and the run goes on working
- **THEN** the renewal loop puts the typing indicator back for that chat

#### Scenario: A question in one chat leaves another chat alone

- **WHEN** one chat holds an unanswered question while a second chat runs with no question open
- **THEN** only the second chat has its typing indicator renewed

#### Scenario: The rule does not name a tool

- **WHEN** the bridge decides whether to renew the indicator
- **THEN** it asks whether the chat holds an open question, and the decision does not compare the run against a
  list of tool names
