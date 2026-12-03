## MODIFIED Requirements

### Requirement: Mid-run answer streamed live as its own message

When the agent produces a mid-run answer block (`BlockAnswer`) before the run completes, the system SHALL hold it
as the newest undelivered answer and SHALL deliver an answer as its own rich message (final-message pattern, 💬 for
prose) only when a later answer block proves it was mid-run.

#### Scenario: Answer released when a later answer proves it was mid-run

- **WHEN** a `BlockAnswer` arrives while the run is active and an earlier answer is being held
- **THEN** the system closes the current draft stream, flushes the buffer message of the window this chat holds,
  delivers the held answer via `sendAnswerBlocks` (💬 for prose), and restarts the draft stream for subsequent
  blocks

#### Scenario: The newest answer is held

- **WHEN** a `BlockAnswer` arrives and no later answer block arrives before the run finalises
- **THEN** that text is not delivered as an interim message, and finalise delivers it as the run's final answer
  message

#### Scenario: Each released answer triggers its own cycle

- **WHEN** several `BlockAnswer` blocks arrive during a run
- **THEN** every answer except the newest one is delivered during the run, each after its own buffer flush

### Requirement: Only the run's final message notifies

Interim deliveries of a run — the buffer messages of the window this chat holds, the buffer flushed before a
released answer, released mid-run answers, and safety-net batch finalisation — SHALL be sent with
`disable_notification=true`. Exactly one message per run, the run's final answer, SHALL be sent with notification
enabled.

#### Scenario: Mid-run answer arrives silently

- **WHEN** a mid-run answer is released and delivered as its own message
- **THEN** that message is sent with `disable_notification=true`

#### Scenario: Buffer messages arrive silently

- **WHEN** the system sends a buffer message, either from the window this chat holds or from the flush that
  precedes a released answer
- **THEN** that message is sent with `disable_notification=true`

#### Scenario: The final answer is the one notifying message

- **WHEN** a run finalises after interim deliveries
- **THEN** exactly one message of that run — the final answer — is sent with notification enabled

## REMOVED Requirements

### Requirement: Stream buffer message every ~30 seconds

**Reason**: the ~30 seconds this requirement is named for is no longer the length of a chat's delivery window. The
reader asked on 2026-12-03 for the choice between holding a chat's replies for 15 seconds and holding them for 30,
so a requirement titled for one figure promises a figure the system no longer fixes. A MODIFIED requirement is
written against the heading it replaces, so naming it afresh is a retirement and an addition rather than an edit.

**Migration**: "Stream buffer message every delivery window", added by this change in the same capability, states
what this one stated - that the buffer goes out as one separated rich message when its window closes, that prose is
excluded by content kind rather than by scanned text, that a chat in per-block cadence accumulates nothing, that
the delivery goes through `sendRichMessage` and the message carries the 💬 paragraph marker - with the length read
from the window the chat holds. The rule that buffer messages do not notify is held by "Only the run's final
message notifies", modified by this change, which names the buffer messages of the window this chat holds.

## ADDED Requirements

### Requirement: Stream buffer message every delivery window

The system SHALL deliver a chat's accumulated interim blocks as one separated rich message when the delivery window
that chat holds has run its length - 15 seconds for a chat in 15-second windows, 30 seconds for one in 30-second
windows. A chat whose cadence gathers no window accumulates nothing and is sent no buffer message. The buffer
collects thinking, tool and report interim blocks by their content kind, never by scanned text.

#### Scenario: Buffer message sent when the window the chat chose has run

- **WHEN** a run of a chat in window cadence is streaming and no new block has arrived for as long as the window
  that chat chose
- **THEN** the system sends a new separated rich message containing the current buffer, and starts a new buffer
  stream

#### Scenario: The 15-second window sends its buffer after 15 seconds

- **WHEN** a run of a chat holding the 15-second window has gathered interim blocks and 15 seconds have passed
  since the window opened
- **THEN** the system sends the buffer as its own message at that moment and starts a new buffer stream

#### Scenario: The standing window is not moved by the shorter one

- **WHEN** a chat holding the 30-second window has gathered interim blocks for 16 seconds while another chat of the
  same bridge holds the 15-second window
- **THEN** that chat is sent no buffer message, and it is sent its buffer message when its own 30 seconds have run

#### Scenario: A chat in per-block cadence accumulates no buffer

- **WHEN** blocks stream to a chat whose cadence is per-block
- **THEN** the system accumulates nothing for the buffer window and sends no buffer message for that chat, at any
  point in the run

#### Scenario: 💬 prose excluded from buffer

- **WHEN** a prose paragraph is streamed to the draft
- **THEN** the draft sends it as its own message and the buffer neither accumulates nor re-sends it, and this
  decision does not depend on the block's rendered text

#### Scenario: Buffer message visible for non-private chats

- **WHEN** the run runs for a chat that is not a private chat
- **THEN** the buffer message is still delivered via `sendRichMessage` (not the Draft API), so it is visible
  regardless of chat type

#### Scenario: Buffer message prefix

- **WHEN** the system sends a buffer message
- **THEN** the message is a common (paragraph) message marked with `💬`; thinking, tool, report, and prose
  paragraphs are never re-sent by the buffer
