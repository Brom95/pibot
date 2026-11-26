# Tasks

The four requirements leave the bridge's spec, each with the way back to it written down.

## 1. The removal is written

- [x] 1.1 The REMOVED delta names the four requirements with a Reason and a Migration
  Verify: red first - openspec validate the-translation-requirements-move-to-their-own-root --type change --strict answers «Change must have at least one delta. No deltas found.»; green after the delta is written, and grep -c over specs/telegram-bridge/spec.md prints 4 for '^### Requirement: ' under REMOVED Requirements and 4 for '^**Migration:*', each naming translation-service in the pi-translator root.
  Measured 2026-11-26: Measured 2026-11-26: red first, straight after openspec_change new - «openspec exited 1: ERROR file: Change must have at least one delta. No deltas found.» Green after the delta: openspec validate the-translation-requirements-move-to-their-own-root --type change --strict answers "valid": true, 0 issues. grep -c over specs/telegram-bridge/spec.md prints 1 for '^## REMOVED Requirements', 4 for '^### Requirement: ', 4 for 'Migration', 4 for 'Reason', and 6 mentions of translation-service.
- [x] 1.2 The archive order is stated here and in the change that goes first
  Verify: a measurement, not a test - the order line is quoted from design.md of this change and from design.md decision 4 of the-translation-service-keeps-its-own-specs, and both name the pi-translator change first.
  Measured 2026-11-26: Measured 2026-11-26 (a measurement, not a test). Here, design.md line 23: «2. **The archive order: `the-translation-service-keeps-its-own-specs` (in `pi-translator`) goes first, this one second.**» And in pi-translator/openspec/changes/the-translation-service-keeps-its-own-specs/design.md line 40: «4. **Archive order: this change first, the bridge's removal second.**» Both name the pi-translator change first.

## 2. Nothing else moved

- [x] 2.1 The bridge's own suites answer as they did before the removal was written
  Verify: go test ./internal/... in this checkout answers ok for every package it lists, with the count quoted, and go test ./internal/translate/... ./internal/config/... answers ok naming budget_test.go, chunk_test.go, named_tool_test.go and source_test.go among the files that ran.
  Measured 2026-11-26: Measured 2026-11-26 (a measurement, not a test): go test -count=1 ./internal/... answers ok for 11 packages (agent, agent/pi 9.855s, app 1.049s, config 0.010s, contract, manager 19.765s, openspec, telegram 2.582s, translate 0.248s, ui, ui/telegram 7.987s - uncached timings quoted). go test -count=1 ./internal/translate/... ./internal/config/... answers ok for both, with internal/translate/budget_test.go, chunk_test.go, named_tool_test.go, source_test.go and translate_test.go listed as the files that run in that package.

## Workflow follow-up

- Archive the-translation-service-keeps-its-own-specs in the pi-translator root first, on the reader's named word.
- Archive this change second, on the reader's named word; its archive removes the four requirements and eight scenarios from openspec/specs/telegram-bridge/spec.md.
- Re-take openspec_query action=changes in both roots, and openspec validate --strict over telegram-bridge after the removal lands.
