# Proposal

## Why

This repository keeps its work list in a markdown file beside the system that owns work. BACKLOG.md carries 556 lines
and 44,609 bytes (measured 2026-11-26) while `openspec/changes/archive` holds 194 changes with their measurements.
The file re-lists six items the archive already closed, carries four live ideas that were never turned into rows, and
makes a claim that is no longer true: under Q1 it calls the per-checkpoint narration table re-runnable through
`tools/agent-measure/thinking-narration-scan.mjs`, and that script is not in the tree today, so nothing re-runs it.
Two stores of the same work drift, and the one a run reads first is the one no tool validates.

The reader's word of 2026-11-26: a backlog is created with OpenSpec's propose step, not with a file.

## What Changes

- BACKLOG.md is retired. Each live item it holds becomes an active change carrying its own proposal: a job a run keeps
  alive across turns (F1), which limit of /files bites (F2), a python door shaped like bash (F4), the skills a run is
  told about (Q3), and the architecture document that restates what the layer specs already hold.
- A change whose proposal is written and whose checklist holds no rows is a backlog item, and the answers a run reads
  name it as one. **BREAKING** for the check over this repository's work files: as it stands today it fails such a
  change for having no checklist at all.
- The reader's rules of 2026-11-26 land where a run reads them. AGENTS.md carries the project's: a test lives with the
  code it guards and nowhere else, mergeable tests are merged, an extension that answers without the bridge lives in
  its own repository, project knowledge lives in `openspec/`. The standing machine rules composed by the workbench
  name the two homes a run writes into: OpenSpec for what the project is, AGENTS.md or the workbench for how a run behaves.
- The check over the repository's work files stops being an untracked shell script (`scripts/openspec-work-check.sh`,
  never committed) and becomes a measure with a test beside it.
- Numbers the retired file carries that no archived change quotes move into the change opened from the item they
  belong to. Numbers an archived change already quotes stay there. The claim of re-runnability is not revived: the
  reader's standing word on the narration is that this repository does nothing about it, and an instrument nobody
  runs is not brought back to keep a sentence true.

## Capabilities

### New Capabilities

None. The work belongs to `openspec-workflow-access`, which governs how a run reaches its own planning, and to
`agent-tool-review`, which governs the check over this repository's work files.

### Modified Capabilities

- `openspec-workflow-access`: a backlog item enters the project as an active change whose proposal is written, and the
  active-change answer says which changes are backlog and which carry work.
- `agent-tool-review`: the requirement «A check that reads the project's own work files survives the work finishing»
  gains the backlog state, so a change with a proposal and no rows is read as queued work instead of a failure.

## Impact

- `openspec/changes/` — five change directories opened from the backlog's live items, each with its own proposal.
- `BACKLOG.md`, `discussed-features.md`, `scripts/openspec-work-check.sh` — removed.
- `tools/agent-measure/openspec-work-check.mjs` with `tools/agent-measure/openspec-work-check.test.mjs` — the check and
  the test that names what it must fail on.
- `AGENTS.md` — the reader's rules of 2026-11-26, replacing the note that names BACKLOG.md as the place a split waits.
- `tools/agent-extensions/workbench.ts` — `MACHINE_RULES_BLOCKS` names where a run writes knowledge and where a test belongs.