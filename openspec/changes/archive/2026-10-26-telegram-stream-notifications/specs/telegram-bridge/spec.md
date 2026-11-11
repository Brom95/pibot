# Spec Delta

## MODIFIED Requirements

### Requirement: Deliver silent agent thinking
The system SHALL deliver agent thinking without user notifications, and interim tool-action blocks without user notifications.

#### Scenario: Deliver silent thinking
- **WHEN** the agent produces thinking
- **THEN** the system delivers the thinking with notifications disabled

#### Scenario: Deliver silent tool action during run
- **WHEN** the agent produces a tool action during a run
- **THEN** the system delivers the tool action with notifications disabled

## ADDED Requirements

### Requirement: Notify final agent response
The system SHALL deliver the final agent response to the chat with notifications enabled.

#### Scenario: Final answer notifies
- **WHEN** the agent produces a final response
- **THEN** the system delivers the final response with notifications enabled
