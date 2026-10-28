# Design

## Context

The stream is delivered as a single Telegram rich-message draft. The manager
emits interim blocks via `streamUpdate(chatID, draftID, tag, text)`
(`internal/pi/manager.go`); the two tags today are `preformatted` (tool
actions, text produced by `formatToolAction`) and `blockquote` (thinking,
`truncateThinking`). `internal/bot/bot.go`'s `streamBlock` maps those tags to
Telegram blocks: `preformatted` → `Preformatted` (code), `blockquote` →
`BlockQuotation`.

The manager always finalises the draft (even on agent death), so this change
only affects how the accumulated blocks are rendered — it does not touch the
stream lifecycle.

## New block mapping

`streamBlock` gains two more mappings, chosen by tag:

- `blockquote` → `expandable_blockquote`. The `expandable_blockquote` block
  renders as a collapsed "…" that expands on tap. Thinking becomes skippable
  without changing the content model.
- `preformatted` → `details`. The `details` block has a `summary` (the visible
  header) and nested `blocks`. The tool action's `Summary` field (a file path or
  command when available, empty otherwise) becomes the summary header
  (`🔧 <name> <summary>`); the preformatted text becomes the single nested
  paragraph. A collapsed run of tool actions therefore shows only their one-line
  summaries.

The final answer is appended by `streamFinalise` and stays a plain `Paragraph`
(so it is never confused with thinking).

## Section headings

To give the scrollable run visual anchors, the stream gains `SectionHeading`
blocks:

- A heading before the tool-actions section (emitted when the first tool action
  arrives, if the section has not been headed).
- A heading before the final answer on finalise (optional; driven by
  `streamFinalise`'s `stopReason`).

Headings are additive and cheap; they are rendered only when present so the
change is observable and easily reverted.

## Detail levels interact with rendering

The global thinking/tool-action detail levels already decide whether a chunk is
emitted at all. This change does not alter that gate; it only changes how an
emitted chunk is rendered. Collapsed `details`/`expandable_blockquote` blocks
count as "shown" for the level that produced them.

## Tests

- `streamBlock` maps `blockquote` → `expandable_blockquote` and `preformatted`
  → `details` with the tool summary as the header.
- Empty tool `Summary` still yields a valid `details` block.
- Existing `blockquote`/`preformatted` behaviour is covered by the new mapping
  tests.
