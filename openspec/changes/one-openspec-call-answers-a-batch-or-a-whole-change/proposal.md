# One OpenSpec call answers a batch, or a whole change

## Why, measured

Two things cost calls today, both measured this evening.

**A question at a time.** The window `08:39 -> 20:10 MSK` (the same one `tools/measure/openspec_shell_leakage.py`
prints) held 80 calls to `openspec_query`: changes 24, rows 25, validate 20, status 4, linked 4, artifact 1,
instructions 1. Picking a change back up after a restart - the first thing every run does - is four questions about the
same thing: what rows are open, what do their Verify lines demand, what state are the artifacts in, is the change valid.
Four calls, four round trips, four answers that only make sense together. `repo_read` in this repository already
takes a list of lookups in one call, and that is the shape the reader asked for here too.

**The linked answer says less than its own spec promises.** The requirement `openspec-commands-as-agent-tools` added
(specs/openspec-workflow-access/spec.md line 64) says:

`The system SHALL answer, in one call, the linked set of a change: its open rows with their Verify lines, the status of
its artifacts, the spec capabilities its delta touches, and the validation result.`

What `linked` answers today is the CLI's `status --change X --json` plus one appended line of open counts across
active changes (`tools/agent-extensions/openspec.ts:411-417`), and the closed row's own evidence lists exactly that:
`root, schemaName spec-driven, changeRoot, the four artifact paths with their statuses, and the per-change open counts
appended` (parent change tasks.md line 42). No rows, no Verify lines, no delta capabilities, no validation. The promise
is in the spec and not in the answer.

## What changes

- **`openspec_query` takes `calls`**: a list of `{ action, args }` answered in one call against one root, in the
  order given, each answer under its own heading, every clipping rule of a single answer kept per element. A list over
  the cap is refused whole, naming its length, with no CLI run at all. A batch writes nothing - the write path stays
  behind `openspec_row_close` and `openspec_change` alone.
- **`linked` answers the promise**: identity (root, schema, change name), the artifact states in the CLI's own words,
  the open rows with their Verify lines from the row parser, the spec capabilities the change's delta touches, the
  validation of the change, and the row counts - each part stamped with the command or the file it came from.

## Capabilities

- **Modified**: `openspec-workflow-access` - one requirement added for the batch, one for the whole-change answer.
- **New**: none.

## Out of scope

- **Artifact writing.** A proposal, a spec delta and a design stay the agent's own writing; this change makes the
  questions cheaper, not the answers for them. `openspec_change` already opens a change and archives one, so the
  reader's "tools to create a change" is in the tree today and stays as it is.
- **A CLI batch protocol.** The CLI answers one question per run; the composition lives in the wrapper, as it already
  does for `changes` and `rows`.
