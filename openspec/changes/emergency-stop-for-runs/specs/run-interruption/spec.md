# Spec Delta

## Purpose

Defines what a stop command means for a run in flight: how fast it takes effect, what it promises, and what it reports.

## ADDED Requirements

### Requirement: A stop command reaches a busy chat

The system SHALL recognise a stop request before the handling that belongs to the run in progress, so that a chat which is streaming can interrupt that run instead of queueing the stop behind it.

#### Scenario: Stop arrives while a run streams

- **WHEN** a user sends a stop request while the chat is receiving a run answer
- **THEN** the request reaches the interruption path in the same handling pass, and the run in progress is the thing being stopped

### Requirement: A stop reports what it did

The system SHALL answer a stop request with one line stating what was stopped and what is still in flight, and SHALL NOT state that a run ended when the agent program has only been asked to stop.

#### Scenario: The agent is mid-step

- **WHEN** a stop request is accepted while the agent program is mid-step
- **THEN** the chat says the stop was requested and names what is still in flight, rather than claiming the run is finished

#### Scenario: Nothing is running

- **WHEN** a stop request arrives for a chat with no run in progress
- **THEN** the chat is told that plainly, and no run is claimed to have been stopped
