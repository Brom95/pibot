# Spec Delta

## Purpose

Goal state has to be visible where the person is: in the conversation, with controls that keep working while
the agent is mid-run, and without displacing what the conversation is already carrying.

## ADDED Requirements

### Requirement: Show the goal on the agent's messages

While a goal is open, the system MUST carry its indicator on the agent's messages in the conversation: the
objective in short form, the status, and — when the goal carries a budget or a pause reason — that value too.
The indicator MUST NOT replace the agent's own words and MUST NOT appear when no goal is open.

#### Scenario: An agent message goes out while a goal is active

- **WHEN** the agent sends a message while the focused goal is active
- **THEN** the message carries the goal indicator naming the objective and the status
- **AND** the agent's text is unchanged by the indicator

#### Scenario: No goal is open

- **WHEN** the agent sends a message and no goal exists for this conversation
- **THEN** no goal indicator is shown

### Requirement: Offer goal controls that work while a run is standing

Goal controls MUST be answerable while a run of the same conversation is in flight: pressing one is resolved
on the working side that a prompt handoff cannot occupy, and a control press is never the reason a run stops
receiving its answer. A control whose answer arrives after the goal moved on MUST say so instead of acting on
a stale state.

#### Scenario: A goal control is pressed during a run

- **WHEN** a run is in flight and the person presses a control on the focused goal
- **THEN** the press is resolved and its message is rewritten while that run is still standing
- **AND** the goal state moves on the press

#### Scenario: The answer arrives late

- **WHEN** a press arrives after the goal it was aimed at was closed or replaced
- **THEN** the control says the goal it referred to no longer stands
- **AND** no stale goal is resumed or overwritten

### Requirement: Report goal state changes as their own blocks

A goal state change MUST reach the conversation as its own report block in the agent's message stream, beside
the reports the system already carries, so a pause, a continuation, a budget wrap-up and a closure are each
readable as separate facts rather than mixed into the agent's prose.

#### Scenario: A goal is paused and later continued

- **WHEN** the focused goal is paused and then continued
- **THEN** each of those changes appears as its own block in the conversation
- **AND** the blocks name the reason the system gave for each change

### Requirement: Never let goal traffic displace a question or a run's answer

Goal indicator and goal report traffic MUST NOT occupy the place a question or a run's answer holds in the
conversation: a question stays open with its controls intact, and a run's answer is neither overwritten nor
cut short by goal traffic.

#### Scenario: A goal event happens while a question is open

- **WHEN** a question is open with its controls and a goal state change is reported
- **THEN** the question keeps its controls and stays open
- **AND** the goal report is delivered as its own block
