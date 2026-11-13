# A run about to settle is asked once about what it left open

> WITHDRAWN 2026-11-13, on the Master's word, given as the answer to one question about the last open row. The 16 closed
> rows built the apparatus that the same sweep removed: `finish-guard` standing at `agent_before_settle`, `run-guard`
> reporting after `agent_settled`, and the account in `~/.pibot/journal/settles.jsonl` that their decisions wrote. Row
> 4.2 - "a reading names the ask's price in a live window" - measures an ask that no longer exists: it cannot be closed
> by anybody, and it is not to be implemented. The direction survives as a duty in words, carried by the machine-wide
> skill `openspec-pipeline`: a run that stops short either closes its open rows with `openspec_row_close` and their
> measured evidence, or says in the final message why they stay open. The delta under `specs/agent-working-rules` is
> deliberately not synced into `openspec/specs/` - that capability was withdrawn on the same word.

## Why, measured

Six installed extensions stand on the edges of pi's loop and none of them decides whether a run goes on:
`route-guard` (the `tool_call` gate and its note), `artifact-hints` (`tool_result`), `openspec` (a pointer for
the shell), `user-ask` (tools), `repo-index` (tools), and `run-guard`, which watches `agent_start`,
`message_end`, `tool_execution_end`, `agent_settled` and can only *report* afterwards — its count of records
that break off with the answer unwritten is the whole of its influence. The machine measures the finish and
does nothing at the moment the finish happens.

What is measured at the boundary is not clean either. In the window this change starts from
(`bash-census --since=2026-11-12 00:00`, 407 calls): `tool_call` refused **9** times, `tool_result` answered
**13** times and annotated **58** calls, and `agent_settled` saw **12** runs end. Of the **4** calls the
finisher named as its own in that window, none was a decision about whether the run was finished — that
number is still only a record of what the answer was, the open question row 5 of
`the-agent-reviews-its-own-work` says.

The cost of settling short is visible in the same window. Four times in one day I wrote a report and stopped
while the change still had rows open; twice the last thing a run did was edit a file, with the test suite it
had been running all session last run *before* that edit — so the run reported green tests it had not run on
its own change. Nothing between those moments and the settle boundary said anything.

pi gives that moment to an extension. `agent_before_settle` is the last boundary where an extension can act:
it receives the run's own draft entries, and it may return entries of its own plus `continue: true`, which
"ensures one next provider request for that boundary invocation" — and pi says plainly that an unconditional
`continue: true` is re-evaluated after the next response "and can create an endless loop"
(`docs/extensions.md`, pi 1.5.2, the `agent_start / agent_end / agent_before_settle / agent_settled` section;
the event and its `BoundaryResult { entries?, continue? }` are in
`dist/core/extensions/types.d.ts:799-825, 1106, 1252` of the installed release). So the ask has to be built
from what the run itself left open, asked once, and priced in the journal.

## What changes

An extension owns the settle boundary and spends **at most one continuation per run**, on what the run's own
account says is open. Everything it reads it already has in the session projection or in a file the run
it itself named, so the boundary stays cheap:

- **The rows of the change this run touched.** If the run's calls named `openspec/changes/<name>/` and that
  change still carries `- [ ]` rows, the ask names the change, counts its open rows, lists the row numbers,
  and offers the two answers the rule already allows: close them with measured evidence, or say in the final
  message why they stay open.
- **A change made after the run's own last test run.** If the run ran a test command earlier and then
  changed files without another test run, the ask names the command the run itself had been using. A run
  that never ran a suite is not asked for one — that is how the false positive on a repository with no tests
  dies.
- **The cap.** One ask per run, and a per-session ceiling of three, both checked before anything is read, and
  an aborted run is never asked (pi suppresses the continuation there anyway).
- **The price is written down.** Every settle decision, asked or not, goes to
  `~/.pibot/journal/settles.jsonl` with the reasons, so the next review compares runs that were asked with
  runs that were not instead of arguing about the mechanism.

## Capabilities

- **Modified**: `agent-working-rules` — one requirement added, *A run about to settle is asked once about what
  it left open*, with the scenarios that fail when the ask is unconditional, when the row list is invented
  rather than counted, when a run that never ran tests is nagged about tests, and when the second settle of
  the same run asks again.

## Out of scope

- **A loop of our own.** pi's loop stays pi's: one turn is one model request, and we do not own turns,
  retries, compaction or the queue. We use the one boundary pi exposes for "the run is about to settle" and
  we spend at most one request there.
- **Driving the next task row.** The stronger form — the extension picking the next open `tasks.md` row and
  continuing until the rows or a budget run out — was the other option the reader was given, and it is not
  this change. It multiplies the endless-continuation risk pi warns about and its cost cannot be read off
  `settles.jsonl` alone.
- **Running the tests.** The ask names the command; the run runs it. The extension never executes anything,
  so the boundary cannot hang a settle behind a build.
- **The review phase.** `self-review` and the review journal stay where they are; this asks at the moment of
  settling, not after the fact.
