# Tasks

## 1. The shape, written where a run reads it

- [x] 1.1 Say what is named today, beside the measured cost.
  Verify: the row quotes the door's own words about an option and the skill's rule about option text as they stand in
  this checkout, and the three-call failure the proposal records - the two refusals quoted as they were printed. This
  row is a measurement, not a test.
  Measured 2026-11-26: Measured, not a test. As the checkout stood before this row: the question door said "Every question needs 2-4 options, each with a label (the short thing he taps) and a description (what choosing it means)." (tools/agent-extensions/pibot-integration.ts line 279) and the skill's rule 4 said "Keep labels short and put the weight in the description. Labels are capped by the asking tool (60 characters)..." (tools/agent-extensions/skills/ask-the-master/SKILL.md) - fields named, no shape shown. The cost, from this change's proposal (measured 2026-11-26, session 01a2186f-065b-7316-8b46-4f83c7090d6f): options: ["Archive it", "Leave it open"] refused with "questions.0.options.0: expected object, got string"; then { text: ..., description: ... } refused with "questions.0.options.0.label: missing"; the third call reached the reader, tapped after 1008 seconds.

- [x] 1.2 Write the test that names the shape, and read it fail against the commit this change starts from.
  Verify: `tools/agent-extensions/ask-door-shape.test.mjs` fails in a worktree of the base commit naming what it
  looked for (the literal `label` plus `description` shape in the skill rules and in the door description), with the
  failure text quoted, and 0 pass over that file in this checkout before the text lands.
  Measured 2026-11-26: Test written first: tools/agent-extensions/ask-door-shape.test.mjs. Red in a worktree of 689b78f (the commit this change starts from; git worktree add /tmp/pb-base 689b78f, the test file copied in, node --test tools/agent-extensions/ask-door-shape.test.mjs): "AssertionError [ERR_ASSERTION]: the skill that carries the asking rules never shows an option as it is typed: Keep labels short and put the weight in the description.** Labels are capped by the asking tool" and "AssertionError [ERR_ASSERTION]: the question door names the fields but never shows the shape: Every question needs 2-4 options, each with a label (the short thing he taps) and a description (what choosing it means)." - 2 fail. In this checkout before the text landed: pass 0, fail 2.

- [x] 1.3 Write the shape into both places.
  Verify: the same test answers 0 fail with the pass count quoted, and `tools/agent-extensions/tool-surface-budget.test.mjs`
  answers 0 fail with the re-measured door text quoted against its bound.
  Measured 2026-11-26: After the text landed in both places: node --test tools/agent-extensions/ask-door-shape.test.mjs -> tests 2, pass 2, fail 0. node --test tools/agent-extensions/tool-surface-budget.test.mjs -> tests 6, pass 6, fail 0, printing "DESCRIPTION LENGTH ask_user_question now=1862 (before this change: 1715)" against that tool's 1900 bound; the 190 bound the shape added was paid back by cutting the description's sentence about options[].preview, which repeated what the preview parameters already say.

## 2. The behaviour is written down

- [x] 2.1 The spec delta says what the skill and the door owe.
  Verify: `openspec/changes/a-question-names-the-shape-of-its-options/specs/agent-questions/spec.md` carries the
  ADDED requirement «An option of a question is stated as the object it is» with its two scenarios, and `openspec_query { action: "validate", args: { item: "a-question-names-the-shape-of-its-options", store: "pibot" } }`
  answers valid: true.
  Measured 2026-11-26: openspec/changes/a-question-names-the-shape-of-its-options/specs/agent-questions/spec.md carries the MODIFIED copy of «The asking skill names the calling form the session can take» with its two scenarios unchanged, the option shape added to its body, and one new scenario (A run writes an option as a bare string). openspec_query { action: "validate", args: { item: "a-question-names-the-shape-of-its-options", store: "pibot" } } -> valid: true, issues: [], 1 item passed.
  Amended 2026-11-27: this delta first carried a MODIFIED copy of «The asking skill names the calling form the session can
  take» with the shape sentence inside it, and the validator answered WARNING on it - "Requirement text is very long
  (>500 characters). Move examples and edge cases into scenarios, or split it into separate requirements that each state
  one behavior" - so the shape rule was lifted out into the ADDED requirement it now is and the existing requirement is
  left untouched.

## 3. The repository agrees

- [x] 3.1 Both suites agree.
  Verify: the extension's node tests and `go test ./...` in pibot answer 0 failures with their counts quoted.
  Measured 2026-11-26: cd pibot && node --test 'tools/agent-extensions/*.test.mjs' 'tools/agent-extensions/*.test.js' -> tests 119, pass 118, fail 0, skipped 1 (installer.test.mjs). cd pibot && go test ./... -> every package ok (internal/agent 0.094s, internal/app 1.048s, internal/openspec 0.011s, the rest cached). npm run typecheck -> no errors.

## Workflow follow-up

- Archive the change on the reader's named word. - done 2026-11-27 on the reader's named word, archived as
  `2026-11-27-a-question-names-the-shape-of-its-options` (1 ADDED synced into openspec/specs/agent-questions/spec.md).
