# Tasks

Two refusals that carry their own fix.

## 1. The refusal names what it belongs to

- [x] 1.1 A misplaced argument on a batch question is answered with the action it belongs to
  Verify: red first - bun test units/workbench/read-answer-refusals.test.mjs fails while a call carrying a calls list and a top-level store is answered with a corrected shape whose action is empty (the installed door answered as { action: "", args: { store: ... } }), and while the batch-element refusal names the element number and no action; green when each refusal names the action of the question it refused and 0 commands ran.
  Measured 2026-11-26: Measured 2026-11-26. Red first: the installed door answered a calls list carrying a top-level store as «as { action: "", args: { store: ... } }» and the batch element as «openspec_query: "store" arrived at the top level of batch element 1; an action's own arguments belong under args. No command ran for it.» - the test failed with expected /changes/ against exactly that text. Green: bun test units/workbench/read-answer-refusals.test.mjs answers 3 pass, 0 fail; the element refusal now names «(the action it carries: "changes")» and the whole-call refusal names the actions its list carries.

## 2. The whole-tree check says what it refused

- [x] 2.1 A whole-tree strict validation names the items the CLI refused and their counts
  Verify: red first - the same file fails while a validate with no item is answered "openspec_query: openspec exited 1: ERROR file: Change must have at least one delta. No deltas found." with no item named; green when the answer names the refused item ids with the CLI's reason for each, states the passed and checked counts, and names args: { item: "<change>" } as the question that asks one item.
  Measured 2026-11-26: Measured 2026-11-26. Red first: «openspec_query: openspec exited 1: ERROR file: Change must have at least one delta. No deltas found.» - the test expected /a-queued-change/ and got that bare sentence. Green: 3 pass, 0 fail in units/workbench/read-answer-refusals.test.mjs, the answer naming the refused item ids with each item's reason, «counts: 1 failed of 3 items (2 passed)» and the question that asks one item. The live CLI facts behind it: openspec validate --all --strict --json over this root printed 27192 characters of per-item verdicts and exited 1.

## 3. The rules say so

- [x] 3.1 Both requirements carry the new scenarios whole
  Verify: red first - openspec validate a-refused-read-question-names-the-call-and-where-it-stopped --type change --strict answers "Change must have at least one delta. No deltas found."; green after the delta, and each copied requirement in specs/openspec-workflow-access/spec.md holds the heading, the body and every scenario the live openspec/specs/openspec-workflow-access/spec.md carries for it (quoted character counts on both sides) with the new scenario added.
  Measured 2026-11-26: Measured 2026-11-26 (a measurement, not a test). Red first: openspec validate a-refused-read-question-names-the-call-and-where-it-stopped --type change --strict answered «Change must have at least one delta. No deltas found.»; green after the delta: "valid": true, 0 issues. Both copied requirements keep their live text whole - heading_same true for each, and every scenario the live spec carries stands in the copy in the same order: «A wrong argument is answered with the arguments that action takes» 744 live characters / 2 scenarios against 1296 / 4 in the delta; «The strict check is askable of the read door» 1341 / 4 against 1731 / 5.

## Workflow follow-up

- Archive this change in the bridge root on the reader's named word, before the queued move of openspec-workflow-access carries the mended text into pi-workbench.
