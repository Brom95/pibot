# Design

## Context

The delivery chain already finalises one draft per run and separates the final
answer from the streamed content. The remaining gap is purely presentational and
granular:

- `internal/pi/manager.go` `finish` emits the answer heading block
  (`Block{Kind: BlockHeading, Text: streamHeadingAnswer}`) and, for the
  thinking fallback, emits a `BlockThinking` block.
- `internal/bot/bot.go` `StreamUpdateHandler` maps blocks to stream tags
  (`thinking`, `heading`, tool stream blocks) and appends to the draft
  `ds.blocks`; `BlockAnswer` is held in `ds.answer` and finalised separately.
- `StreamFinaliseHandler` finalises the draft blocks and then sends the final
  answer via `richBlocksFromMarkdown`.

## Goals / Non-Goals

**Goals:**

- Thinking is presented with a literal `Thinking` heading and the thinking text
  as the block body.
- Each tool action is delivered as its own message.
- The owner receives frequent interim messages to observe agent work.

**Non-Goals:**

- Redesign of the final answer rendering (covered by the completed
  `telegram-rich-message-rendering` change).
- Persistence or storage of thinking beyond the live stream.

## Decisions

### D1: Thinking as heading + body block

Thinking is rendered as a block whose heading is `Thinking` and whose body is
the thinking text. Implementation: emit a heading block with text `Thinking`
and a thinking/body block carrying the content, or a single block carrying
heading + body.

- **Chosen:** heading block (`Thinking`) + thinking content block, mapped via
  the stream tag layer (`thinking`).
- **Alternative considered:** keep a bare block quotation — rejected because the
  owner explicitly wants the thinking labelled and with a body.

### D2: One message per tool action

Each tool action is finalised as its own message instead of accumulating in the
run draft. Tool action events during a run update a per-action draft/state and
finalise immediately.

- **Chosen:** per-tool-action finalisation.
- **Alternative considered:** keep a single draft with multiple tool blocks —
  rejected per owner request.

### D3: Interim delivery frequency

Interim messages are emitted during the run so the owner can watch the agent
work. The draft API is retained for live updates; interim phases (thinking,
tool action) are finalised as they complete.

- **Chosen:** finalise thinking/tool phases as they complete; keep the single
  live draft for streaming text.

## Risks / Trade-offs

- [Risk] Message spam / Telegram rate limits when emitting many interim messages
  → Mitigation: batch interim sends, keep draft-based live updates for text chunks.

- [Risk] Thinking heading semantics collide with answer heading
  (`streamHeadingAnswer = "Ответ"`) → Mitigation: keep thinking heading literal
  `Thinking`, answer heading separate.

## Migration Plan

- Ship new binary via `./install.sh`; no persisted state migration required.

## Open Questions

- Whether the final answer should also carry a heading in the same message as the
  thinking body — deferred to the owner.
