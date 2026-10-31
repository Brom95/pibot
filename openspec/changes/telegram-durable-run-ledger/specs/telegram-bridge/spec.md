## ADDED Requirements

### Requirement: Keep a durable record of every run

The system SHALL record each run in a durable ledger keyed by a run identifier, written before the
agent receives the prompt, snapshotted as the run accumulates answer content, and updated when the
answer is delivered. The record SHALL carry the chat, the agent session file, the accumulated content,
and the identity of the delivered Telegram message. The ledger reader SHALL tolerate a record torn by
a crash at the end of the file.

#### Scenario: A run is recorded before it starts

- **WHEN** a prompt is about to be handed to the agent
- **THEN** the ledger holds a record for that run with its identifier, chat and session file

#### Scenario: Accumulated content survives a kill

- **WHEN** a run has accumulated answer content and the process is killed
- **THEN** the persisted ledger still holds that content

#### Scenario: A delivered answer is recorded by message identity

- **WHEN** the final answer is sent to Telegram
- **THEN** the ledger records the delivered message identity before the run is marked finished

#### Scenario: A torn tail does not lose the ledger

- **WHEN** the last record in the ledger was cut mid-write by a crash
- **THEN** the system reads the intact records and ignores the torn one

### Requirement: Announce an interrupted run when the agent cannot be informed

The system SHALL, at startup, mark unfinished ledger records as interrupted and deliver their persisted
content without notification. The notifying line for the chat is the fallback for the cases where no
agent could be informed: the resume was already attempted, the resume was refused or failed, or no
session can be reopened. The system SHALL NOT claim a result it does not have.

#### Scenario: An interrupted run with no resumable agent is announced

- **WHEN** the daemon starts, the ledger holds a run that was never finished, and its agent cannot be
informed
- **THEN** that chat receives the persisted content silently and one notifying interruption line

#### Scenario: An informed agent replaces the boilerplate line

- **WHEN** the daemon starts and the interrupted run's agent is resumed and informed
- **THEN** the chat receives the agent's own continuation, not the fallback interruption line

#### Scenario: A drained restart announces nothing

- **WHEN** the daemon starts after a restart whose run finished and delivered its answer
- **THEN** the chat receives no interruption announcement

#### Scenario: A chat with no unfinished run is untouched

- **WHEN** the daemon starts and the ledger holds no unfinished run for a chat
- **THEN** the system sends nothing to that chat

### Requirement: Resume an interrupted run at most once

The system SHALL continue an interrupted run at most once, by binding the chat to the session file
recorded for that run and sending a continuation prompt that instructs the agent to establish the
current state before performing any side effect. The system SHALL NOT send the original prompt again,
and SHALL NOT resume a run whose record already shows a resume attempt.

#### Scenario: Resume reuses the recorded transcript

- **WHEN** an interrupted run is resumed
- **THEN** the agent continues in the session file recorded for that run, carrying what it had already
done, and its first new context entry is the bridge notice rather than an assumption

#### Scenario: The original prompt is not replayed

- **WHEN** an interrupted run is resumed
- **THEN** the prompt the interrupted run received is not queued or sent again

#### Scenario: A resumed run is not resumed again

- **WHEN** the daemon restarts again after a resume attempt was already recorded
- **THEN** the system announces the interruption and does not attempt a second resume

### Requirement: Tell the agent that its session was restarted

The system SHALL tell a resumed agent, in its own session and under a bridge prefix, that its run was
interrupted rather than finished and that it must establish the current state before any side effect.
The notice SHALL be sent at most once per run and never to an agent whose run survived a drain.

#### Scenario: A resumed agent is informed before it continues

- **WHEN** the bridge resumes a session whose run was interrupted
- **THEN** the agent receives the bridge-prefixed notice, and any continuation instruction arrives
after it

#### Scenario: A drained run's agent is not told it restarted

- **WHEN** a restart drained and the agent finished and delivered its answer
- **THEN** the agent receives no restart notice

#### Scenario: The notice is not the user's prompt

- **WHEN** the bridge informs the agent
- **THEN** the notice contains no copy of the prompt the interrupted run received and asserts no
conclusion about the unfinished work

#### Scenario: The notice names what the agent must do first

- **WHEN** the agent reads the notice
- **THEN** it is told to establish what is already done — its own last messages, the state it changed,
the work left unfinished — before performing any side effect

#### Scenario: A second restart does not repeat the notice

- **WHEN** the daemon restarts again after a notice was already recorded as sent
- **THEN** the agent is not notified a second time for the same run

## MODIFIED Requirements

### Requirement: Do not re-queue prompts in flight at death

The system SHALL not queue a prompt that was in flight when the process died, because the dead process
cannot run it and the interruption record covers delivery. A continuation of an interrupted run is a
new prompt into the recorded transcript and is not a re-queued copy of that prompt.

#### Scenario: In-flight prompt not re-queued

- **WHEN** a prompt is sent and the process has already died
- **THEN** the system does not append the prompt to the pending queue

#### Scenario: Continuation is not a replay

- **WHEN** an interrupted run is continued after a restart
- **THEN** the continuation is a new prompt into the recorded session transcript, not the queued
original prompt

### Requirement: Restart transparently after a death

The system SHALL not surface a resume error when the process it would reuse has already died, and a
restart with no unfinished run SHALL stay silent. A restart that finds a run interrupted SHALL
announce that run instead of staying silent about it.

#### Scenario: Dead detached process restarts silently

- **WHEN** the detached process for a chat has exited before the next prompt
- **THEN** the system spawns a fresh process without reporting a resume error to the user

#### Scenario: A quiet restart stays quiet

- **WHEN** the daemon starts with no unfinished run in the ledger
- **THEN** no restart message is sent to any chat

#### Scenario: An unfinished run is not hidden by silence

- **WHEN** the daemon starts with a run interrupted in the ledger
- **THEN** that run is announced even though the restart itself succeeded
