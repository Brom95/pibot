# Proposal

## Why

Both defects the reader lived through on 2026-11-17 were the Go bridge deciding what a run's ending *means* at the
moment a pi process died. The self-restart ask of 13:25:27 ended two hosts (13:26:05 and 13:29:35) and drove two
wake-ups, because the fact that the ask had been answered lived in the memory of the process that act had just ended
(row 5.8 of `work-resumes-on-the-readers-word`, fixed in `7b28cb6`). At 13:26:06 the exit published an empty
`emit run_end … draft="3" text=""` over a draft whose run had published 2410 runes of answer one second earlier, and
the centre closed that draft `refused` at 13:35:23 - one of three refusals in a window in which the reader received
nothing ("Я не вижу твоих ответов с 13:18", row 5.9, fixed in `2ff26f1`). In both cases the bridge was guessing at
something pi knows directly: that `agent_end` fired, that the settle boundary was reached, whether an answer was
written, which ask is standing. The bridge's own sensor is coarser - a process is alive or gone - and policy decided
from that sensor costs the reader answers.

## What Changes

- The pi extension declares the ending of a run in the terms it measures: that the run ended, whether it wrote an
  answer, which ending kind pi reported, and whether a host restart is what the conversation asked for. The extension
  already sees all four: its hooks are `tool_call`, `before_agent_start`, `agent_end`, `agent_before_settle`,
  `agent_settled`.
- The Go bridge stops deriving an ending from the fact of a process exit, except as a last resort for a draft that
  received no declaration at all - the shape measured on 2026-11-14, when an undeclared draft replayed every 30 s for
  4 min 3 s. Where a declaration exists, the exit leaves the draft alone and says so in the journal.
- The bridge keeps what genuinely outlives a pi process, and this change does not move it: the Telegram transport and
  the delivery state (a draft is closed when it is *delivered*, not when it is published - which is exactly where the
  5.9 defect lived), draft and run identity (`RunRefs.Next`), the run ledger that survives a restart, and the
  ownership of the host process (spawn, stop, revive).
- The pair "publish the ending / close the draft" gets one owner per fact instead of two: the extension says a run
  ended and what its ending was; the bridge says the words reached the chat or did not. Tonight's bug was two owners
  of one fact, each acting on a different clock.
- No reader-visible change to the outcome: one run, one answer, one ending. The change is which side decides, and what
  a process death is allowed to do to an undelivered answer.

## Capabilities

### New Capabilities

None. The behaviour is already specified under other capabilities; what moves is the layer that decides it, which is
precisely what those capabilities hold.

### Modified Capabilities

- `layer-boundaries`: the requirement that says which side decides that a run has ended and what kind of ending it is.
  Today the bridge decides at process exit; the change puts that decision on the harness side and leaves the bridge
  the delivery, the draft state and the process.
- `run-interruption`: the requirements about how an unfinished run surfaces to the reader. The part that must not
  regress: a run whose host died mid-run still surfaces once, with the interruption named, and no draft is left
  replaying.
- `agent-host-restart`: the requirements about ending and raising a host on an accepted ask. The part that changes:
  the declaration that an ask has been answered travels where the bridge can read it after its own process is gone
  (the acted record of `7b28cb6` is the shape), rather than living in the memory of the process the act ends.

## Impact

- `internal/manager/manager.go` - 3056 lines, with 4 `EmitRun*` methods and 12 call sites being the whole surface
  through which a run's terminal event reaches the interface today.
- `internal/ui/telegram` (39 475 lines across the package) - the draft machine: replay, `outcome=refused` closings,
  the delivery that decides when a draft mark comes off.
- `tools/agent-extensions/workbench.ts` and `openspec-core.js` - 4362 lines together, the five hooks that already
  carry the policy decided tonight (the self-restart ask, the OpenSpec loop, the briefing and the reminder).
- `internal/agent/pi/protocol.go` and `internal/contract` - the events crossing the boundary; a declaration of an
  ending needs a channel that survives the process it describes, which is where the design questions are.
- Depends on the two fixes already in the tree (`7b28cb6`, `2ff26f1`): they make the present arrangement safe to run
  while the boundary moves. They are not this change and this change does not undo them.

Open questions belong in `design.md`, not here: whether draft ids stay Go-allocated once the extension declares
endings, and what the bridge does when a declaration never arrives because the process was killed rather than settled.
