# agent-message-streaming Specification

## Purpose
The system delivers the agent's thinking, the tool actions it performs, and its
final answer to the chat as rich messages: each interim stream block (thinking,
tool action) is delivered as its own rich message the moment it finalises or is
emitted, and the final answer is delivered as the notifying final message when
the run completes.

## Requirements

### Requirement: Deliver stream blocks as they finalise
The system SHALL deliver each interim stream block (thinking, tool action) as its
own rich message when the block finalises, instead of accumulating it into a run
draft and flushing at finalisation. Interim deliveries SHALL be silent; the
delivered interim block SHALL be collapsed by default; the final answer SHALL be
delivered as the notifying final message.

#### Scenario: Interim thinking is delivered as its own message when it closes
- **WHEN** the agent produces a thinking block and the thinking level is summary or full
- **THEN** the system delivers the thinking block as its own rich message immediately
  when the block finalises, silently and collapsed

#### Scenario: Interim tool action is delivered as its own message when it is emitted
- **WHEN** the agent emits a tool action block
- **THEN** the system delivers the tool action block as its own rich message
  immediately, silently and collapsed, flushing any pending thinking block first

#### Scenario: Final answer is delivered as the notifying final message
- **WHEN** the run completes and the final answer is available
- **THEN** the system delivers the final answer as the final notifying rich message
  and interim blocks were already delivered as their own silent messages

### Requirement: Render tool actions in the stream
The system SHALL render each tool action the agent performs as a `Preformatted`
(code) block delivered as its own message.

#### Scenario: Tool action rendered as code
- **WHEN** the agent runs a tool and the tool-action level is summary or full
- **THEN** the system delivers a separate message containing a `Preformatted`
  block naming the tool and its argument

### Requirement: Render thinking in the stream
The system SHALL render the agent's thinking as a collapsible details-style
block with a summary and expandable content inside the streamed message.

#### Scenario: Thinking rendered as quotation
- **WHEN** the agent produces thinking and the thinking level is summary or full
- **THEN** the system adds a `BlockQuotation` block with the thinking to the
  streamed draft

#### Scenario: Thinking rendered as details block
- **WHEN** the agent produces thinking and the thinking level is summary or full
- **THEN** the system adds a details block with a summary and the thinking
  content to the streamed draft

### Requirement: Distinguish content blocks by style
The system SHALL render each kind of block with a distinct Telegram block type,
so the user can tell them apart at a glance: thinking as a collapsible details
block, tool actions as Preformatted (code), and the final answer as a rich
block. The final answer SHALL NOT be rendered as a quotation, so it is never
confused with thinking.

#### Scenario: Thinking and answer are visually distinct
- **WHEN** a run streams both thinking and the final answer
- **THEN** the thinking is rendered as a collapsible details block and the
  final answer as a rich block, so the user can tell the answer apart from the
  thinking

### Requirement: Finalise only when the run completes
The system SHALL deliver the final answer only when the run completes
successfully; the interim content is delivered as it finalises, and the final
answer is sent as the final notifying rich message.

#### Scenario: Final answer delivered at run completion
- **WHEN** the run completes and the final answer is appended
- **THEN** the system calls `sendRichMessage` to deliver the final answer with
  notifications enabled

### Requirement: Always deliver the final answer
The system SHALL always deliver the final answer, even when the agent produces
no final text, so every run ends with a closing notifying message.

#### Scenario: Finalise with an action summary when the answer is empty
- **WHEN** the run completes but the agent produces no final answer text
- **THEN** the system delivers a closing notifying message with a short summary
  of the actions the agent taken, so the user always receives a closing message

### Requirement: Fall back for non-private chats
The system SHALL only use the Draft API for private chats, where it is allowed.

#### Scenario: Non-private chat falls back
- **WHEN** the run runs for a chat that is not a private chat
- **THEN** the system delivers the run with the plain message path instead of a
  draft
