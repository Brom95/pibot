# Design

## Context

The centre hands an interface a flat stream of blocks; a tool-call block carries the handle the agent gave the
call (`contract.Block.CallRef`), and the interface uses that handle for one thing only: a call arrives twice -
open, then finished - and the second arrival is written where the first sits (`internal/ui/telegram/cadence.go`,
`Draft.PlaceToolBlock`). Nothing in that chain says that a call was made by another call, so the interface places
it at the top of the message like any other.

The agent side does say it. For pi 1.5.2 the installed bundle records a call made from inside a running tool
(`ctx.executeTool()`, which is how a `codemode` script reaches the other tools) in `dist/core/nested-tool-calls.js`:
the nested call gets the handle `<callerId>/<n>` (line 106) and every `tool_execution_start`, `tool_execution_update`
and `tool_execution_end` for it carries `parentToolCallId: callerId` (lines 116, 144, 163). Those events reach the
daemon whole: the session emits them to its subscribers (`dist/core/agent-session.js` lines 465-468), and RPC mode
writes an event through `toJsonEvent`, which returns any event that is not a `message_update` unchanged
(`dist/modes/json-event.js` line 16). The documentation states the same shape at `docs/extensions.md` line 2794.

Two facts about the transport shape the plan has to respect: a `details` block's `blocks` array is ordinary
`InputRichBlock` content, and Telegram counts nested blocks ("Up to **500 blocks**, including nested blocks ...
and details blocks. Up to **16 levels** of nested formatting and blocks",
`reference/telegram/core_telegram_org_bots_api_rich_messages.md` lines 20-21).

## Goals / Non-Goals

**Goals:**

- One call made by another call is read inside the block of the call that made it, in both cadences, and never as
  a message of its own.
- A call's block is a place a result can land in: the open line and the finished rendering are the same block
  even when a boundary passed while the call was running.
- Nothing is dropped when the nesting cannot be made: a call whose parent is not on screen still arrives.

**Non-Goals:**

- The collapsed line of a calling block does not say how many calls sit inside it. That block is open in the live
  stream, and a folded one is one tap away; a count would be new wording, not a new fact.
- The journal still does not name call handles at all, so it cannot yet show which call was paired with which.
  Naming handles in the journal is a change of its own, with its own measurement.
- The bridge does not read the record the agent side keeps of nested calls (`nestedCalls` on the calling tool's
  result message): it is a bounded summary with no results, and the live events carry the real thing.
- No new setting, and no nesting of anything that is not a tool call (thinking, reports and prose stay at the
  top of a message).

## Decisions

**1. The second handle travels beside the first, on the same block.** `contract.Block` gains `ParentCallRef`, and
`pi.ToolAction` gains the calling handle. Chosen over a block that carries a list of child blocks: the centre does
not know how deep a reader wants a tree, other interfaces (the status line, the journal, the run record) read one
flat block, and a child block already carries its own arguments and result, so a list would either duplicate them
or say "there were calls" without showing them. A handle that only the observing side reads is the same rule
`CallRef` already states in `internal/contract/content.go`.

**2. The parent is read from the agent's field, not derived from the handle shape.** The adapter reads
`parentToolCallId` and stops there. The `<parent>/<n>` shape is pi's own numbering, documented as such; repeating it
in this adapter would attribute a parent from a coincidence of spelling and would quietly break the moment pi
changes it. When the field is absent the call is a top-level call - the reader loses the nesting and nothing else
is affected, which is a degradation an interface can live with.

**3. The tree is built where the block is placed.** `Draft` keeps one record per call it shows - its rendered map,
its parent handle, its children in arrival order, whether it has reported. Placement asks that record: a call whose
parent's record is in this draft joins the parent's `blocks` array; otherwise it stands at the top. Chosen over
building a tree in the contract: placement is a presentation decision, and the record has to sit next to the
rendered maps it updates in place, which is how a finished call reaches a reader without a new message.

**4. A parent's finished rendering re-attaches its children.** `ToolStreamBlock` returns a fresh map, and
`PlaceToolBlock` writes a finished call over the map the draft already holds; the children are therefore kept as
handles in order and their live maps appended after the parent's own text and result. Chosen over splicing the old
map's `blocks` slice: the parent's own preformatted text and its children share that slice, and telling them apart
would mean reading the summary string, which is the wording the tests in this package exist to protect.

**5. A block boundary leaves a call that has not reported in the live draft.** The boundary pass splits what the
draft carries into deliverable blocks and the block of every call still open (with what already sits inside it),
delivers the first, and hands the second to the next draft; when nothing is deliverable, no boundary is taken at
all and the same draft keeps streaming. Chosen over the two alternatives: leaving the open block in the delivered
message (today's behaviour) means the call's result arrives as a *second* block in a later message, which is the
reader's complaint in its other face - it was measured on the reader's chat with two calls the agent asked for at
once; and re-parenting a late child under a copy of the parent's header would show one call twice.

**6. Nested calls are `details` blocks inside the calling `details` block.** The transport's own limits count
nested details and allow 16 levels, and the client already folds them: `CollapseWorkingBlocks` walks nested blocks
and folds a working one, so a folded parent folds its children with it. If the transport ever answers
`RICH_MESSAGE_BLOCK_UNSUPPORTED`, the journal line of a refused send already names the block kinds the payload held
(`blockKinds` in `internal/ui/telegram/bot.go`), which names a nested child as the cause instead of leaving it to be
guessed; the shape to take then is one labelled preformatted block per nested call, which loses the fold and loses
nothing else. Whether the installed transport takes the nesting is a sighting only the reader's chat gives, and the
rows of this change are tests, not live runs.

**7. The batch keeps the tree as blocks, not as maps.** `BatchRun` holds agent blocks and renders at flush, so it
keeps children as child blocks under the parent's entry and assembles the same tree at render time. The 30-second
buffer state needs nothing of its own: it holds the very maps the draft holds, so a child appended into a parent's
map is already inside the buffer's copy, and appending it twice is exactly the duplicate this decision avoids.

**8. Detail levels and the run's count stay as they are.** The tool-action level gates the *notice*, above
placement, so a chat with tool actions off still sees nothing of a nested call, and a summary chat still gets one
collapsed line. The run's ledger counts what ran, including the calls a script made; today it already counts them,
and this change moves where a call is shown, not what is counted.

## Risks / Trade-offs

- A message that shows a script with many calls grows: Telegram's 500-block and 32 768-character budgets count the
  nested children (`countRichPayloadBlocks`, `countRichPayloadChars` in `internal/ui/telegram/rich_split.go` already do),
  so the growth is answered before the send. A parent that no longer fits divides over its inner blocks, which
  repeats the parent's header in each part: accepted, because the alternative is truncating a call the reader is
  owed. One test pins the division.
- A child that reports after its parent left the draft (a script cancelled while its worker ran, a parent whose start
  this side never saw) is shown as a block of its own. That is a fallback, and the spec states it so that a reader
  is never shown less than today, only differently.
- Moving an open call's block into the next draft changes which message a long call ends up in. The preview the
  reader watches never jumps: the block stays in the draft he is watching until the call reports, and the delivered
  message then holds the finished call once.
- A script block can now be big enough that a whole message is one call. The text budget of one block
  (`toolBlockTextBudget`, 3600 runes per piece) is applied per nested call, not to the whole tree, so a script with
  many large results divides into messages rather than losing text.

## Open Questions

- Whether the summary line of a calling block should say how many calls it holds. Answering it needs new wording
  in this interface's own table, and nothing here depends on the answer.
