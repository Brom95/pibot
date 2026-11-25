---
name: openspec-pipeline
description: The whole OpenSpec pipeline in one place - the order of the steps, their boundaries, what a Verify line and a row's evidence must contain, and what stays the reader's word. Use when a change of this project is being explored, proposed, worked or archived. Every question itself is answered by a tool (openspec_query, openspec_row_close, openspec_change, openspec_project); nothing here is a command to run.
---

# The pipeline

Six questions, all answered by tools. This file carries only what a tool cannot enforce: the order,
the boundaries between the steps, the quality bar for an artifact, and what belongs to the reader.

- `openspec_query` - what is active and open (`changes`), one change's open rows with their Verify
  lines (`rows`), one change's status and what is linked to it (`status`, `linked`), a spec or an item
  (`spec`, `show`), an artifact's own guidance (`instructions`), plus `validate`, `list`, `context`,
  `schemas`, `doctor`. It never writes.
- `openspec_row_close` - tick one row and write the evidence under it; it refuses an empty evidence.
- `openspec_change` - open a change (`new`) or archive one (`archive`, behind the change name repeated).
- `openspec_project` - which stores exist (`stores`), what a schema's templates are (`templates`), and a
  project root (`init`, behind the absolute path repeated).
- `openspec_install_state` / `openspec_install_update` - the OpenSpec install itself: read it, then plan an
  update in words. Applying that plan stays the reader's step.

## The order, and where each step stops

1. **explore** - read the territory before anything is claimed. The step opens a change (`openspec_change` action=new) when the topic is
   the reader's named work, then answers: what the specs already hold (`openspec_query` action=list with
   `specs: true`, then the requirement itself), what the code already does (`read_symbol`, `ast_grep_outline`,
   the module's tests), what the machine already printed (`service_journal`, `agent_surface`, the standing
   measurement tests), and what no local file holds (web search, the paper, the upstream docs). It ends with
   the findings written down - what was read, what was measured with its numbers, which options the reading
   leaves, and what the explore rules out - in the change's `proposal.md` (its Why names the measured fact) and
   in `design.md` (each option the explore left, with what was rejected). No code, no test, no fix is written
   here, and a change whose proposal claims a fact the explore did not read is not explored.
2. **propose** - `openspec_change` action=new when no change was opened at the explore, then write proposal,
   spec delta, design, tasks. This step
   writes artifacts and nothing else: no code, no test, no fix. Before writing, ask the artifact's own
   guidance of the CLI: `openspec_query` action=instructions with kind proposal | specs | design | tasks
   and the change name. The CLI wrote that text; it is the standard, not this file. The shape *inside* that
   standard - what a section has to carry, how a requirement and a row are named, how a Verify line is
   written so that it can fail, what a MODIFIED requirement repeats - is the skill
   `openspec-artifact-writing`'s; read it, and do not re-derive the shape from the last change you happened
   to see.
3. **apply** - work the rows of one change in order, writing the code the rows ask for. The step opens at the
   work door, not at the checklist: `openspec_work` action=next asks which row is next with its Verify line, its
   files and the notes attached to it, and action=ready asks the preflight before the first edit; neither reads
   `tasks.md` through the shell. A row closes with `openspec_row_close` and its measured evidence; the count of
   open rows is the change's completion criterion, so take it from `openspec_work` action=next or from
   `openspec_query` action=rows and quote it, never from memory. Write every `##` group of the checklist before
   the first row: `kind: "tasks"` writes the whole file, and a rewrite after rows exist replaces them - measured
   2026-11-25, when adding a group dropped three closed rows and their entries in `work.json` went stale.
4. **archive** - `openspec_change` action=archive with confirm equal to the change name. It moves the
   directory and syncs the specs, so it goes only on the reader's named word; a refusal that lists open
   rows is the criterion speaking, not an obstacle to pass.

Pipeline discussion is a chain of questions in both directions. When the reader raises an idea, the answer
is a proposal, a number, or a question - never an implementation done in advance.

## What a Verify line and an evidence line owe

- **The test goes red first, and the evidence names that red.** Write the test, run it, read it fail for the
  reason the Verify line expects, and only then write the code that turns it green. A test written after the
  code agrees with whatever the code happens to do: it cannot say what it would have caught, and the row it
  closes is left unguarded. The note under a closed row quotes the failure the test printed first - the
  assertion that did not hold, the compile error, the missing symbol - before it quotes the count that closed
  the row. Where the row's measurement is not a test (a count from a file, a log line the machine already
  printed, a document), the Verify line says so and the note quotes the number instead.
