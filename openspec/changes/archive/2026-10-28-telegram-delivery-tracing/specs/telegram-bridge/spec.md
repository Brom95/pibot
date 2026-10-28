# Spec Delta: telegram-bridge

## ADDED Requirements

### Requirement: Trace delivered prompts end to end

The system SHALL attach a correlation identifier to each prompt delivered from
a Telegram chat to the agent and SHALL emit delivery stage events under that
identifier, so a prompt can be traced from receipt through queueing, agent
handoff, run finalisation and final answer delivery.

#### Scenario: Prompt delivery is traced from receipt to final answer
- **WHEN** a prompt is delivered to the agent and the run finalises with an answer
- **THEN** the system emits delivery events under one correlation identifier that covers receipt, handoff, finalisation and delivery

#### Scenario: Queued prompt is traceable to its eventual delivery
- **WHEN** a prompt is queued while the agent is running
- **THEN** the system emits delivery events under the same correlation identifier when the queued prompt is delivered after the run completes
