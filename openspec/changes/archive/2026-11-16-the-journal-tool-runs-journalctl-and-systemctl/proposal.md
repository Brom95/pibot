# The journal tool runs journalctl and systemctl

## Why

Measured on this machine on 2026-11-16: every action of `service_journal` answered with another program's words -
"journalctl refused the reading (exit 1): error: unknown command 'journalctl'" and "systemctl refused the unit list
(exit 1): error: unknown command 'systemctl'". The journal core builds the right argument vector, and the wiring hands
it a runner that spawns the OpenSpec binary with that vector as its arguments: `journalctl` arrives as a subcommand of
a program that has never heard of it. The tool's unit tests pass because their runner is a fake that answers the core
without recording which program it was asked to run; the live script `journal.live.mjs` spawns the head of the vector
correctly, which is why the reading was believed to work.

The cost was measured the same day. A session that needed one fact - does restarting the unit carry the artifact now on
disk - asked the tool once, was refused, and rebuilt the answer by hand with `systemctl show`, `stat` and `strings`:
one refused tool call and three shell calls, twice in one session. That is the "23 hand-built journal calls in one
session" the tool exists to remove, arriving again in a smaller shape.

## What Changes

- The journal tool's runner starts the program named at the head of its argument vector (`journalctl`, `systemctl`);
  the OpenSpec tools keep the runner they have today.
- Every answer names the program it ran and the scope flag it passed, so a number in the answer can be traced back to
  a machine command.
- The wiring test asserts the program the tool asked to start, not only the answer the core produced: its fake runner
  records the program and the vector it was handed.
- `state` gains an optional `marker`: the bytes of the artifact the unit's start command names are read and the
  marker's occurrence count is reported with the artifact path. This is the reading that cost a hand-built `strings`
  call.

## Capabilities

- MODIFIED `machine-journal-reading`: the tool answers what artifact a unit runs and whether the process carries it,
  now naming the program it ran.
- ADDED `machine-journal-reading`: a reading runs the program it names, and a machine without one of them is refused
  with that program named.
- ADDED `machine-journal-reading`: the artifact on disk can be asked whether it carries a marker.

## Impact

`tools/agent-extensions/workbench.ts` (a runner that starts the program at the head of the vector, used by the journal
tool alone), `tools/agent-extensions/journal-core.js` (the program stamp in every answer, the marker reading),
`tools/agent-extensions/journal.wiring.test.mjs` (the assertion about the started program),
`tools/agent-extensions/journal.live.mjs` (the marker question), and `openspec/specs/machine-journal-reading/spec.md`
when this change is archived. No Go code: the tool is agent-side.
