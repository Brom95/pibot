# Design

## Where the hint belongs

Only in what the bridge hands the agent. `ClosingAskWithToolName(name)` already branches on whether a name was read
out of the text; the nested shape is a third branch: `tools_<name>` (and a bare nested name such as `write`,
`bash`, `read`, `edit` when the session is codemode-only) gets the extra sentence about the script form. The
chat-side line in `internal/ui/telegram/wording.go` stays as it is: the reader does not call tools.

## Why not the other two shapes

- **A new tool that counts rows.** `openspec_query` already returns open rows and their count; a second way to ask
  the same question is a second way to be wrong.
- **Rewording the whole notice.** The empty-name sentence is what a closed row records as the reader's own wording,
  and the named sentence is today's tested text. Only the nested-shape case is new, so only that branch moves.
