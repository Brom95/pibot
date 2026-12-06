# The goal keeps up with the work

## Why

The work record of a change is how a session knows whether the change is being worked at all. Measured in this
checkout on 2026-11-16: the goal of `render-agent-markdown-whole-in-telegram` sat at `paused` across two bridge
restarts while the work was in fact being carried on, and the reason it could not be put back to `active` was
written out by the tool itself - "an active goal names the session that took the change, and this process was
given no session to name". The holder was being read from `process.env.PI_SESSION_ID`, which pi hands to a tool's
subprocess and not to the process the extension itself runs in, so the name the record wanted was empty in every
process that restarted the session. A state that cannot be reached from the process doing the work is not a state
of the work; it is an artifact of the transport.

The reader's word on 2026-11-16 is that the goal has to be near-always set: it resumes when the work continues and
when the block that held it down is lifted, and it lives in the change's record rather than beside the session.

## What Changes

- The holder of an active goal is taken from the session the harness says this extension is running in, not from a
  variable in the environment of a subprocess. A call that sets a goal active no longer refuses when no such name
  is to be had: the goal is written, and the answer says in words that the holder is unnamed.
- The calls that advance a change's work - closing a row, lifting a block - carry that change's goal back to
  `active` when it is `paused` or `blocked`, with the reason saying which call returned it. The goal stays where it
  was when open rows of the change are still blocked, and the answer names the rows that hold it down.
- A change whose record holds no goal at all gains one, active, at its first advancing call. A change with rows
  being closed has work being carried on, and saying nothing about that is the silence this change removes.
- `openspec_row_close` now writes one line of the work record - the goal - and says so in its answer. Everything
  else it writes stays as it was: the row, its tick, and the evidence note in the checklist.

## Capabilities

- `change-work-record`: the goal state becomes reachable from any process that works the change, and the calls
  that advance the work own the goal's return to active.

## Impact

Code: `tools/agent-extensions/openspec-core.js` (the goal rules in `renderWork`), `tools/agent-extensions/workbench.ts`
(the holder read from pi's own session manager, the refusal cut out, the advancing calls carrying the goal).
Tests: `tools/agent-extensions/openspec-core.test.js`, `tools/agent-extensions/workbench.wiring.test.mjs`.
Tool text: the description of `openspec_row_close` says it writes no OpenSpec file but the checklist; it will say
which record line it writes beside the tick.
No Go code of the bridge is touched.
