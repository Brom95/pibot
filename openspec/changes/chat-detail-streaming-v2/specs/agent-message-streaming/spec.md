# Spec

## Purpose

The system SHALL deliver the whole agent run — the agent's thinking, the tool
actions it performs, and its final answer — as a single live message that is
built incrementally through the Telegram Draft API and finalised when the run
completes.

## ADDED Requirements

### Requirement: Stream one live draft per run

The system SHALL create a single ephemeral draft for each agent run and update
it in place until the run completes.

#### Scenario: Draft is created on run start

- **WHEN** an agent run starts for a private Telegram chat
- **THEN** the system sends a `sendRichMessageDraft` with a unique non-zero
  `draft_id` and a `<tg-thinking>` placeholder

#### Scenario: Draft is updated in place

- **WHEN** the agent produces a tool action or a chunk of thinking during a run
- **THEN** the system updates the same `draft_id` with the new content in place
  instead of sending a new message

#### Scenario: Draft is finalised with the answer

- **WHEN** the run completes
- **THEN** the system finalises the same `draft_id` with `sendRichMessage`,
  appending the final answer as the last block so it persists in the chat

### Requirement: Render tool actions in the stream

The system SHALL render each tool action the agent performs as a
`Preformatted` (code) block inside the streamed message.

#### Scenario: Tool action rendered as code

- **WHEN** the agent runs a tool and the tool-action level is summary or full
- **THEN** the system adds a `Preformatted` block naming the tool and its
  argument to the streamed draft

### Requirement: Render thinking in the stream

The system SHALL render the agent's thinking as a `BlockQuotation` inside the
streamed message.

#### Scenario: Thinking rendered as quotation

- **WHEN** the agent produces thinking and the thinking level is summary or full
- **THEN** the system adds a `BlockQuotation` block with the thinking to the
  streamed draft

### Requirement: Distinguish content blocks by style

The system SHALL render each kind of block with a distinct Telegram block type,
so the user can tell them apart at a glance: thinking as `BlockQuotation`, tool
actions as `Preformatted` (code), and the final answer as plain `Text`. The
final answer SHALL NOT be rendered as a quotation, so it is never confused with
thinking.

#### Scenario: Thinking and answer are visually distinct

- **WHEN** a run streams both thinking and the final answer
- **THEN** the thinking is rendered as a `BlockQuotation` and the final answer as
  plain `Text`, so the user can tell the answer apart from the thinking

### Requirement: Finalise only when the run completes

The system SHALL not persist the message until the run completes successfully;
the ephemeral draft is replaced by the persisted message only on finalisation.

#### Scenario: Draft replaced by persisted message

- **WHEN** the run completes and the final answer is appended
- **THEN** the system calls `sendRichMessage` with the same `draft_id`,
  persisting the whole run as one message

### Requirement: Always finalise the stream

The system SHALL always finalise the draft, even when the agent produces no
final text, so every run ends with a closing message.

#### Scenario: Finalise with an action summary when the answer is empty

- **WHEN** the run completes but the agent produces no final answer text
- **THEN** the system finalises the draft with a short summary of the actions
  the agent taken, so the user always receives a closing message

### Requirement: Fall back for non-private chats

The system SHALL only use the Draft API for private chats, where it is allowed.

#### Scenario: Non-private chat falls back

- **WHEN** the run runs for a chat that is not a private chat
- **THEN** the system delivers the run with the plain message path instead of a
  draft
