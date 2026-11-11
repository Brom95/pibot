# Spec Delta

## MODIFIED Requirements

### Requirement: Stream buffer message every ~30 seconds
**Update (notification policy):** buffer messages are interim deliveries and SHALL be sent with `disable_notification=true`; only the run's final message notifies.
**Update:** 💬 prose paragraphs (paragraph blocks with text starting with "💬 ") SHALL be excluded from buffer accumulation. The draft stream sends 💬 prose messages immediately; the ~30s buffer only collects thinking/tool/report interim blocks and must NOT re-send 💬 prose paragraphs.

#### Scenario: Buffer message sent when no blocks arrive
- **WHEN** a run is streaming and no new block has arrived for approximately 30 seconds
- **THEN** the system sends a new separated rich message containing the current buffer, and starts a new buffer stream

#### Scenario: 💬 prose excluded from buffer
- **WHEN** a 💬 prose paragraph is streamed to the draft
- **THEN** the ~30-second buffer does not accumulate or re-send it

#### Scenario: Buffer message visible for non-private chats
- **WHEN** the run runs for a chat that is not a private chat
- **THEN** the buffer message is still delivered via `sendRichMessage` (not the Draft API), so it is visible regardless of chat type

#### Scenario: Buffer message prefix
- **WHEN** the system sends a buffer message
- **THEN** the message is a common (paragraph) message prefixed with the 💬 symbol; thinking, tool, report, and 💬 prose paragraphs are never re-sent by the buffer

## REMOVED Requirements

### Requirement: Relaunch stream draft every 30 seconds
**Reason**: Replaced by "Stream buffer message every ~30 seconds", which delivers buffer progress as a new visible message rather than a draft in-place update.
**Migration**: The draft-relaunch logic (`relaunchExpiredDrafts`, `startBatchTicker` buffer relaunch) is removed; buffer progress is now emitted as a new `sendRichMessage` every ~30 seconds.
