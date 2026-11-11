# Spec Delta

## Purpose

Ensures that the agent's final response always reaches the Telegram chat and that
every block accumulated during a run is persisted before the final answer is emitted.

## MODIFIED Requirements

### Requirement: Notify final agent response
The system SHALL deliver the final agent response to the chat with notifications enabled.

#### Scenario: Final answer notifies
- **WHEN** the agent produces a final response
- **THEN** the system delivers the final response with notifications enabled

#### Scenario: Final answer delivered without accumulated text
- **WHEN** the agent produces a final response but no streamable text was accumulated during the run
- **THEN** the system delivers the final response using the session's last assistant text

#### Scenario: Final answer delivered as persisted message
- **WHEN** the agent produces a final response
- **THEN** the system delivers the final response through the persisted rich-message send path rather than only an ephemeral draft edit

## ADDED Requirements

### Requirement: Finalise accumulated run blocks
The system SHALL finalise and persist thinking and tool-action blocks accumulated during a run before delivering the final agent response.

#### Scenario: Accumulated blocks finalised before final answer
- **WHEN** a run finalises with accumulated thinking or tool-action blocks
- **THEN** the system finalises those blocks as delivered content before emitting the final agent response
