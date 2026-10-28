# Proposal

## Why

The streaming delivery chain (manager → output bus → ui → Telegram drafts) now
finalises every run, but the user-facing rendering is still flat:

- the final answer is finalised as a plain `paragraph` block with markdown
  stripped via `format.StripMarkdown`, so delivered final messages are plain
  text that do not carry the assistant's intended formatting, and markdown
  markers can leak through;
- the agent's thinking is rendered as a collapsed `expandable_blockquote` whose
  collapse field is not part of the Telegram Bot API block contract, and whose
  summary/detail behaviour truncates reasoning to a lead paragraph.

The owner wants beautiful Telegram conversations: rich blocks for final answers
and thinking rendered like tool action blocks, instead of plain text with
markdown artifacts.

## What Changes

- Final answer: finalise the run with a rich block (rich text: bold / headings /
  code) instead of a stripped plain `paragraph`; the answer stays the last block
  of the final message.
- Thinking: render as a collapsible details-style block (summary + content), the
  same shape tool action blocks use, instead of a collapsed blockquote.
- Stream block mapping follows the same rich rendering for thinking and answer.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `agent-message-streaming`: the thinking rendering requirement changes from a
  collapsed block quotation to a details-like collapsible block, and the final
  answer rendering requirement changes from plain text to a rich block.

## Impact

- `internal/bot/bot.go`: `streamBlock`, `StreamFinaliseHandler`, thinking/tool block
  mapping to Telegram rich blocks.
- `internal/pi/manager.go`: final answer emission and thinking fallback emission.
- `internal/format/telegram.go`: markdown strip / rich text handling for final
  answer and thinking.
- `internal/pi/vocabulary.go`, `internal/pi/detail.go`: universal block mapping.
- `openspec/specs/agent-message-streaming/spec.md`: delta for the modified
  capability.
