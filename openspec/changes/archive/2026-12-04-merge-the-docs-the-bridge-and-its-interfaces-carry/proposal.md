# Proposal

## Why

What a run's stream owes the reader is written down in six capability specs at once - 4 859 spec lines,
222 requirements and 674 scenarios: `telegram-bridge` (3 181 lines, 153 requirements, 446 scenarios),
`agent-message-streaming` (858, 43, 122), `run-interruption` (452, 16, 54), `chat-detail-settings` (218, 17, 32),
`agent-stream-reports` (83, 5, 12), `message-slot-coalescing` (67, 4, 8). Twelve of `telegram-bridge`'s
requirements and fourteen of `agent-message-streaming`'s name the run draft, thinking, tool actions or interim
delivery, and where two homes state one behaviour they do not always agree:

- `agent-stream-reports` forbids it: "deliver each mid-run report block (compaction, retry, summarization) as
  its own rich message when it is emitted, instead of accumulating it into a run draft and flushing at
  finalisation". `message-slot-coalescing` requires it: "accumulate all mid-run stream blocks (thinking, tool
  actions, text messages, and reports) into a per-chat slot". `agent-message-streaming` requires it too: "The
  buffer collects thinking, tool and report interim blocks by their content kind".
- The slot keeps titles for a figure it no longer holds: "Accumulate blocks into a 30-second slot" carries a body
  reading "for as long as the window that chat chose - 15 seconds or 30 seconds", and "Flush slot after 30
  seconds" carries a body naming both windows - `2026-12-03-the-chat-chooses-15-or-30-second-delivery-windows`
  rewrote the bodies and left the two headings and the spec's own Purpose line.
- The agent's thinking has two render contracts inside `telegram-bridge` alone: "Deliver agent thinking as
  collapsible block" (a `details` block held open in the live stream) and "Render thinking as a collapsible
  block" (an `expandable_blockquote` collapsed to a one-line placeholder). Measured 2026-12-04: no file of
  `internal/ui/telegram/` or `internal/telegram/` names `expandable_blockquote`, while the thinking and tool
  blocks are built as `"type": "details"` (`render_blocks.go:66,296,483,537`, `bot.go:4930`).
- The rule a delivery row most often has to obey - that a reader is shown a piece of the agent's working text
  only once the agent finished writing it - is not a requirement anywhere. It is a comment:
  `internal/agent/live.go:119-121`, "NoticeWords carries one closed piece of the agent's working text or
  answer ... a centre that showed fragments of a half-written sentence would be showing the agent's drafts as
  its answers". The specs forbid mixing working text into an answer and say nothing about a piece that is still
  being written.

The reader ordered this work first (2026-12-04) because `the-run-stream-stays-live-and-each-block-is-sent-once`,
which he armed for the live stream, has to modify that rule - and today there is no requirement of it to modify.

## What Changes

- The rule "a piece of the agent's working text reaches the chat only when the agent finished it" becomes a
  requirement of `agent-message-streaming`, stated in the reader's terms instead of as a comment in the adapter.
- The report/window question is settled by naming the cadence each statement speaks for: `agent-stream-reports`
  says out loud that a chat in a delivery window has its report gathered into that window, and
  `agent-message-streaming` gains the matching statement of the same fact. The bridge's own code already does
  this and is quoted in `design.md` (D2).
- `message-slot-coalescing`: the two requirements titled for 30 seconds are retired and re-added naming the
  window the chat chose, the way the 2026-12-03 change retired and re-added the buffer requirement. Its Purpose
  line is retitled with them.
- `telegram-bridge`: "Render thinking as a collapsible block" (`expandable_blockquote`) is removed, leaving one
  render contract - the `details` block the transport actually carries.
- Nothing in this change changes behaviour: no Go file, no test, no message a reader receives differently. It
  changes which document a later row modifies. Not breaking.

## Capabilities

### New Capabilities

None. The behaviour belongs to capabilities this project already keeps.

### Modified Capabilities

- `agent-message-streaming`: the finished-piece rule of the agent's working text and the window's carrying of
  report blocks are stated as requirements.
- `agent-stream-reports`: its report-delivery requirement names the cadence it speaks for.
- `message-slot-coalescing`: "Accumulate blocks into a 30-second slot" and "Flush slot after 30 seconds" are
  retired and re-added naming the window the chat chose.
- `telegram-bridge`: "Render thinking as a collapsible block" is removed; the transport's own block kinds stay.

## Impact

- Documents only: `openspec/specs/agent-message-streaming/spec.md`, `agent-stream-reports/spec.md`,
  `message-slot-coalescing/spec.md` and `telegram-bridge/spec.md`, rewritten by the archive of this change.
- No source file of `internal/` is edited. The code the merged text describes is read for evidence and named
  where it stands: `internal/agent/live.go` (the finished-piece comment, :119-121), `internal/agent/pi/live.go`
  (the adapter's notice kinds), `internal/ui/telegram/bot.go` (`StreamUpdateHandler` at :4486-4495, the window
  buffer at :4626-4648, `emitBufferMessages` at :1054), `internal/ui/telegram/render_blocks.go` (the rich block
  kinds), `internal/ui/telegram/wording.go` (the sentences).
- Guards the merged text has to pass: the CLI's strict validation of this change before archiving, and the
  workbench shape guard (`units/workbench/spec-shape.test.mjs`) that refuses a scenario named after its own
  requirement, a WHEN that names no case, and a body cut mid-sentence.
- `the-run-stream-stays-live-and-each-block-is-sent-once` is paused behind this change (his word, 2026-12-04) and
  takes the headings this change writes; `the-bridge-says-everything-in-english-and-says-less-on-a-restart` works
  the same wording surface, so the archive order is the one the reader named.
