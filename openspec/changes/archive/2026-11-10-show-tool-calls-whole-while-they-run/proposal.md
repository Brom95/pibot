# Proposal

## Why

A tool call reaches the chat as a hint about itself. The adapter picks one argument out of the
call, flattens its whitespace and cuts it at 120 runes (`clipActionHint` in
`internal/agent/pi/protocol.go`), and for a script call it replaces the program with a list of the
tool names the script mentions (`scriptActionNames`). What came back from the call never reaches
the chat at all: the journal records the event type and drops the payload
(`internal/pi/journal.go`, `handleEvent`). So the reader watching a run sees the bridge's summary of
a call instead of the call, and has to open pi's session file to find out what was actually run.

The reader asked on 2026-11-10 for the opposite, and named the shape he wants: the whole tool call
with its arguments, and - since more information is better than less - what came back with it. He
also asked that a block reach him while the work it reports is still going, for tool calls as for
thinking and answers, because that visually speeds up delivery and makes "the run is working" visible
without a separate indicator.

## What Changes

- At the `full` tool-action level a call is shown whole: the tool, **every argument it was called
  with** in the order the call carried them, and the result the tool returned. The one-argument
  hint, the 120-rune clip and the script-to-tool-names substitution stop being what the reader sees.
- A call's block **opens when the call opens**, before it ends, and the finished call **updates that
  same block** instead of adding one: one call is one block, and the block says whether the call is
  still running or how it ended and how long it ran.
- **BREAKING** for the over-length scenario of `telegram-bridge` "Stream tool actions as silent
  messages": text that does not fit the message is no longer split into several messages. It is cut,
  and the cut says how much was left out and where the whole text can be read. The reader chose this
  over splitting on 2026-11-10; the same choice does not apply to prose or thinking, whose
  split-without-truncating requirements stay as they are.
- The detail levels stay as the reader left them: `full` shows the call whole, `summary` stays one
  collapsed line for the run's actions, `off` shows nothing.

## Capabilities

### New Capabilities

None. Both capabilities below already own this behavior.

### Modified Capabilities

- `telegram-bridge` (`openspec/specs/telegram-bridge/spec.md`): "Render tool actions with a summary"
  - the summary says how the call ended and the nested content carries the whole call, not an
  argument hint; "Stream tool actions as silent messages" - one block per call, updated in place,
  and a bounded cut that names itself instead of splitting the call across messages.
- `agent-message-streaming` (`openspec/specs/agent-message-streaming/spec.md`): "Deliver stream
  blocks as they finalise" - a block reaches the draft while the work it reports is still going, not
  only when it closes; "Render tool actions in the stream" - the streamed call carries its arguments
  and its result; plus one requirement saying one call occupies one slot of the draft.

## Impact

- `internal/agent/pi`: the call is carried whole instead of hinted; the order the arguments arrived
  in is kept (a map decode would lose it).
- `internal/pi`: the finished call, with what it returned, reaches the interface side at the level the
  open call was emitted at (this landed with the change this one replaces and is kept).
- `internal/contract`: the shared words a finished call travels under, audited in the vocabulary test.
- `internal/ui/telegram`: the rendering of an open call, of a finished one, of the cut, and the
  wording table for all of it.
- `internal/bot`: the draft and the 30-second batch hold one slot per call.
- Tests at every one of those seams, and the live probe samples moved under this change (`probes/`).
- `AGENTS.md` and `NOTES.md` were deleted by the reader on 2026-11-10 and are not restored by this
  change; the rules they held live in the skills, in `ARCHITECTURE.md` and in these specs.
