# Spec Delta

## ADDED Requirements

### Requirement: Each finalised block is delivered as its own message

While a chat's delivery cadence is per-block, the system SHALL deliver each finalised stream block of a run as
a message of its own: the block is streamed in the chat's live draft, and when the block that follows it
arrives the system delivers what that draft carried as a message sent without notification and streams the
next block in a new draft. A draft the bridge stops pushing is gone from the chat, so the delivery at the
boundary is what makes the block a message rather than a preview that evaporated.

#### Scenario: The block that follows closes the message

- **WHEN** a block arrives while the chat's live draft holds a block this arriving block cannot update
- **THEN** the system delivers what that draft carried as a message of its own, sent without notification,
  stops pushing that draft id for good, opens a new draft, and streams the arriving block in it
- **AND** a draft that carried no block of the run, only the placeholder the run opened its stream with, is
  kept and delivered nothing, and the arriving block streams into it: the placeholder is already a message
  in the chat, so the block that made this boundary is what that message becomes

#### Scenario: A block closes nothing until its successor arrives

- **WHEN** a block finished and no further block has arrived
- **THEN** the system leaves the draft holding it open, delivers nothing and pushes no new draft

#### Scenario: A tool call is one message, not two

- **WHEN** a tool call that the live draft shows reports what it returned
- **THEN** the system renders the finished call in place of the open line in the same draft, and the message is
  closed by the block that follows the call

#### Scenario: The run's closing delivers what is still streaming

- **WHEN** a run closes while its live draft still holds blocks of the run
- **THEN** the system delivers what that draft carried as a message sent without notification, delivers the
  run's final answer as the run's notifying message, and leaves no draft open to push

#### Scenario: Closed content is not sent a second time

- **WHEN** a draft was closed and delivered, and the run later finalises
- **THEN** the final message carries the run's answer and not the blocks the closed drafts already delivered,
  and no block of the run arrives twice in the chat

### Requirement: A block arriving inside the boundary floor joins the open message

The system SHALL treat two block boundaries closer together than one second as one boundary: a block arriving
within one second of the previous boundary joins the message being streamed instead of opening a new one.

#### Scenario: A burst of blocks becomes one message

- **WHEN** three blocks arrive inside one second
- **THEN** the system streams all three in the draft that was open when the first of them arrived

#### Scenario: A block after the floor opens its own message

- **WHEN** a block arrives after the floor has passed since the previous boundary
- **THEN** the system delivers the draft being streamed as its message and streams the arriving block in a new
  draft

#### Scenario: The floor does not hold a block back

- **WHEN** a block arrives inside the floor and joins the open draft
- **THEN** the system pushes the draft with that block in it at once, rather than waiting for the floor to pass

### Requirement: A closed draft is delivered, not left behind

The transport does not keep a rich draft the bridge stops updating: a draft that is replaced leaves no message
behind, which is the fact the run-interruption rule already states when it requires a stopped run's streamed
content to be delivered before the acknowledgement. The system SHALL therefore deliver what a live draft carried
as a message of its own, sent without notification, at every point where it stops pushing that draft, and SHALL
NOT push the closed draft id again.

#### Scenario: Nothing is left in a preview the reader cannot reach

- **WHEN** the system stops pushing a draft that carried blocks of the run
- **THEN** those blocks were delivered as a message before that draft id was dropped

#### Scenario: The opening placeholder is not content

- **WHEN** the draft being dropped holds only the placeholder a run or a new draft opens its stream with
- **THEN** the system delivers nothing for it

## MODIFIED Requirements

### Requirement: Stream buffer message every ~30 seconds

**Update (notification policy):** buffer messages are interim deliveries and SHALL be sent with
`disable_notification=true`; only the run's final message notifies.
**Update:** 💬 prose paragraphs SHALL be excluded from buffer accumulation by their content kind, not by
scanning the rendered text of a block for a `💬 ` prefix. The draft stream sends 💬 prose messages immediately;
the ~30s buffer only collects thinking/tool/report interim blocks and must NOT re-send 💬 prose paragraphs.
**Update (delivery cadence):** the buffer window runs only for a chat whose delivery cadence is windows. For a
chat whose cadence is per-block the system accumulates nothing in it, since the blocks are already delivered as
their own messages and a window would send them a second time.

#### Scenario: Buffer message sent when no blocks arrive

- **WHEN** a run of a chat in window cadence is streaming and no new block has arrived for approximately 30
  seconds
- **THEN** the system sends a new separated rich message containing the current buffer, and starts a new buffer
  stream

#### Scenario: A chat in per-block cadence accumulates no buffer

- **WHEN** blocks stream to a chat whose cadence is per-block
- **THEN** the system accumulates nothing for the buffer window and sends no buffer message for that chat, at any
  point in the run

#### Scenario: 💬 prose excluded from buffer

- **WHEN** a prose paragraph is streamed to the draft
- **THEN** the ~30-second buffer does not accumulate or re-send it, and this decision does not depend on the
  block's rendered text

#### Scenario: Buffer message visible for non-private chats

- **WHEN** the run runs for a chat that is not a private chat
- **THEN** the buffer message is still delivered via `sendRichMessage` (not the Draft API), so it is visible
  regardless of chat type

#### Scenario: Buffer message prefix

- **WHEN** the system sends a buffer message
- **THEN** the message is a common (paragraph) message marked with `💬`; thinking, tool, report, and prose
  paragraphs are never re-sent by the buffer

### Requirement: Native draft stop button stops the run

The system SHALL treat Telegram's native "stop generation" action on a rich message draft as a stop request for
the run that owns the draft: it SHALL parse the `stopped_message_generation` update and stop that run the same
way the stop command stops it. A chat has at most one live draft at a time, and the stop request resolves to the
run that owns it; a message a closed draft left in the chat is content, not a control.

#### Scenario: Stop button press stops the agent run

- **WHEN** the user presses the stop button shown on a draft the bot sent with a stop control
- **THEN** the system stops the agent run for the chat that owns the draft and acknowledges the stop to the user

#### Scenario: Stop request is resolved through the draft when the reported chat is unusable

- **WHEN** a `stopped_message_generation` update arrives whose reported chat does not identify a chat with a run
  in flight
- **THEN** the system resolves the request from the draft it tracks for the run and stops that run instead of
  ignoring the request

#### Scenario: Stopped run keeps the content the user already saw

- **WHEN** a run is stopped while a draft still holds content the user has seen
- **THEN** the system delivers that content as a real message before the acknowledgement, so nothing already
  streamed is lost when the draft disappears

#### Scenario: A stopped run notifies once

- **WHEN** a run ends because the user stopped it
- **THEN** streamed content and any answer held for delivery arrive without notifications and the stop
  acknowledgement is the run's single notifying message

#### Scenario: Stop request for an unknown chat is ignored

- **WHEN** a stop request cannot be matched to any chat with a run or a tracked draft
- **THEN** the system leaves every run untouched and records that the request could not be resolved

#### Scenario: The control belongs to the live draft and not to the messages behind it

- **WHEN** a run has closed several drafts and one draft is live
- **THEN** the system tracks that one draft for the run, and a stop request stops the run that owns it
