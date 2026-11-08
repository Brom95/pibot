# prompt-steering Specification

## Purpose
The system delivers prompts to the agent reliably: when a prompt cannot be
handed to the agent immediately, the system holds it and delivers it once the
agent is available, instead of dropping it or returning an immediate error.

## Requirements

### Requirement: Queue a prompt when the agent is busy
The system SHALL deliver an incoming prompt to the agent for that chat's run when a run is already going, so
the agent reads it before it decides its next step. The system queues the prompt only where joining the run is
refused, where the message is consumed by something other than the agent, where no run is going, or where the
delivery itself failed; a queued prompt is delivered when the current run completes.

#### Scenario: Prompt joins the run in flight
- **WHEN** a prompt arrives while the chat's agent is running and the agent takes steering
- **THEN** the system hands the prompt to that run as steering, and the agent reads it before its next model
  request

#### Scenario: Prompt queued while agent runs
- **WHEN** a prompt arrives while the chat's agent is running and joining the run is refused or its send fails
- **THEN** the system appends the prompt to the per-chat queue and delivers it when the run completes

#### Scenario: No run is going
- **WHEN** a prompt arrives and the chat's agent is idle
- **THEN** the system starts a run with the prompt and queues nothing

#### Scenario: Something other than the agent takes the message
- **WHEN** a prompt handed to the running agent as steering comes back reported as consumed by a handler of
  the agent's own kernel
- **THEN** the system queues the prompt and delivers it when the run completes, rather than treating an
  accepted send as the agent having read the reader's words

### Requirement: Queue a prompt when the send fails
The system SHALL queue an incoming prompt when the attempt to send it to the
agent fails for any reason.

#### Scenario: Prompt queued on send failure
- **WHEN** a prompt cannot be delivered to the agent (for example the send
  returns an error)
- **THEN** the system keeps the prompt in the queue instead of reporting an
  error to the user

### Requirement: Deliver queued prompts when the agent is ready
The system SHALL deliver queued prompts to the agent in order as it becomes available, and SHALL say in the
run's own status what became of the reader's last message: delivered into the run, or waiting for it.

#### Scenario: Queued prompt delivered after agent settles
- **WHEN** the agent settles and there is a queued prompt
- **THEN** the system sends the queued prompt to the agent

#### Scenario: The reader is not left guessing
- **WHEN** a prompt of the reader joined the run in flight rather than waiting
- **THEN** the run's status names that his words joined the run, and no separate message is sent about it

### Requirement: Never drop a prompt
The system SHALL retain queued prompts until they are delivered; a queued prompt
is only removed after it has been successfully sent to the agent.

#### Scenario: Prompt survives until delivered
- **WHEN** a prompt is queued and the agent later becomes available
- **THEN** the system sends every queued prompt exactly once and does not lose
  any

### Requirement: The agent reads a steered message before it decides its next step
The system SHALL deliver steering to the agent no later than the boundary the agent itself offers between
finishing one step's work and deciding the next, and SHALL report in the run's record where the message landed
when that boundary never came.

#### Scenario: A long run receives the reader's words mid-run
- **WHEN** a run is going and the reader sends text the agent has to see
- **THEN** the agent holds that text before its next model request, and the run's record carries the fact that
  it was delivered mid-run

#### Scenario: The run ends before the boundary arrives
- **WHEN** the run ends while a steered message has not been read
- **THEN** the message is not lost: the system delivers it as the next thing the agent reads, and the record
  says it arrived after the boundary was asked for
