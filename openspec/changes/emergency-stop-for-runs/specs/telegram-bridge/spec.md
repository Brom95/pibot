# Spec delta: telegram-bridge

## Purpose

A run reports its end in one of two grammars the centre already speaks — its answer, or its failure. The
ledger is the fact a starting process reads, and it must not keep an entry for a run that has no future.

## MODIFIED Requirements

### Requirement: Keep the two facts a restart needs

The system SHALL record, before a prompt reaches the agent, that a session is running a run that has not
yet reported its end, carrying the chat it belongs to and when it started, and SHALL record the identity
of the last message it delivered to that chat. The system SHALL NOT keep answer content, prompt text or
run history in this ledger: the outcome of a run is reconciled against the session history the agent
owns. A run that reported its end SHALL leave no open entry, whichever of the two endings it reported —
the run's answer, or the run's failure — and a cut the agent did not acknowledge SHALL leave the entry
standing, because the bridge has not heard that the run ended. A drain that gives up on such a conversation
SHALL release its entry only after the chat has been told, and SHALL release it where a starting process
reads that release, because an entry left open is not a memory of what happened but a wait the next process
inherits.

#### Scenario: An open session is recorded before the agent gets the prompt

- **WHEN** a prompt is about to be handed to the agent
- **THEN** the ledger holds an entry for the session that will run it, naming the chat

#### Scenario: The last delivered message survives the process that sent it

- **WHEN** a message was delivered to a chat and the process that sent it no longer exists
- **THEN** a starting process reads the identity of the last message delivered to that chat

#### Scenario: A settled run leaves nothing to reconcile

- **WHEN** a run reports its end
- **THEN** the ledger holds no open entry for that session

#### Scenario: A run that failed settles its entry as a run that answered does

- **WHEN** a run reports its end as a failure, including the failure a stop produced
- **THEN** the ledger holds no open entry for that session, and no later drain counts that chat among the
  runs it is standing still for

#### Scenario: A cut the agent did not acknowledge leaves the entry standing

- **WHEN** the bridge cut a run and the agent never acknowledged the cut
- **THEN** the ledger still holds the open entry, and it is the drain's give-up that lets go of it, with a
  line to the chat naming the wait it gave up on

#### Scenario: The ledger holds no answer content

- **WHEN** the ledger is written
- **THEN** it holds neither answer text nor prompt text nor the history of the run

#### Scenario: A give-up's release outlives the process that decided it

- **WHEN** a drain gives up on a conversation and the notice reaches its chat
- **THEN** the durable run record holds no open entry for that session, and the process that starts next
  does not stand still for a run it was told about

#### Scenario: A conversation the notice never reached keeps its entry

- **WHEN** a drain gave up on a conversation and the notice could not be delivered to its chat
- **THEN** the open entry stands, so the process that starts next has the run left both announced and
  reconciled by somebody, rather than neither
