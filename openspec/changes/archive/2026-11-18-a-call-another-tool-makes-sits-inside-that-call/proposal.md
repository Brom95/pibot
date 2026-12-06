# Proposal

## Why

A script that reaches for tools is one action for the reader, but every call that script made reached him
beside it as a message of its own: a `codemode` run that read three files and ran two commands pushed five
extra `🔧` blocks around the script's own block, and which of them belonged to that run was his to work out.
The bridge already keeps one call's open line and its result in one place, by the handle that call was
reported under (openspec change `show-tool-calls-whole-while-they-run`, Decision 3). What it never carried is
that a call was made *by* another call, although the agent names that parent in the very same event.

## What Changes

- The agent adapter names, for a call another call made, the call that made it, and carries it to the centre
  as a second correlation handle beside the first. pi speaks this as `parentToolCallId`, and gives a nested
  call the handle `<parent handle>/<n>`.
- The Telegram interface places such a call inside the block of the call that made it, rendered the way every
  other call block is rendered - name, arguments, and once closed what it returned - in the order the calls
  started, instead of adding a block at the top of the message.
- A call placed inside another call never opens a message of its own: it makes no block boundary and is not
  counted as a block a message is made of.
- The block of a call that has not reported is no longer carried away by a block boundary: it keeps its place
  in the live draft until that call reports. This also ends the second face of the same defect, sighted in
  the reader's chat: an open call was delivered in one message and its result arrived in the next one as a
  second block for the same call, because the new draft had forgotten the handle.
- The windowed batch and the 30-second buffer group place a nested call the same way, so both cadences show
  one tree.
- A nested call whose parent block the interface is not showing arrives as a block of its own: nothing is
  dropped, and nesting happens only where the parent stands.

No setting, no door and no message the reader commands changes shape.

## Capabilities

### New Capabilities

None. Every duty here belongs to a capability the project already keeps.

### Modified Capabilities

- `agent-message-streaming`: one requirement added (a call another tool made sits inside the block of the
  call that made it, and keeps its place in that block), and two modified: "One tool call keeps one slot of
  the draft" (that slot is inside the calling call's block, and the parent's finished rendering keeps what
  sits inside it) and "Each finalised block is delivered as its own message" (the block of a call still open
  stays in the live draft instead of being delivered).
- `telegram-bridge`: one requirement modified - "Stream tool actions as silent messages", which today promises
  a separate silent message for each tool action; an action another action made is now shown inside the block
  of the one that made it.
- `diagnostic-journal`: unchanged. The journal line for a tool call still names the call's standing and not its
  handle; naming handles in the journal is not part of this change.

## Impact

- `internal/contract`: one more correlation handle on a tool-call block (`Block.ParentCallRef`), documented as
  a handle only the side that observed the call reads.
- `internal/agent/pi`: `ToolAction` and both tool notices carry the calling handle, read from the agent's own
  event field.
- `internal/ui/telegram`: `cadence.go` (the draft and the batch place a call inside a call, and the parent keeps
  its children), `bot.go` (the boundary pass leaves an open call's block behind in the live draft), and one
  helper for the draft's bookkeeping. `render_blocks.go` keeps rendering one call exactly as it does now.
- `internal/telegram` and the send path: unchanged, and already count nested blocks when packing a message
  (`rich_split.go` counts every block "the way Telegram counts it", nested ones included) and divide a
  `details` block over its inner blocks when one will not fit.
- Tests: new ones over the adapter's reading of the parent, over draft placement and the parent's finished
  rendering, over the boundary that leaves an open call behind, and over the batch cadence.
- One thing only the installed transport answers: whether Telegram takes a `details` block inside a `details`
  block. The send path already journals the block kinds of a payload a transport refused, so a refusal is a
  sighted fact and not a guess; the fallback shape is named in design.md.
