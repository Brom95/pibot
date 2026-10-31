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

### Requirement: Reconcile unfinished runs at startup by driving the agent, not the chat

The system SHALL reconcile unfinished ledger records when the daemon starts, without waiting for a new
user message, and SHALL NOT send a restart or interruption message to the chat. What the ledger holds
about the unfinished run is given to the agent instead. A run that cannot be continued is recorded and
never completed by invention.

#### Scenario: Reconciliation starts the continuation on its own

- **WHEN** the daemon starts with an unfinished run in the ledger
- **THEN** the bridge resumes that run's session and prompts the agent without waiting for the chat to
say anything

#### Scenario: No bridge message about the restart reaches the chat

- **WHEN** the daemon reconciles an interrupted run
- **THEN** the chat receives no restart line, no interruption line, and no copy of the run's partial
content

#### Scenario: An unrecoverable run is recorded rather than narrated

- **WHEN** an interrupted run cannot be continued — its session cannot be reopened, or it was already
resumed once
- **THEN** the ledger and the journal record why, and the chat receives no message about it

#### Scenario: A drained restart reconciles nothing

- **WHEN** the daemon starts after a restart whose run finished and delivered its answer
- **THEN** no session is resumed and no message is sent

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
- **THEN** the system does not attempt a second resume and records the run as abandoned without writing
to the chat

### Requirement: Hand the interrupted run's facts to the agent that resumes it

When a run is continued, the system SHALL hand the agent the recorded facts of the interruption — the
cut, its kind and time, what was kept of the unfinished answer, and the session it belonged to — and
that handover SHALL be what starts the continuation. The handover SHALL be sent at most once per run and
never to an agent whose run survived a drain. Prompt wording and any message the agent puts in the chat
are the agent's to compose, not the system's.

#### Scenario: The handover is what starts the continuation

- **WHEN** the bridge continues a session whose run was interrupted
- **THEN** one handover carries the restart fact, the kept tail of what the agent had already written, and
the requirement to establish the current state first, and it starts the run

#### Scenario: A drained run's agent is not told it restarted

- **WHEN** a restart drained and the agent finished and delivered its answer
- **THEN** the agent receives no restart notice

#### Scenario: The system composes no message for the chat

- **WHEN** a continued agent writes about the interruption
- **THEN** what the chat receives is the agent's own composition, and no system-composed restart text
appears in the chat

#### Scenario: The handover is not the user's prompt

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

### Requirement: Keep the resume mechanism independent of which agent runs

The system SHALL carry the ledger, the interrupted-run reconciliation, and the limits on how often a run
may be continued in the bridge, and reach the agent only through the harness adapter boundary. The system
SHALL treat the recorded session reference as opaque, SHALL NOT depend on any one agent's commands,
transcript format, or vocabulary, and an adapter that cannot reopen a recorded session SHALL be handled
as one that cannot continue a run.

#### Scenario: An adapter that can reopen is the only thing an agent must provide

- **WHEN** a harness adapter provides the resume capability over a recorded session reference
- **THEN** the ledger, the reconciliation and the one-attempt limit drive the continuation unchanged

#### Scenario: An adapter that cannot reopen degrades without breaking the ledger

- **WHEN** the harness behind the bridge cannot reopen a recorded session
- **THEN** the run is recorded as unresumable with its reason and the ledger stays usable for every other
run

#### Scenario: The bridge never interprets the agent's storage

- **WHEN** the bridge stores or returns a session reference
- **THEN** it neither parses its format nor acts on any agent-specific command name or transcript layout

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
restart SHALL stay silent in the chat: what makes an interrupted run visible is the resumed agent's own
continued work, not a bridge message.

#### Scenario: Dead detached process restarts silently

- **WHEN** the detached process for a chat has exited before the next prompt
- **THEN** the system spawns a fresh process without reporting a resume error to the user

#### Scenario: A quiet restart stays quiet

- **WHEN** the daemon starts with no unfinished run in the ledger
- **THEN** no restart message is sent to any chat

#### Scenario: An interrupted run appears as continued work

- **WHEN** the daemon starts with a run interrupted in the ledger
- **THEN** the chat sees the agent working on that run again, and no bridge message about the restart
