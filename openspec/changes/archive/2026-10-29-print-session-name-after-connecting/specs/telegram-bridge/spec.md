# Spec Delta

## ADDED Requirements

### Requirement: Print session name after connecting to session
The system SHALL print the session label (format: `🕐 <time> — <first message>`) as a new message when a user connects to a session through Telegram, either by continuing the "last working session" from the main screen or after choosing a session from the projects screen.

#### Scenario: Print session label after connecting via projects screen
- **WHEN** a user taps a session button on the projects screen and the session is opened
- **THEN** the system sends a new message containing the session label after the QA summary

#### Scenario: Print session label after connecting via last working session
- **WHEN** a user taps the "Last working session" button on the main screen and the session is opened
- **THEN** the system sends a new message containing the session label

### Requirement: Report session connection error in English
The system SHALL report session connection errors in English.

#### Scenario: Session determination error message is in English
- **WHEN** a session cannot be determined from a callback
- **THEN** the system replies with an English error message: "Could not determine session. Select a session from the list."

## MODIFIED Requirements

### Requirement: Start session through Telegram start screen
The system SHALL support starting an agent session through a start-screen inline keyboard in Telegram.

#### Scenario: Start session via start screen launch button
- **WHEN** user taps a launch button on the Telegram start screen
- **THEN** the system starts a new agent session or attaches to the appropriate session

#### Scenario: Start session via projects button
- **WHEN** user taps the Projects button on the Telegram start screen
- **THEN** the system opens the project selector

#### Scenario: Start session via last working session button
- **WHEN** user taps the Last working session button on the Telegram start screen
- **THEN** the system starts or attaches to the last working session and prints the session name
