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