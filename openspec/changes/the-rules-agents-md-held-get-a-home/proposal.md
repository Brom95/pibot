# the-rules-agents-md-held-get-a-home

## Why

`AGENTS.md` stood at the head of this checkout and left the tree on 2026-12-03 at the reader's word
(«закосить отсутствие AGENTS.md, чтобы следующий агент не удивлялся»). No change of this store - archived or
open - names that removal, so this proposal is the account of it. The file left the other places too: the
`pi-workbench` repository retired its own copy in its own commits, and the agent home holds none -
`ls /home/brom/.pi/agent/AGENTS.md` answers "No such file or directory", which
`tools/agent-environment/installer.test.mjs` and `tools/agent-environment/provenance-claims.test.mjs` now guard
by refusing a run of that layer that names a rules copy at all.

Where each block of what the file held stands today (measured 2026-12-03):

- **Where a work item lives** - accepted work in `openspec/changes/`, a queued item is a proposal with no rows, no
  work list in a file no tool reads. Carried by `openspec/specs/change-work-record/spec.md`,
  `openspec/specs/change-work-continuity/spec.md` and the OpenSpec entry skill the standing rules text names.
- **Where knowledge lives** - the specs are the home of the layer rules and there is no architecture document.
  Carried by `openspec/specs/layer-boundaries/spec.md` and the arrow table `architecture_test.go` checks.
- **How a run writes a test** - partly carried: the section `What a test is held to` in
  `~/.pi/agent/packages/pi-workbench/skills/working-with-code/SKILL.md`, which
  2026-12-03-test-holding-rules-compact wrote in the `pi-workbench` repository.
- **Two rules it held answer no live text:**
  - *No real time in tests* - a test does not wait on a production interval or on a wall clock; a fixture's own
    numbers are measured and named, and a sleep a test needs stands in milliseconds.
    `grep -rn -i 'real time'` over `pi-workbench/skills`, `pi-workbench/rules`,
    `~/.pi/agent/MACHINE_RULES.md` and `~/.pi/agent/RULES.md` answers one line, and that line
    (`skills/openspec-row-evidence/SKILL.md`) is about reading evidence, not about a test's clock.
  - *A test goes with the code it guards and lives in the unit that holds that code* - the split between an
    extension unit's own `.test.mjs` beside it and the bridge's Go tests under `internal/`.
    `grep -rn -i -e 'lives in the unit' -e 'unit that guards'` over both copies of the workbench skills answers
    no file.
- **18 comment lines in 15 Go files** under `internal/` still cite `AGENTS.md` as the authority for a rule
  (`grep -rn 'AGENTS\.md' internal` measured 2026-12-03), so the tree points at a file that is no longer in it.

This is queued work: a proposal and no rows yet, so the next run picks it up from the checklist rather than from
memory.

## What Changes

- The two rules with no live home are written into the section that already carries test-holding rules -
  `skills/working-with-code/SKILL.md`, `What a test is held to` - in the `pi-workbench` repository, whose own
  rules say a skill body moves through a change.
- The 18 citations are re-read against the live home of the rule each quotes: a citation that names a home is kept,
  a citation that names nothing is rewritten to the live home or dropped.
- `openspec/specs/` states for this checkout what a run reads as the source of how it behaves: the specs for what
  the project is and owes, the standing text the workbench composes and the skills it installs for how a run
  behaves, and `rules/retired-rule-lines.md` in the `pi-workbench` repository for a line that left.

## Capabilities

### New Capabilities

- `agent-rules-home` - what a run of this checkout reads as the source of how it behaves, and the fact that the
  checkout holds no rules file of its own.

### Modified Capabilities

None.

## Impact

- `pi-workbench/skills/working-with-code/SKILL.md`, through a change in that repository.
- The comments in 15 Go files under `internal/` that cite `AGENTS.md`.
- `openspec/specs/agent-rules-home/spec.md` once this change's rows run.
