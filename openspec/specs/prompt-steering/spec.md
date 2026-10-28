# prompt-steering Specification

## Purpose
The system delivers prompts to the agent reliably: when a prompt cannot be
handed to the agent immediately, the system holds it and delivers it once the
agent is available, instead of dropping it or returning an immediate error.

## Requirements

### Requirement: Queue a prompt when the agent is busy
The system SHALL queue an incoming prompt when the agent for the chat is
already running.

#### Scenario: Prompt queued while agent runs
- **WHEN** a prompt arrives while the chat's agent is running
- **THEN** the system appends the prompt to a per-chat queue and delivers it
  when the current run completes

### Requirement: Queue a prompt when the send fails
The system SHALL queue an incoming prompt when the attempt to send it to the
agent fails for any reason.

#### Scenario: Prompt queued on send failure
- **WHEN** a prompt cannot be delivered to the agent (for example the send
  returns an error)
- **THEN** the system keeps the prompt in the queue instead of reporting an
  error to the user

### Requirement: Deliver queued prompts when the agent is ready
The system SHALL deliver queued prompts to the agent in order as it becomes
available.

#### Scenario: Queued prompt delivered after agent settles
- **WHEN** the agent settles and there is a queued prompt
- **THEN** the system sends the queued prompt to the agent

### Requirement: Never drop a prompt
The system SHALL retain queued prompts until they are delivered; a queued prompt
is only removed after it has been successfully sent to the agent.

#### Scenario: Prompt survives until delivered
- **WHEN** a prompt is queued and the agent later becomes available
- **THEN** the system sends every queued prompt exactly once and does not lose
  any
