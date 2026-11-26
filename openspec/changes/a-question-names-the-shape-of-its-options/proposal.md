# a-question-names-the-shape-of-its-options

## Why

Measured 2026-11-26, in the session that archived an-extension-writes-its-own-openspec-change: one question to the Master took three calls. The first passed `options: ["Archive it", "Leave it open"]` and was refused with `questions.0.options.0: expected object, got string`; the second passed `{ text: ..., description: ... }` and was refused with `questions.0.options.0.label: missing`; the third, with `label`, reached the bridge and the reader tapped an option after 1008 seconds.

Nothing in the skill that carries the rule (packages/pibot-agent/skills/ask-the-master/SKILL.md) names the shape of an option, and neither refusal repeated the shape that would have been accepted. A run that asks the Master spends two failed calls learning a data shape.

## What Changes

- The ask-the-master skill states the option shape in its rules for the question itself: one sentence naming `label` and `description` as the fields an option carries.
- The question tool's validation refusal names the accepted shape beside the complaint, so a refused call can be corrected without a second round trip.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-instruction-voice` is untouched: this is the shape of a call, not the voice of instruction text. If the wording of the refusal is written as agent-visible text, the change takes `question-dialog-transport` instead - that choice is made when the row is written.

## Impact

- `packages/pibot-agent/skills/ask-the-master/SKILL.md` in this repository.
- The question tool's validation messages, wherever they are produced (the harness or the bridge's own tool declaration).
- No change to the bridge's dialog rendering or to the options a reader taps.