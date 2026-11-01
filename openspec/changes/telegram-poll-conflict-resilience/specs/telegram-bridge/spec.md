## ADDED Requirements

### Requirement: The bridge survives a Telegram poll failure

The system SHALL treat a failed `getUpdates` poll as a transient condition: the bridge stays
running, the poll is retried after a bounded wait, and the poll loop is ended only by a drain or by
a cancelled shutdown. The reason reported for a conflict names the collision with another consumer
of the same bot.

#### Scenario: A conflict with another consumer does not end the bridge

- **WHEN** Telegram answers a poll with 409 Conflict because another consumer of the same bot is
  polling it
- **THEN** the bridge stays up, logs that another consumer is polling this bot and what to check for,
  waits, and polls again

#### Scenario: A poll failure is followed by another poll

- **WHEN** a poll fails for a transient reason while the bridge is not draining
- **THEN** the bridge waits no longer than its retry ceiling and polls again from the offset it
  already reached, without consuming again what it had acknowledged

#### Scenario: Shutdown remains a clean stop

- **WHEN** a poll fails after a shutdown has been requested or while the shutdown context is
  cancelled
- **THEN** the poll loop stops waiting, returns without an error, and does not retry

#### Scenario: The reason the bridge ended is stated rather than dumped

- **WHEN** the bridge ends because of a failure it could not recover from
- **THEN** the process logs the reason and exits with a failing status, without a goroutine dump

#### Scenario: A menu that could not be set at startup does not refuse to run

- **WHEN** setting the bot's command menu fails at startup
- **THEN** the failure is logged and the bridge polls anyway
