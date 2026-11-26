# the-bridge-stops-describing-doors-it-does-not-write

## Why

This repository's specs describe doors it does not hold. `openspec-workflow-access` (35 requirements) and `agent-tool-review` (33) state how the OpenSpec doors, the run-start surface and the tool-review skill behave, and that code is written and installed from /media/brom/storage/Projects/personal/pibot_project/pi-workbench since `2026-11-26-each-extension-stands-in-its-own-repository`. The cost was visible in one day: the writing door's rule about capabilities had to be mended twice on 2026-11-26 — behaviour and tests in pi-workbench, spec text here as a second change, in a fixed order.

## What Changes

- The 68 requirements of those two capabilities are removed from this repository's specs, copied whole into pi-workbench's change `2026-11-26-the-tool-specs-move-to-the-extension-that-writes-them`, which is archived first.
- Requirements about this repository's own doors stay: the host-restart door, the journal door, the wake-up and session handoff, the question door. None of them names an OpenSpec door or the run-start surface.
- No behaviour changes. The doors, their guards and their tests are unchanged; only the spec text changes repository.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `openspec-workflow-access`: all 35 requirements removed; the capability directory leaves this repository with them.
- `agent-tool-review`: all 33 requirements removed, likewise.

## Impact

- `openspec/specs/openspec-workflow-access/` and `openspec/specs/agent-tool-review/` are gone from this repository when this change is archived.
- Nothing in `units/` or the Go packages changes. The pair of deltas is checked title-for-title against pi-workbench's copy by `pi-workbench/measure/spec-move-split.mjs --check-pair`.