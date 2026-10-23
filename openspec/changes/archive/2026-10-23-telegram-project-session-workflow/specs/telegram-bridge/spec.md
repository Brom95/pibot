# Spec Delta

## MODIFIED Requirements

### Requirement: Detach session through Telegram
The system SHALL return Telegram chat routing to the session list after a session detach, and the manager SHALL keep the detached session alive until the agent settles.

#### Scenario: Detach session through Telegram
- **WHEN** user detaches from a session through Telegram
- **THEN** the system stops routing prompts to that session

### Requirement: Telegram first-contact allowlist
The system SHALL treat the first Telegram user that initiates a private conversation as the sole allowed user, and SHALL accept Telegram requests only from that user thereafter.

#### Scenario: First contact registers allowed user
- **WHEN** a Telegram user sends a private message while no allowed user is configured
- **THEN** the system SHALL record the user's ID as the allowed user
- **AND** the system SHALL accept the request from that user
- **AND** the system SHALL reject requests from any other user
