# Spec Delta

## ADDED Requirements

### Requirement: Native draft stop button stops the run

The system SHALL treat Telegram's native "stop generation" action on a rich message draft as a stop request for the run that owns the draft: it SHALL parse the `stopped_message_generation` update and stop that run the same way the stop command stops it.

#### Scenario: Stop button press stops the agent run

- **WHEN** the user presses the stop button shown on a draft the bot sent with a stop control
- **THEN** the system stops the agent run for the chat that owns the draft and acknowledges the stop to the user

#### Scenario: Stop request is resolved through the draft when the reported chat is unusable

- **WHEN** a `stopped_message_generation` update arrives whose reported chat does not identify a chat with a run in flight
- **THEN** the system resolves the request from the draft it tracks for the run and stops that run instead of ignoring the request

#### Scenario: Stopped run keeps the content the user already saw

- **WHEN** a run is stopped while a draft still holds content the user has seen
- **THEN** the system delivers that content as a real message before the acknowledgement, so nothing already streamed is lost when the draft disappears

#### Scenario: A stopped run notifies once

- **WHEN** a run ends because the user stopped it
- **THEN** streamed content and any answer held for delivery arrive without notifications and the stop acknowledgement is the run's single notifying message

#### Scenario: Stop request for an unknown chat is ignored

- **WHEN** a stop request cannot be matched to any chat with a run or a tracked draft
- **THEN** the system leaves every run untouched and records that the request could not be resolved
