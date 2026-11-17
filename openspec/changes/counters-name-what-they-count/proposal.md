## Why

Three instruments in this session printed a confident number for a class they did not measure, and the session
analysis read them out of the transcript rather than out of memory (the numbers and the reading command are in
`research-session-analysis-2026-11-18.md` beside this proposal).

The first is the session counter. It prints 88 shell readings of planning files for this session, from a pattern
that matches any command touching a path under `openspec/changes/` or `openspec/specs/`. In this session those
paths were mostly documents no door answers: the research note, the two report files of the prose pair, the spec
delta. Re-measured with a classifier that looks at file names, 36 commands touch an OpenSpec path without naming
a planning file, and 123 name a planning file - and that second number itself counts commit messages. Both
numbers are untrustworthy in opposite directions, and the printed one gets quoted in reports.

The second is the wasted-move class. A `grep -c` written to prove an absence exits 1 exactly when the answer is
the wanted one, and the counter files it as a wasted move: the window prints 9 wasted of 80 calls, and reading
the 9 lines by hand finds 2 real mistakes. A run that checks its own invariants looks worse than one that checks
nothing.

The third is a text measure in the change that closed an hour earlier: the prose tell-detector used `\b` word
boundaries, and in JavaScript `\w` is `[A-Za-z0-9_]`, so around Cyrillic there is no boundary at all. The first
version matched nothing in Russian text and printed zeros that read as a clean bill of health. That one is
already fixed and pinned by tests; it is recorded here because it is the same shape.

Two more readings of the same session concern the doors rather than the counters. `openspec_write` with
`group: "2"` placed a row under the third heading, and the CLI's strict check said so: `Task "2.2" is under
group 3, but its leading number points to group 2` - the third sighting in a month, and the repository already
promises the right behaviour in the requirement "A written row joins the shape of its checklist", so it is a
broken promise rather than a missing norm. And a chained shell line that mixed a guarded `openspec validate` with
`git add -A && git commit` was refused as a whole, which is right, and the commit silently did not happen: the
refusal names the tool to use instead and says nothing about the rest of the line.

## What Changes

- The session counter's shell-reading class names the files it means: the checklist, the proposal, the design, a
  spec delta and the work record. A document no door answers - a research note, a report file - is not counted in
  it, and the printed line says which class produced the number.
- An expected absence becomes its own class: a check whose answer is "zero matches" is reported as a check that
  passed, not as a wasted move.
- The row door places a new row under the group heading it was given, and the strict checklist check stops
  warning about a mismatch. The existing requirement is widened with the scenario the tests will pin: several
  rows added across two groups in one run must land in the order the file's groups hold them.
- The guard that refuses a covered OpenSpec verb in the shell says in its answer that the whole line was refused
  and what therefore did not run, so a state change chained after a guarded command is not lost in silence.
- Nothing in this change adds a tool. Every remedy sits in an instrument or a door this session already used.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `agent-tool-review`: the requirement that makes the session instrument count the doors called and the shell
  readings they were to replace now also requires that each class names what it counts, and that a check
  expecting an absence is not counted as waste.
- `openspec-workflow-access`: the requirement that a written row joins the shape of its checklist gains the
  placement scenario it already promises; the requirement about a shell run of a covered question gains the
  sentence that a refusal stops the whole line.

## Impact

- `tools/measure/session-scan.mjs` and its test: two classifier changes, each with a test written first.
- `tools/agent-extensions/openspec-core.js` plus `openspec-addrow.test.js`: the insert point of a new row; the
  tests pin the number and the indent today and pin nothing about placement.
- `tools/agent-extensions/workbench.ts` (or the module holding the refusal text) plus its wiring test: one
  sentence in the refusal.
- Numbers this change is measured against are in the research note: the same transcript must print the corrected
  classes, and the last-80 window must print 2 wasted moves rather than 9.
- Out of scope: the reach view of the same instrument (it worked and printed what it was asked), and the open
  sighting about the Russian word «изменение» in the prose tell-detector, recorded in the previous change's work
  record for whoever edits that instrument next.
