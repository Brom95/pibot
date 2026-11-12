# The woken cold start, read before any work — 2026-11-12

This is the reading row 3.2 asked for: a restart that actually happened, and the run that came back into it.
Nothing here was written afterwards from memory; the two calls and their output are the record.

## The window

The bridge was restarted at 2026-11-12T13:41:48Z (`ExecMainEnterTimestamp` of `pibot.service` reads
16:42:04 MSK; the deploy row E26 lives from 2026-11-12T13:41:41.720Z). The process that woke into this session
carried commit `0fae82f`, so it was the first process to carry the reboot sentence row 3.3 put into the bridge:
«Before taking any of it back up, read where you stood».

The reboot notice arrived at 2026-11-12T14:45Z. The run began with it, and this is what it did.

## The first calls, in the order they were made

1. `node tools/measure/where-i-stood.mjs --last=2` — the reading, as the notice says.
2. `vcc_recall mode='touched'` — the door the reading names for the turns themselves.
3. `git status --short` and the clock — the one thing the reading could not answer: what stands changed *right now*.

Nothing else came before them. No commit was re-made, no test suite re-run, no row re-ticked.

## What the reading answered

- `0fae82f bridge: a woken run is sent to the reading...` and `af92c16 openspec: the recorder's flag rows...` —
  both landed, so the flag-recorder work and the bridge sentence were not touched again.
- Open rows per change, counted from the files: 1 in this change (3.2, this row), 1 in the settle check (4.2),
  11 in the tool-surface change, 26 in the layered-architecture one, 9 in the harness-reload one, and the review
  change fully closed.
- `E26 [new-session] ... live from 2026-11-12T13:41:41.720Z` — the deploy moment, so the next measurement window
  is cut there and was not guessed.
- The settle tail: two settles declined, nothing open.
- The dirty file: `openspec/changes/the-agent-reads-where-it-stood/tasks.md` — the note of row 3.3, closed a
  minute before the restart and not yet committed. Without the reading this is exactly the thing a woken run
  re-does: it looks like an unexplained change, and a careful agent re-ticks or reverts it.

## What was not redone because of it

- Row 3.3's Go work: build, vet, the two `TestRebootNotice` tests and the commit — all named by the reading as
  already landed, none repeated.
- The effects journal was not appended to again. The reading prints the last row (`E26`), and that is the fact
  the append would have carried.
- The hand-tick guard's rows (10.1-10.3, 10.7) were not re-measured: their numbers sit in the rows, and the
  reading says where each thing lives.

## What this row does not prove

One cold start, one run. The row's own claim was that the first three calls are the reading, the recall and
nothing else - that happened, and it happened because the bridge said so in the sentence the run reads first,
not because the run remembered to. The number of future cold starts that obey is not knowable from here; the
census counts it as it goes (`bash-census --effect=E26`, and the reboot sentence is what the share moves on).
