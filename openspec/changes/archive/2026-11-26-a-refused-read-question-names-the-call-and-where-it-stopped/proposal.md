# a-refused-read-question-names-the-call-and-where-it-stopped

## Why

Two answers of the reading door leave the caller to guess.

1. A call that puts an action's argument at the wrong level is answered with the corrected call - but on a batch
   question the corrected call names no action. Measured 2026-11-26 against the installed door: `openspec_query
   { calls: [...], store: "pi-translator" }` was answered «"store" arrived at the top level of the call; an action's
   own arguments belong under args, as `{ action: "", args: { store: ... } }`» - the shape it hands back carries an
   empty action, so the caller has to work out which of its own questions the fix belongs to. The refusal for one
   batch element names the element number and no action at all (`units/workbench/index.ts`, the two stray-argument
   refusals).
2. A whole-tree strict check reads as a verdict about the project when it is a verdict about a few items. Measured
   2026-11-26 in this root, which holds ten queued changes with no `tasks.md` and no delta: the CLI run
   `openspec validate --all --strict --json` printed 27192 characters of per-item verdicts and exited 1, and the
   door answered only «openspec exited 1: ERROR file: Change must have at least one delta. No deltas found.» - no
   item named, no counts, and no way to tell that the refusal touches the queued changes rather than the finished
   ones.

## What Changes

- A refusal of a misplaced argument names the action it belongs to: the element's own action for a batch entry, and
  the actions the list carries when a `calls` question is refused at the top of the call.
- A whole-tree validation reads the per-item verdicts the CLI printed and names the items it refused, with the
  counts the CLI printed, and points at the question that asks one item on its own.
- No new argument and no new action: the same two questions, answered with what they actually ran into.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `openspec-workflow-access`: `A wrong argument is answered with the arguments that action takes` gains the batch
  cases, and `The strict check is askable of the read door` gains the whole-tree case that names the items it
  refused.

## Impact

- `units/workbench/index.ts` (the reading door's two refusals and its validation answer), `units/workbench/openspec-core.js`
  (the reading of the CLI's per-item verdicts) and a test file beside the door's other guards.
- `openspec/specs/openspec-workflow-access/spec.md` after the archive of this change. The queued change
  `the-tool-specs-move-to-the-extension-that-writes-them` moves this capability into the repository that writes the
  doors, and it carries the mended text with it.
- Every run that asks a batch question or a whole-tree check.
