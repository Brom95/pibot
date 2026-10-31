# Spec Delta

## Purpose

<!-- New capabilities only: one or two sentences (50+ characters) on what this capability is for. Delete this section for an existing capability. -->

## ADDED Requirements

### Requirement: Stream buffer message every ~30 seconds
The system SHALL stream a buffer message approximately every 30 seconds (with a small tolerance) when no new stream block (thinking, tool, report, or answer) has arrived, so the user always sees progress even if the draft path is silent or the chat is not a private chat. The buffer message is delivered as a new, separated rich message via `sendRichMessage` with `disable_notification=true` — only the run's final message notifies — and the buffer stream starts fresh immediately after it is sent.

#### Scenario: Buffer message sent when no blocks arrive
- **WHEN** a run is streaming and no new block has arrived for approximately 30 seconds
- **THEN** the system sends a new separated rich message containing the current buffer, and starts a new buffer stream

#### Scenario: Buffer message prefix
- **WHEN** the system sends a buffer message
- **THEN** the message is a common (paragraph) message prefixed with the 💬 symbol; thinking, tool, and report blocks are never prefixed with 💬

#### Scenario: Buffer message visible for non-private chats
- **WHEN** the run runs for a chat that is not a private chat
- **THEN** the buffer message is still delivered via `sendRichMessage` (not the Draft API), so it is visible regardless of chat type

## REMOVED Requirements

### Requirement: Relaunch stream draft every 30 seconds
**Reason**: Replaced by "Stream buffer message every ~30 seconds", which delivers buffer progress as a new visible message rather than a draft in-place update.
**Migration**: The draft-relaunch logic (`relaunchExpiredDrafts`, `startBatchTicker` buffer relaunch) is removed; buffer progress is now emitted as a new `sendRichMessage` every ~30 seconds.