- A Verify line names something that can be measured after the work: a test file and the case inside it,
  a command and the number it must print, a commit, a line quoted from a log. "Works", "is tested",
  "handled" are not Verify lines; neither is a row without one - that row cannot be closed by anybody.
  How the line is written so that it fails rather than merely points is `openspec-artifact-writing`'s rule,
  not this file's.
- Bounds a test must outrun arrive as arguments; the layer under the test is faked. A test never waits on
  a wall clock, and where a project names its own seams, those seams are the test's.
- A Verify line never routes the measurement through the reader's hands. "Press the stop control mid-run and
  quote the journal", "switch the setting twice and watch a run" are drills, not Verify lines: they prove a
  claim once, to one person, on one morning, and nothing keeps it true afterwards. If a stand-in transport and
  a clock the test moves can produce the fact, the row is a test - take the press through the callback the
  control arrives as, not by writing the setting behind the bridge's back, so the row still proves the control.
  The rows that stay with the machine are the ones only the installed machine answers: which commit the
  running binary carries, what its journal said. Reading what the machine already printed is measurement.
- The agent does not drive the installed daemon to prove a row. The reader's standing word: instead of
  live runs, well-written unit tests - and if something turns out wrong on the machine, he opens a change
  with the bug himself. So a live run is never a step of a plan, and a row whose only proof would be one is
  written as a test instead. Driving the daemon to produce a journal line is a live run; it is his road, not
  the agent's.
- The evidence under a closed row is the measurement in the words you would quote in the report: the test
  named and its result, the command and its number, the commit. A tick with a vague evidence is a row
  that is not closed.
- An investigation of an existing failure (a log, a process, a session file) is a step before the edit, not
  the thing that closes a row.

## The work record beside the checklist

A change carries two files, and they answer different questions. `tasks.md` is the checklist: rows, their
number, their Verify line, and the evidence note under a closed row. `work.json` beside it is the record: what
the work is waiting on, in the shape `openspec_work` writes and reads.

- `goal`: `active`, `blocked` or `paused`, with a `reason` and the session that set it. One project holds one
  `active` goal; a second is refused, because the machine pushing at the work cannot say which change it is
  pushing on.
- `tasks`, keyed by row number: `files` the row touches, `notes` - what the row needs that its Verify line does
  not say, one short sentence each - and `block` with its `reason` and `whose` hands it is in.
- `hold`: which session took the change, and when.

Only the door writes it: `openspec_work` with action `note`, `block`, `unblock` or `goal`. A record edited by
hand is a record the next reader cannot trust, and a row whose `Verify:` line carries a blocker buries the fact
where the status line cannot read it. A row declared `block`ed is stepped over by the hand that offers the next
task, and the reason travels with it; setting a goal to `blocked` or `paused` is one of the ways the pushing at
the settle boundary ends.

## What stays the reader's word

- The archive of a change; a secret he holds; a tap in his Telegram; an update of the installed CLI. None of
  these is a source of measurements for a row: his taps are his choices, not the test surface.
- A root for a project he did not name: `init` runs only with the absolute path repeated in `confirm`, and
  never as a side effect of another question that failed.
- When two active changes touch one capability, the archive order decides whose text survives - say so and
  ask which goes first, rather than letting the second archive overwrite the first.

## The store

A store is an argument of the call (`args.store` on the query, `store` on the two writes), never a flag
carried through prose. Which stores exist is `openspec_project` action=stores - an empty answer is a real
answer and means the project's own root is the one. Ask once per session, then stop asking.

## At the settle boundary

A run that stops short still owes an answer about the work it left open. Before the final message, take the
count of what is open from `openspec_query` action=rows for the change this run worked in - never from memory -
and do one of two things with it: close the rows with `openspec_row_close` and their measured evidence, or say
in the final message why they stay open and whose hands they are in. A row left open silently is the one thing
this file does not allow, whatever the reason it sounds like at the moment.

## The report

Numbers and quotes come from tool answers taken in this run: the open-row count of every active change
from `openspec_query` action=changes, the evidence from what was measured. State what is done, what is
left, what is blocked and by whose hands. A row is never ticked to make a report look finished.

## Where this skill ends

It ends at the archive: once `openspec_change` (action archive) has moved the change and rewritten the specs,
the change is finished work and the session goes back to plain reading, measuring and reporting. A run that
hands back an open change is mid-pipeline, not at its end - the checklist and the work record carry it, and
the report says what waits on whose hand. After the archive, the only thing this file still asks for is the
session analysis it offers.
