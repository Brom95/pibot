# Spec

## Purpose

The system SHALL present the bot's surface with native Telegram cues: inline
run-control buttons, emoji status indicators, and a compact status line, without
changing the underlying streaming, reliability, or process-reuse behaviour.

## ADDED Requirements

### Requirement: Provide inline run-control while running

The system SHALL offer an inline stop button while a run is in flight and remove
it on finalise.

#### Scenario: Stop button shown while running

- **WHEN** a run is in flight for a private chat
- **THEN** the system attaches an inline keyboard with a stop action to the
  streamed message

#### Scenario: Stop button removed on finalise

- **WHEN** a run finalises
- **THEN** the system removes the inline keyboard from the message

#### Scenario: Non-private chats have no button

- **WHEN** a run is in flight for a non-private chat
- **THEN** the system does not attach the inline button and `/stop` remains the
  control

### Requirement: Use emoji status cues

The system SHALL decorate status and section labels with emoji so their state is
legible at a glance.

#### Scenario: Status label carries an emoji

- **WHEN** the system shows a running, idle, or stopped state
- **THEN** the label is prefixed with an emoji indicating that state

### Requirement: Show a compact status line

The system SHALL answer `/status` with a single compact line combining state and
bound project.

#### Scenario: Compact status line

- **WHEN** the user requests status
- **THEN** the system replies with one line showing the state and the bound
  project (for example `⏳ running · /a/b`), or the state alone when no project
  is bound
