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

The system SHALL deliver steering to the agent no later than the boundary the agent itself offers between finishing one step's work and deciding the next, and SHALL bring every reader text that waits at that boundary to the same boundary rather than spacing them over later ones. The system SHALL report in the run's record where the message landed and how long it waited for that boundary, including when that boundary never came.

#### Scenario: A long run receives the reader's words mid-run
- **WHEN** a run is going and the reader sends text the agent has to see
- **THEN** the agent holds that text before its next model request, and the run's record carries the fact that it was delivered mid-run

#### Scenario: The run ends before the boundary arrives
- **WHEN** the run ends while a steered message has not been read
- **THEN** the message is not lost: the system delivers it as the next thing the agent reads, and the record says it arrived after the boundary was asked for

#### Scenario: Reader texts waiting at one boundary share it
- **WHEN** the reader sends two or more texts while one step of a run is still going
- **THEN** the agent holds all of them before the same model request, and none of them waits for a boundary later than another's

#### Scenario: The wait for the boundary is named
- **WHEN** the agent reads a steered text at the boundary it waited for
- **THEN** the run's record carries the wait between the hand-over of that text and the boundary, and a reader asking afterwards can see which of his texts were read at which point

### Requirement: A prompt the agent handled does not hold the next one

The system SHALL treat the agent's answer to a prompt as the evidence of whether a run started. When that answer
says the prompt was handled without a run, the system SHALL end the running state that its own send raised, so the
chat is not held behind a run the agent never opened, and SHALL offer the queued prompts of that chat the way an
ended run offers them.

#### Scenario: A handled prompt leaves the chat idle

- **WHEN** the system sends a prompt and the agent answers that it handled it without starting a run
- **THEN** the system marks the chat not running, says in its own log which prompt it was and why, and sends no
  terminal event for a run that never existed

#### Scenario: The reader's next message reaches the agent

- **WHEN** a reader sends a message to a chat whose last prompt the agent handled without a run
- **THEN** the system delivers that message to the agent instead of queueing it behind a run

#### Scenario: A run that the agent started keeps its state

- **WHEN** the agent answers a prompt with a disposition other than handled, or answers without a disposition
- **THEN** the system keeps the running state until the run's own terminal event ends it, as it does today

#### Scenario: The queue is not stranded by a phantom run

- **WHEN** a prompt the agent handled came out of the per-chat queue
- **THEN** the system hands the next queued prompt of that chat over, the way it does after an ended run

### Requirement: A shutdown names the prompts its queues still hold

The system SHALL write to its log, before ending sessions at shutdown, the reader prompts each queue still holds,
since those prompts live only in the process being stopped and nothing delivers them afterwards.

#### Scenario: A queued prompt is lost with a name

- **WHEN** the system stops while a chat's queue holds reader prompts
- **THEN** the log names the chat, how many prompts it loses, and the first line of each prompt

#### Scenario: A queue that cannot be read is still named

- **WHEN** a prompt is being sent at the moment the system shuts down, so its queue cannot be read
- **THEN** the log names the chat and says the queue could not be read, rather than passing it over
