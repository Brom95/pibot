# Spec Delta

## MODIFIED Requirements

### Requirement: Detach session through Telegram
The system SHALL return Telegram chat routing to the session list after a session detach, and the manager SHALL keep the detached session alive until the agent settles.

#### Scenario: Detach session through Telegram
- **WHEN** user detaches from a session through Telegram
- **THEN** the system stops routing prompts to that session
