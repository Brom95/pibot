# Spec Delta

## Purpose

What /start answers with and what the start screen's scenarios carry: the reply names the current
project instead of a command help list, and the Last working session button leaves the screen.

## MODIFIED Requirements

### Requirement: Provide Telegram bot commands

The system SHALL expose Telegram bot commands for session and project management.

#### Scenario: Start command

- **WHEN** user sends the /start command
- **THEN** the system replies with the start screen whose text names the current project of the chat

#### Scenario: Create session command

- **WHEN** user sends the /new command
- **THEN** the system starts a new agent session for the chat

#### Scenario: Start command reply after update reception fix

- **WHEN** the Telegram bot receives a /start update through polling
- **THEN** the system replies with the start screen whose text names the current project of the chat

#### Scenario: Bot processes polled updates

- **WHEN** the Telegram bot polls getUpdates and receives an update
- **THEN** the system processes the update and dispatches the supported command

### Requirement: Start session through Telegram start screen

The system SHALL support starting an agent session through a start-screen inline keyboard in Telegram.

#### Scenario: Start session via start screen launch button

- **WHEN** user taps a launch button on the Telegram start screen
- **THEN** the system starts a new agent session or attaches to the appropriate session

#### Scenario: Start session via projects button

- **WHEN** user taps the Projects button on the Telegram start screen
- **THEN** the system opens the project selector

#### Scenario: Start session via last working session button

- **WHEN** user taps the Last working session button on a start-screen keyboard drawn before the button left the screen
- **THEN** the system starts or attaches to the last working session and prints the session name
- **AND** a freshly drawn start screen carries no Last working session button
