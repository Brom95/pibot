# Spec

## Purpose

The system SHALL reuse a single long-lived `pi` process across runs for a chat,
so resuming a session that was left running (detached) continues on the same
process without a second tap, restarting it only after it has died.

## ADDED Requirements

### Requirement: Resume a detached session on the next prompt

The system SHALL reuse a detached process for a chat when it is still valid for
the requested directory and session, instead of spawning a fresh process.

#### Scenario: Prompt resumes the detached process

- **WHEN** a chat has a detached process within its idle window and a prompt is
  sent for a matching directory and session
- **THEN** the system resumes the detached process on the next prompt instead of
  spawning a fresh one

#### Scenario: Wrong session falls back to spawn

- **WHEN** a detached process exists but is on a different session than the
  requested one
- **THEN** the system discards that process and spawns a fresh one

### Requirement: Restart transparently after a death

The system SHALL not surface a resume error when the process it would reuse has
already died; it restarts quietly.

#### Scenario: Dead detached process restarts silently

- **WHEN** the detached process for a chat has exited before the next prompt
- **THEN** the system spawns a fresh process without reporting a resume error to
  the user

### Requirement: Keep a dead detached process from being reused

The system SHALL remove a detached process from the detached registry when it
exits, so a later lookup never promotes a dead process.

#### Scenario: Death removes the detached process

- **WHEN** a detached process exits
- **THEN** the system removes it from the detached registry
