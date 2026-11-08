# prompt-steering Specification Delta

## ADDED Requirements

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
