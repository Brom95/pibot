## REMOVED Requirements

### Requirement: Render thinking as a collapsible block

This requirement promises an `expandable_blockquote` with a one-line placeholder, and this bridge no longer
carries that block kind: measured 2026-12-04, no file of `internal/ui/telegram/` or `internal/telegram/` names
`expandable_blockquote` at all, while the thinking and tool blocks of a run are built as `"type": "details"` at
`internal/ui/telegram/render_blocks.go:66`, `:296`, `:483`, `:537` and `internal/ui/telegram/bot.go:4930`. The
contract the code follows is the one this capability already states as "Deliver agent thinking as collapsible
block" - a `details` block with a short summary, held open in the live run stream and collapsed outside it -
which is the same text `agent-message-streaming` carries for the draft. Removing this heading leaves one render
contract for one thing; nothing a reader receives changes.
