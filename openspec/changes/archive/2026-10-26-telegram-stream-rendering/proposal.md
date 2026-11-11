# Proposal

## Why

The streamed run currently renders only two block kinds: tool actions as plain
`Preformatted` (code) blocks and thinking as `BlockQuotation`. That is
functional but flat — every tool action is a full-width code block, thinking is
always inline (never skippable), and there is no visual structure separating the
parts of the run. The result is a dense, single-style stream that is hard to
scan: the user cannot collapse the agent's reasoning to see the actions, nor
collapse an action to see the reasoning, and tool actions carry no hint about
what they were.

## What Changes

- **Render thinking as a collapsible block.** Thinking chunks are emitted as
  `expandable_blockquote` instead of `blockquote`, so the user can collapse the
  agent's reasoning to a one-line "…" and expand it when they want it. The
  streamed content model is unchanged; only the block type changes.
- **Render tool actions as expandable details.** Each tool action is emitted as a
  `details` block whose summary names the tool and its argument (for example
  `🔧 read /path`) and whose nested block carries the action detail. A collapsed
  tool action shows only its one-line summary, so a long run of tool actions
  reads as a compact list until the user expands one.
- **Add status section headings.** The stream gains `SectionHeading` blocks that
  label the run's sections (for example a heading before the tool-actions
  section and around the final answer), giving the scrollable run clear visual
  anchors.

## Capabilities

- `telegram-bridge`: the stream renderer maps thinking to `expandable_blockquote`,
  tool actions to `details`, and adds `SectionHeading` separators.
