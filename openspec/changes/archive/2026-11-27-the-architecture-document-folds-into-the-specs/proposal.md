# Proposal

## Why

ARCHITECTURE.md (24 385 bytes measured 2026-11-26, 24 401 bytes and 259 lines measured 2026-11-27 by row 1.1,
seven headings) states rules the specs already hold: openspec/specs/layer-boundaries carries 16 requirements and
harness-boundary 6, and architecture_test.go guards the same rules from a third copy - its own tables of allowed
and transitional arrows. Three places holding one rule is how a rule goes false in two of them, and row 1.1 found
the document already false in three places: two guard tests it names do not exist, no row for internal/translate,
and a startup order that no production call site performs.
The reader's rule of 2026-11-26: the source of truth about the project is openspec.

## What Changes

- The facts only the document carries moved into the specs that own them: the arrows each package may cross with
  the reason every transitional edge is signed for, what the composition root decides and hands down, who states
  an ending and who closes a draft, the order the drain spends its window in, and the agent surface installing as
  one declared package.
- The guard reads one table. architecture_test.go keeps its teeth - a violating import still fails it - and the new
  test TestTheSpecTableNamesEveryEdgeTheGuardCarries fails when the table the spec states and the table the guard
  checks are not the same table.
- ARCHITECTURE.md goes away. What stays is one pointer in AGENTS.md naming the capability specs as the place the
  layer rules live, and every reference that named the document names a spec instead.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `layer-boundaries`: the arrows with the reason each edge is signed for, the identity-conversion pair, the one
  home of the run record, what the composition root raises and hands down, and the order between stating an
  ending and closing a draft become requirements there instead of prose beside them.
- `run-interruption`: the order a drain spends its window in, step by step, with the case where a step is reached
  with no time left.
- `project-workspace-layout`: the agent surface installing as one package the harness declares - the package the
  installer writes, the manifest that names exactly the units that run declares, and the record beside it.

## Impact

- openspec/changes/the-architecture-document-folds-into-the-specs/specs/{layer-boundaries,run-interruption,
  project-workspace-layout}/spec.md - 9 ADDED requirements between them.
- architecture_test.go - one added test and its readers; the arrow tables themselves did not change.
- ARCHITECTURE.md - removed, once every fact it held stands somewhere the tools read.
- openspec/specs/project-workspace-layout/spec.md - the Purpose the archive left as a placeholder replaced (an act
  outside the checklist rows, named in row 2.6's evidence).
- AGENTS.md - the pointer naming the specs as the home of the layer rules; internal/agent/agent_test.go,
  internal/config/config.go and internal/config/translator_config_test.go - their comments repointed at specs.
- No Makefile exists in this repository (row 1.2: grep over pibot/Makefile answers No such file or directory); the
  guard runs as go test ./..., which is what an earlier session report called a build target.
- The unfinished seam consumption the document's debt section carried is queued as its own change, so removing the
  document leaves it in a place the tools read rather than nowhere.

## Open decisions

Row 1.1 says which capability each heading of the document moves into, and rows 2.1-2.6 wrote them: layer-boundaries
took headings 1, 2, 3, 4 and 7; run-interruption took heading 5; project-workspace-layout took heading 6. The
counted figures the document printed (11 227 production lines in 34 files, 173 methods on *Bot, 272 sites across
68 names) were deliberately not moved into a spec: no test computes them - the document says so at its own lines
16-21 - and they stand in the evidence of the archived layered-module-architecture. What the document claimed and
the tree does not do (the missing guard tests, the missing internal/translate row, the unwired startup
reconciliation, the stale install-record name, the workbench unit this installer no longer ships) is recorded in
the evidence of the row that found it rather than copied into a spec as a rule.

What waits on the reader: the archive of this change, which is his named word, and the queued seam-consumption
change - whether he wants that debt worked at all.
