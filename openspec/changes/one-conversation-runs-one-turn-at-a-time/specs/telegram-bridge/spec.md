# telegram-bridge Specification Delta

## ADDED Requirements

### Requirement: A conversation carries one turn at a time

The system SHALL NOT run two turns of one conversation at once, whichever way each was opened - by the bridge, by
startup reconciliation, or by the agent's own session. The turn that came second SHALL wait, or be refused with a
reason the reader sees, and every turn the agent runs SHALL exist in the system's record of that conversation.

#### Scenario: A reader message meets a continuation the daemon started

- **WHEN** the daemon has resumed an unfinished run of a chat and the reader sends a message to that chat
- **THEN** the system does not open a second turn: the message waits in the chat queue, or the system says in the
  chat why it cannot be honoured now

#### Scenario: A turn the system did not open is impossible

- **WHEN** the agent runs a turn for a conversation
- **THEN** that conversation carries a record naming that a turn is open, so no later input can treat the chat as
  free while the turn is going

#### Scenario: A run left by a restart does not duplicate the work

- **WHEN** reconciliation drives the agent to continue a run the ledger found unfinished
- **THEN** the conversation is held as running while that continuation goes, and a message arriving in the same
  window joins the queue instead of starting work beside it
