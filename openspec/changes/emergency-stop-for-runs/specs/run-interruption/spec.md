# Spec Delta

## Purpose

Defines what a stop command means for a run in flight: how fast it takes effect, what it promises, and what it reports.

## ADDED Requirements

### Requirement: A stop command reaches a busy chat

The system SHALL recognise a stop request before the handling that belongs to the run in progress, so that a chat which is streaming can interrupt that run instead of queueing the stop behind it.

#### Scenario: Stop arrives while a run streams

- **WHEN** a user sends a stop request while the chat is receiving a run answer
- **THEN** the request reaches the interruption path in the same handling pass, and the run in progress is the thing being stopped

### Requirement: Emergency controls cut without spending the window

The system SHALL offer a reboot control that ends the run in flight and requests the process be replaced without a grace phase and without waiting for that run's delivery, and SHALL say in one line what was cut and that the process is being replaced.

#### Scenario: Reboot issued while a run streams

- **WHEN** a user sends a reboot request while the chat is receiving a run answer
- **THEN** the run is given up on in that handling pass rather than at the end of a wait window, its record is closed as cut, and the process replacement is requested
- **AND** the chat receives the one line naming what was cut before the process goes

#### Scenario: Reboot asked of a process that cannot be replaced

- **WHEN** a reboot request arrives in a process the composition root did not declare restartable
- **THEN** the request is refused with the reason the restart door itself gives, and no run is ended on the way to a restart that will not happen

#### Scenario: A held restart and an emergency reboot are different requests

- **WHEN** one chat asks for a held restart while another asks for an emergency reboot, both with runs in flight
- **THEN** the held restart waits its window and may still deliver its answer, while the emergency reboot cuts at once, and neither request changes how the other is handled

### Requirement: A stop reports what it did

The system SHALL answer a stop request with one line stating what was stopped and what is still in flight, and SHALL NOT state that a run ended when the agent program has only been asked to stop.

#### Scenario: The agent is mid-step

- **WHEN** a stop request is accepted while the agent program is mid-step
- **THEN** the chat says the stop was requested and names what is still in flight, rather than claiming the run is finished

#### Scenario: Nothing is running

- **WHEN** a stop request arrives for a chat with no run in progress
- **THEN** the chat is told that plainly, and no run is claimed to have been stopped
