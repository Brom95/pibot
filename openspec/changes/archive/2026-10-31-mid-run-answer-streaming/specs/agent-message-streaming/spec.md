# Spec Delta

## Purpose

Surfaces the agent's mid-run answer text as its own live message so the user sees progress without waiting for the run to finalise.

## ADDED Requirements

### Requirement: Mid-run answer streamed live as its own message
When the agent produces a mid-run answer block (`BlockAnswer`) before the run completes, the system SHALL hold it as the newest undelivered answer and SHALL deliver an answer as its own rich message (final-message pattern, 💬 for prose) only when a later answer block proves it was mid-run.

#### Scenario: Answer released when a later answer proves it was mid-run
- **WHEN** a `BlockAnswer` arrives while the run is active and an earlier answer is being held
- **THEN** the system closes the current draft stream, flushes the 30-second buffer message, delivers the held answer via `sendAnswerBlocks` (💬 for prose), and restarts the draft stream for subsequent blocks

#### Scenario: The newest answer is held
- **WHEN** a `BlockAnswer` arrives and no later answer block arrives before the run finalises
- **THEN** that text is not delivered as an interim message, and finalise delivers it as the run's final answer message

#### Scenario: Each released answer triggers its own cycle
- **WHEN** several `BlockAnswer` blocks arrive during a run
- **THEN** every answer except the newest one is delivered during the run, each after its own buffer flush

### Requirement: Final answer stays clean of mid-run text
When a run finalises, the final answer delivered by `StreamFinaliseHandler` SHALL contain only the agent's true final output and SHALL NOT include any mid-run answer text that was already delivered live.

#### Scenario: Final answer does not repeat mid-run text
- **WHEN** the run finalises after one or more mid-run `BlockAnswer` blocks were streamed live
- **THEN** the final answer message contains only the agent's final output, with no mid-run answer text appended

#### Scenario: Final answer identical to a live mid-run answer is not re-sent
- **WHEN** the run-end outcome carries the same text as an answer already delivered live mid-run
- **THEN** the system does not send that text a second time
- **AND** the answer is still delivered exactly once as its own rich message

### Requirement: Only the run's final message notifies
Interim deliveries of a run — the ~30-second buffer messages, the buffer flushed before a released answer, released mid-run answers, and safety-net batch finalisation — SHALL be sent with `disable_notification=true`. Exactly one message per run, the run's final answer, SHALL be sent with notification enabled.

#### Scenario: Mid-run answer arrives silently
- **WHEN** a mid-run answer is released and delivered as its own message
- **THEN** that message is sent with `disable_notification=true`

#### Scenario: Buffer messages arrive silently
- **WHEN** the system sends a buffer message, either from the ~30-second window or from the flush that precedes a released answer
- **THEN** that message is sent with `disable_notification=true`

#### Scenario: The final answer is the one notifying message
- **WHEN** a run finalises after interim deliveries
- **THEN** exactly one message of that run — the final answer — is sent with notification enabled

## REMOVED Requirements

### Requirement: Mid-run and final answers deduplicated
**Reason**: Replaced by live mid-run answer streaming behavior — mid-run answers are now delivered as their own messages and are no longer held back and deduplicated at finalise.
**Migration**: Implement the "Mid-run answer streamed live as its own message" requirement instead of the `midRunAnswer` hold-back comparison.
