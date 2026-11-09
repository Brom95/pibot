# Design

## D1. The batch is the shape this repository already has

`repo_read` takes `calls` - a list where one call carries several lookups - and it is the pattern the reader named
again for OpenSpec. So `calls` it is: an array of `{ action, args }` objects, `path` once for the whole list, and
each element answered through exactly the code path a single call takes. Nothing about a single call changes, so nothing
about a single call's tests moves.

## D2. A list has a length, and the refusal says it

Each answer is clipped at `maxAnswerChars` as today; on top of that the whole answer is capped, and the cap is what
makes a batch safe to reach for. Over the cap the whole call is refused with the count in the refusal and 0 CLI runs -
a half answer to a list of questions is the kind of wrong number a report would repeat. The cap for the number of
questions lives in the core table next to `ACTIONS` so a test names it, rather than being a number in prose.

## D3. A batch is read-only, and the test proves it

The batch branch resolves the root once, runs the actions, and has no route to a write: the same guard that keeps
`openspec_query` from ever writing a file is asserted again over a batch of three, on scratch fixtures, checking the
files' bytes before and after.

## D4. The whole-change answer composes what the tool already asks

Four questions, three of them already implemented: `status --change X --json` (the CLI's own words), `rows` (the
row parser over `tasks.md`) and `validate` with the change as item. One read is new: the names under `specs/`
inside the change directory, which are the capabilities its delta touches. `linked` returns the parts in fixed
sections, each stamped with where it came from, so a report can quote a part without quoting all of it. One root, five
parts, and the rule the promise states: after a restart, one call is enough to pick the work up.

## D5. Two requirements about the same answer, and which one survives

`openspec-commands-as-agent-tools` (finished, not archived) adds `One call returns what is linked to a change`,
which promises less than this change's `A linked answer carries the whole change`. The reconciliation is this: the
wider text survives, the narrower one is dropped at archive time, and the archive order decides who edits what - if the
parent archives first, its spec gains the wider text when this change archives; if this one archives first, its delta
carries a MODIFIED against the parent's requirement. Row 3.1 exists so the decision is made once, in the open, instead of
two requirements saying different amounts forever.
**The reconciliation, measured 2026-11-10 rather than planned.** The parent archived first -
`openspec/changes/archive/2026-11-09-openspec-commands-as-agent-tools` - so the main spec
(`openspec/specs/openspec-workflow-access/spec.md`) already carries its narrower requirement, and this change's delta
now MODIFIES it under its own name instead of ADDING a second requirement about the same answer. The base scenario
`Picking up a change after a restart` is copied into the MODIFIED block verbatim, because a MODIFIED block replaces
the whole requirement and archive refuses to drop a scenario the spec still has. The text that was dropped, quoted
from the main spec: "The system SHALL answer, in one call, the linked set of a change: its open rows with their Verify
lines, the status of its artifacts, the spec capabilities its delta touches, and the validation result." The surviving
text is the wider one - identity, the CLI's own words for artifact states, the row counts, and every part stamped with
the command or file it came from - together with that copied scenario and the two this change adds (`A part has no
answer`, `The counts ride with the parts`). One requirement survives, in one place, and when this change archives its
row 3.1 evidence quotes the surviving text, which is what the archive syncs into the main spec.

