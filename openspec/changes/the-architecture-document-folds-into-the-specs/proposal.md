# Proposal

## Why

ARCHITECTURE.md (24,385 bytes, seven headings, measured 2026-11-26) states rules the specs already hold:
openspec/specs/layer-boundaries carries 16 requirements and harness-boundary 6, and architecture_test.go guards the
same rules from a third copy - its own tables of allowed and transitional arrows. Three places holding one rule is
how a rule goes false in two of them.
The reader's rule of 2026-11-26: the source of truth about the project is openspec.

## What Changes

- The facts only the document carries move into the specs that own them: the transitional edges and the reason each
  was signed for, what the composition root decides, who states an ending and who closes a draft, the order the drain
  spends its time in.
- The guard reads one table. architecture_test.go keeps its teeth - a violating import still fails it - and the table
  it checks against is named as the spec's, not a fourth copy.
- ARCHITECTURE.md goes away. What stays is a short pointer in AGENTS.md naming the specs as the place the layer rules live.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `layer-boundaries`: the package arrows, the transitional edges with the reason each is signed for, and the
  composition-root decisions become requirements there instead of prose beside them.

## Impact

- architecture_test.go (the tables it reads), ARCHITECTURE.md (removed), openspec/specs/layer-boundaries/spec.md.
- AGENTS.md gains the pointer naming the specs as the home of the layer rules.

## Open decisions

Row 1.1 says which capability each heading of the document moves into: the arrows and their exemptions, the composition root's decisions, the ending-and-draft order and the transitional debt (including the identity-conversion table and the one home of the run record) go to `layer-boundaries`; the order the drain spends its window in goes to `run-interruption`; the agent surface installing as one declared package goes to `project-workspace-layout`. Each row adds its capability's delta beside the requirement it writes, so the change never names a capability whose delta it does not carry.

The delta written 2026-11-27 states the shape of the fold - one home for the rules, one table the guard reads, and a
reason carried by every transitional arrow. The requirements that carry the facts themselves (what the composition root
decides, who states an ending and who closes a draft, the order the drain spends its window in) are written by the row
that moves each section, read out of ARCHITECTURE.md rather than from memory, and the document is removed only when the
last of them stands in the spec. Deleting ARCHITECTURE.md before those requirements exist would move the rules from one
home to none, and the reader's word on archiving is asked after the rows close.