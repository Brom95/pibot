# Design

## Context

See proposal.md - Why. Both answers exist today in the reading door: the misplaced-argument refusals are composed in
`units/workbench/index.ts` (the whole-call one and the per-element one inside the batch loop), and the whole-tree
check is `openspec validate --all --json` built in `units/workbench/openspec-core.js` for a validation question
with no item. The CLI's own answer to that command carries `items[]` with `id`, `type`, `valid` and `issues[]`,
plus `summary.totals` - measured 2026-11-26 over this root: 27192 characters, exit 1.

## Goals / Non-Goals

- Goal: every refusal these doors give can be turned into the next call without re-deriving it.
- Goal: a verdict about a few items never reads like a verdict about the project.
- Non-goal: no per-item loop over the whole tree - the CLI's own `--all` run stays the command the answer names, and
  re-running every item would cost a CLI call per change to answer a question the CLI already answered.
- Non-goal: no change to what `strict` means or to which flag rides the command.

## Decisions

1. **Name the action in the corrected shape instead of printing an empty one.** For a `calls` list the answer names
   the actions the list carries; for one element it names that element's action. Rejected: accepting `store` at the
   top level of a batch call - the CLI takes one store per question, and a top-level store would silently apply to
   questions the caller meant for different roots.
2. **Read the per-item verdicts out of the answer the CLI already wrote.** `wholeTreeVerdicts` in
   `units/workbench/openspec-core.js` parses the CLI's own JSON - the items whose `valid` is false, their issues,
   and the counts in `summary.totals` - and the door quotes them. Rejected: skipping changes whose artifacts are
   unwritten, which would hide a real state of the tree; and re-validating item by item, which multiplies CLI calls
   to say what one call already said.
3. **The text stays in the bridge for now.** `openspec-workflow-access` is where these two requirements are written
   today, even though the doors are written in pi-workbench. Rejected: writing them as a new capability in
   pi-workbench, which would collide with the queued move that brings the whole capability across.

## Risks / Trade-offs

- [The two changes touch one file in pi-workbench] -> the mends sit in different refusals and different tests; the
  queued move carries both texts across in one pass.
- [A CLI that stops printing per-item JSON] -> `wholeTreeVerdicts` answers `ok: false` and the door falls back to
  the CLI's own words, so a CLI that changes its shape changes the answer rather than silently losing the verdicts.
- [A whole-tree answer with many refused items] -> each message is kept to 400 characters and the whole answer to
  the bound this tool already keeps.

## Migration Plan

No deployment step. The installed copy of the extension is what a running session uses, so the new answers appear in
the next session started after the unit is reinstalled.
