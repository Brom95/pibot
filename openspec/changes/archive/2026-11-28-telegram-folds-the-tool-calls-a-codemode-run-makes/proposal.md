# The chat folds the calls a codemode script makes while it streams

> Queued 2026-11-28 on the reader's list of standing ideas, placed in the bridge's store on his word the same day:
> "codemode nested tool-call blocks collapsed while streaming это для pibot, а конкретно для телеграм". Explored the
> same day; no row is written yet.

## Why

While a codemode script runs, the live draft shows every call the script made as its own open expander inside the
script's block. A script that makes seven calls hands the reader seven open blocks to scroll through before the
script has even finished, and the one thing he wants while it runs - what the script is doing overall - is buried.
He asked for those inner calls to be collapsed during streaming.

## What the explore read

- The bridge's own specification, `openspec/specs/agent-message-streaming/spec.md` line 745, requirement "A call
  another tool made sits inside the call that made it": nested calls already sit inside the calling call's block, in
  the order they started, and gain no message of their own. So the nesting is not the gap.
- The requirement beside it, "A delivered copy of the working text arrives folded on every cadence", line 778:
  "The interface SHALL fold the thinking and tool expanders of a run's working text on every message it delivers of
  that text ... **The live draft of the run SHALL keep those expanders open.**" The open expanders during streaming
  are a promise the bridge holds on purpose, and the reader's word now asks to narrow it for the calls made from
  inside a script.
- Where that shape is carried in code: `internal/ui/telegram/cadence.go` - `appendNestedBlock` (line 418) places a
  rendered call inside the caller's details block, line 375 and line 487 attach it to the caller's draft entry, and
  line 366 keeps a nested call whose caller has left the draft. `internal/agent/pi/protocol.go` line 201 records that
  every `tool_execution_*` event of a call made through `ctx.executeTool` carries its parent, which is how a codemode
  script's calls are known to be nested.
- The batched cadence is already covered by a scenario of the same requirement ("The batched cadence shows the same
  tree", line 774), so a change here has to hold for both the per-block and the windowed cadence.

## What Changes

- While a codemode block is live, each call the script made is drawn folded inside the script's own block: the
  call keeps its own summary line and its own tap to open, and the block of the script stays open. No separate
  count line was built - the folded lines carry that information themselves (design.md, decision 1).
- What the script itself prints stays visible while it runs - the fold applies to the calls nested inside it, not to
  the script's own output.
- The delivered copy stays folded as it is today; the change is to the live draft, and it narrows the standing
  "the live draft keeps those expanders open" promise for calls made from inside a tool.
- Both cadences behave the same: the per-block draft and the windowed batch show the same folded tree.

## Capabilities

- **Modified Capabilities**: `agent-message-streaming` - the requirement "A delivered copy of the working text
  arrives folded on every cadence", copied whole before it is edited: its standing sentence that the live draft
  keeps those expanders open is narrowed to the run's own thinking and the blocks at the top of the draft.
- **New Capabilities**: none as a new spec file. One requirement is added to the same capability, "A call made
  from inside a call is folded in the draft the reader is watching"; the requirement "A call another tool made
  sits inside the call that made it" keeps its text untouched, because the fold is a new promise rather than a
  change to where a nested call stands.

## Impact

- `internal/ui/telegram/cadence.go` and the block-rendering path in `internal/ui/telegram/bot.go`; the tests beside
  them (`internal/ui/telegram/batch_nested_call_test.go` and the cadence tests in the same package).
- No change to what the agent is handed back: what the run reads about its own calls is the bridge's presentation
  layer's output only.
- The running bridge binary has to be rebuilt and restarted for the chat to show the fold; that restart is the
  reader's command, not something an agent run reaches.
