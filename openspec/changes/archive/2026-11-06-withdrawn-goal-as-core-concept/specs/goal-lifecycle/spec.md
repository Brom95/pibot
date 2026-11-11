# Spec Delta

## Purpose

A goal is durable core state: one explicit objective the system keeps working toward, with rules for how it
pauses, continues, survives restarts, and is allowed to close.

## ADDED Requirements

### Requirement: Hold one focused objective per conversation

The system MUST hold a goal as its own state rather than as text inside a conversation: an objective, a
status, a revision, and — when more than one goal exists — exactly one focused goal that controls and
continuation decisions act on. Creating a goal from the conversation MUST make that state observable to the
person at once.

#### Scenario: A goal is started from the conversation

- **WHEN** the person asks the system to work toward an objective
- **THEN** a goal exists with that objective, an active status and a revision
- **AND** the next message the agent sends carries the goal indicator for it

#### Scenario: Two goals are held at once

- **WHEN** a second objective is created while a first goal is still open
- **THEN** both goals are retained
- **AND** exactly one of them is named as focused, and controls act on the focused one

### Requirement: Refuse a goal closure that carries no proof

A goal MUST close as achieved only with recorded evidence, and as unmet only with a named blocker. A closure
attempt that supplies neither MUST be refused, and the refusal MUST name what is missing. A closed goal MUST
NOT be resumed as though it were still open.

#### Scenario: Achievement is claimed without evidence

- **WHEN** a goal is asked to close as achieved and no evidence has been recorded for it
- **THEN** the closure is refused
- **AND** the refusal names the missing evidence

#### Scenario: Unmet is claimed without a blocker

- **WHEN** a goal is asked to close as unmet and no blocker is named
- **THEN** the closure is refused
- **AND** the refusal names the missing blocker

### Requirement: Pause a goal that waits for the person

When a goal cannot advance without a direct action or answer from the person, the system MUST pause it with a
reason naming what it waits for. While it is paused on that reason, an ordinary message MUST NOT resume it;
only an answer that plainly clears the named wait may. A pause MUST stop automatic continuation.

#### Scenario: A goal waits for an answer

- **WHEN** the agent needs the person's decision before continuing
- **THEN** the goal is paused with a reason naming the decision it waits for
- **AND** automatic continuation stops

#### Scenario: A question the agent asked names the wait

- **WHEN** the agent puts a question to the reader while a goal is active
- **THEN** the goal is paused with a reason naming that question
- **AND** the answer to that question makes the goal active again, naming the question it cleared

#### Scenario: The person refuses the question

- **WHEN** a question the agent asked ends with no answer - a refusal, a decline, or a result that carries no answer
- **THEN** the goal stays paused with that question named as the wait
- **AND** the system states that the wait is not cleared

#### Scenario: An unrelated message arrives during that pause

- **WHEN** the person sends a message that does not answer the named wait
- **THEN** the goal stays paused
- **AND** no continuation turn is issued for it

### Requirement: Continue an active goal when the agent goes idle

When a conversation becomes idle while a goal is active, the system MUST decide whether to issue one
continuation turn for that goal, and MUST say in the conversation that it is continuing on its own. The system
MUST NOT stop a goal on an automatic progress limit or turn limit: only a reader act, a closure act, an
aborted run or a limit a person set stops one.

#### Scenario: An active goal continues after the agent stops

- **WHEN** the agent has nothing left to do and the focused goal is active
- **THEN** one continuation turn is issued for that goal
- **AND** the conversation is told the system is continuing the goal itself

#### Scenario: No automatic limit stops an active goal

- **WHEN** continuation turns repeat while no person has set a limit
- **THEN** one continuation turn is issued at each idle boundary and no pause reason is recorded

#### Scenario: A limit a person set runs out

- **WHEN** a limit a person set is spent while the goal is still open
- **THEN** a wrap-up turn names what remains unfinished, and the system issues no further work turn
- **AND** the goal is paused with that reason rather than continued

### Requirement: Keep the goal across a restart and across compaction

Goal state and goal events MUST be written durably so a restarted process restores the same goal, status,
revision and focus, and MUST NOT lose a goal because a conversation was summarized. The goal's state MUST be
presented to the agent at the start of each of its turns rather than relying on anything a harness plugin
supplies.

#### Scenario: The process restarts while a goal is open

- **WHEN** this daemon restarts while a goal is active or paused
- **THEN** the restored conversation reports the same goal with its status and focus
- **AND** its closure history is still readable

#### Scenario: A long conversation is summarized

- **WHEN** the conversation's context is compacted while a goal is open
- **THEN** the next agent turn is given the goal's state
- **AND** the goal is neither dropped nor silently rewritten

### Requirement: Keep a goal honest about a read-only working mode

A goal created while the agent is working read-only MUST stay paused, and automatic continuation MUST NOT
escape that mode or change which agent is working.

#### Scenario: A goal is made while drafting only

- **WHEN** a goal is created while the agent may not modify anything
- **THEN** the goal is held paused
- **AND** no continuation turn runs with modification rights
