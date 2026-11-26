# a-change-opens-a-capability-its-project-lacks

## Why

This repository's spec holds the rule the OpenSpec doors are judged by. `openspec-workflow-access`, requirement "An artifact is written whole through the door", says the writing door SHALL refuse a delta whose capability has no directory under `openspec/specs/`. That rule stopped a change from ever stating the capability it introduces: on 2026-11-26 the door refused the delta of an-extension-writes-its-own-openspec-change for capability `openspec-subproject-roots`, and the refusal printed the capabilities it holds as «agent-instruction-voiceNaN».

The rule was rebuilt where the doors are written - pi-workbench, commit 8f35d16, rows 1.1 and 1.2 of that change - and this change carries the spec text that follows it, so the two do not disagree.

## What Changes

- Requirement "An artifact is written whole through the door" is restated: a delta of ADDED requirements may open a capability the project holds no directory for, and the answer says the directory under `openspec/specs/` belongs to the archive; a delta carrying MODIFIED or REMOVED requirements for a capability the project does not hold stays refused, naming it and the capabilities the project holds.
- No code of this repository changes: the doors live in the repository that writes them.

## Capabilities

### New Capabilities

None. This change rewrites one requirement of an existing capability.

### Modified Capabilities

- `openspec-workflow-access`: the writing door's rule about a capability the project does not hold.

## Impact

- `openspec/specs/openspec-workflow-access/spec.md`, through the archive of this change.
- None of this repository's Go code or tests is touched; the behaviour the requirement describes is guarded by the tests of the repository that writes the doors (pi-workbench: `units/workbench/openspec-core.test.js`, `units/workbench/workbench.wiring.test.mjs`).