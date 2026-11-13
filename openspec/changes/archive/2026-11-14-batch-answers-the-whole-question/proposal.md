# Proposal

## Why

`openspec_query` requires `action`, so every call carries one - and when the call also carries `calls`, that
action is dropped without a word. Measured in the session of 2026-11-13: a call asking `validate` at the top
level and `rows` in the list answered the rows only. The agent read the answer, noticed the missing question,
and spent a second call on it - which then failed on an argument name and cost a third. Two wasted calls, and
the first answer was incomplete in a way the agent could not tell from the text: the headings were numbered
"1 of 1", which reads like a complete answer to a one-question call.

The schema makes the trap unavoidable. `action` is required (workbench.ts:286), so an agent that wants a
batch must also invent a top-level action, and the code path for `calls` never looks at it.

## What Changes

- A call that carries both answers both: the call's own action runs as the first question of the batch, and
  the answer says that it did.
- A question the list already carries is not run twice; the answer says it was already there.
- The batch cap counts every question the call answers, and the refusal states the number it counted.
- The tool's own description and guideline state the rule, so an agent does not have to rediscover it.

## Capabilities

- `openspec-workflow-access`: a call that asks several questions answers all of them.

## Impact

- `tools/agent-extensions/workbench.ts`: the `calls` branch of `openspec_query`, plus the parameter
  description and one `promptGuidelines` line.
- `tools/agent-extensions/workbench.wiring.test.mjs`: the batch section grows four tests.
- No CLI change, no new surface, no behaviour change for a call that asks one question.
