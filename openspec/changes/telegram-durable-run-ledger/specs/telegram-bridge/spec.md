## ADDED Requirements

### Requirement: Keep the two facts a restart needs

The system SHALL record, before a prompt reaches the agent, that a session is running a run that has not
yet reported its end, carrying the chat it belongs to and when it started, and SHALL record the identity
of the last message it delivered to that chat. The system SHALL NOT keep answer content, prompt text or
run history in this ledger: the outcome of a run is reconciled against the session history the agent
owns. A run that reported its end SHALL leave no open entry.

#### Scenario: An open session is recorded before the agent gets the prompt

- **WHEN** a prompt is about to be handed to the agent
- **THEN** the ledger holds an entry for the session that will run it, naming the chat

#### Scenario: The last delivered message survives the process that sent it

- **WHEN** a message was delivered to a chat and the process that sent it no longer exists
- **THEN** a starting process reads the identity of the last message delivered to that chat

#### Scenario: A settled run leaves nothing to reconcile

- **WHEN** a run reports its end
- **THEN** the ledger holds no open entry for that session

#### Scenario: The ledger holds no answer content

- **WHEN** the ledger is written
- **THEN** it holds neither answer text nor prompt text nor the history of the run

### Requirement: The ledger is one document replaced atomically

The system SHALL write the ledger as one whole document, made durable by writing a temporary file,
flushing it, renaming it over the ledger and flushing the directory, so that a process killed while
writing leaves either the previous complete document or the new one.

#### Scenario: A crash mid-write leaves a complete document

- **WHEN** the process is killed while the ledger is being written
- **THEN** the ledger file is either the previous complete document or the new one, and it parses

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

### Requirement: Bound resume attempts the way a supervisor bounds restarts

The system SHALL bound resume attempts per chat the way a supervisor bounds restarts: a small burst of
attempts, each scheduled later than the previous, and a budget that is forgotten once a run of that chat
has settled. Once the burst is spent the system SHALL stop attempting to resume and SHALL say once in
the chat that it stopped, rather than restarting the same session without end or leaving the chat to
wonder whether anything is still coming.

#### Scenario: A resumed run that is unfinished again waits longer

- **WHEN** a run that was resumed is found unfinished again
- **THEN** the next attempt is scheduled later than the previous one

#### Scenario: A settled run restores the budget

- **WHEN** a run of that chat reports its end
- **THEN** the chat's spent attempts and its waiting are forgotten

#### Scenario: A spent burst is stated rather than retried

- **WHEN** a chat has used every attempt its burst allows
- **THEN** the bridge resumes it no further and says once, in the chat and in the ledger, that it
  stopped, naming the reason it stopped for

#### Scenario: Silence holds only while the bridge still means to continue

- **WHEN** an attempt was refused and the bridge intends to make another one
- **THEN** the chat receives nothing about that refusal, because a continued run is still coming

#### Scenario: An accepted resume is left to work

- **WHEN** the harness has accepted the return to the recorded session
- **THEN** the bridge makes no further attempt while that run works, and the continued run itself is
  recorded as unfinished so that its own end settles it and its death is reconciled by a later start

### Requirement: Tell a resumed agent only that it was restarted

When the system continues an interrupted run, the manager SHALL tell that agent only that its session was
restarted, and that message SHALL be what reopens the run's session for it. It SHALL be sent at most once
per run, never to an agent whose run survived a drain, and SHALL NOT carry the unfinished answer's content,
instructions about how to resume, or any copy of the interrupted prompt. The system keeps the facts of the
interruption for its own record and does not relay them.

#### Scenario: The notice is one fact and nothing beside it

- **WHEN** the manager informs a resumed agent
- **THEN** the agent is told its session was restarted, and is given no unfinished content, no instruction
about how to proceed, and no account of why the previous run ended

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

#### Scenario: The agent works the rest out from its own transcript

- **WHEN** a resumed agent decides what to do
- **THEN** it decides from the reopened session it already had; the system neither supplied that history nor
directed the decision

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
restart SHALL stay silent in the chat while a continued run is still coming: what makes an interrupted
run visible is the resumed agent's own continued work, not a bridge message. The one moment the bridge
speaks for a run is the moment it gives up on that run.

#### Scenario: Dead detached process restarts silently

- **WHEN** the detached process for a chat has exited before the next prompt
- **THEN** the system spawns a fresh process without reporting a resume error to the user

#### Scenario: A quiet restart stays quiet

- **WHEN** the daemon starts with no unfinished run in the ledger
- **THEN** no restart message is sent to any chat

#### Scenario: An interrupted run appears as continued work

- **WHEN** the daemon starts with a run interrupted in the ledger
- **THEN** the chat sees the agent working on that run again, and no bridge message about the restart
