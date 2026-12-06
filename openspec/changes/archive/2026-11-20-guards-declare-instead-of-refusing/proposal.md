# Proposal

## Why

The reader answered the question "which analysis outcome first" by rejecting the premise of all of them:
«Мы вообще не должны блокировать вызов инструмента на нашей стороне. Если модель вызывает что-то, чего мы не
хотим, чтобы она вызывала или способом, который мы не хотим, чтобы она использовала, значит мы не правильно
объявили эти инструменты или неправильно рассказали о них модели» (2026-11-20, answer to the dialog «Итог анализа»).

This repository blocks calls today. `sourceSearchGuard` (tools/agent-workbench region of
tools/agent-extensions/workbench.ts:3174-3220) refuses a text search over a source-kind path, sends the writer to
`ast_grep_search`, and only lets the *same* command through when it is repeated. Measured in this session record:
ten guard refusals across the two runs of 2026-11-20, one of them twice in a row because the resent command
differed by a sed range; three more calls died on `ast_grep_search` patterns for Go method definitions that the
tool never matches, which is what the guard sent the writer to. The guard also points at one door
(`ast_grep_search`) while the doors that would have answered - `symbol_search`, `read_symbol`, `ast_grep_outline` -
are not named in the surface the model is given: 12 registered doors are hidden from it.

A refusal is the surface substituting its judgement for the model's at the moment of the call. The reader's rule
places the work earlier: declare what exists and say what each door answers, so the call that happens is the call
the surface wanted.

## What Changes

- The source-search guard stops refusing a call. The command runs; the pointer to the ready-made doors is said
  beside it as advice, once per session, and nothing about the call is held back for a retry.
- The surface declares the doors it points at: the code-pattern doors named in the mode notice become the doors
  the guard-like pointers name too, so a pointer never sends the writer somewhere the notice never mentioned.
- Where a block still exists (the marker guard, the row-tick guard), it is re-read against this rule and either
  becomes a stated consequence after the act or is retired. A block that the model can only pass by repeating
  itself exactly is retired.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-tool-review` — what the surface may do to a call the model makes, and what it must do instead: declare,
  describe, and say the cost after the fact.

## Impact

- `tools/agent-extensions/workbench.ts` (`sourceSearchGuard`, `markerGuard`, `rowTickGuard`, `CODE_PATTERN_TOOLS`,
  the mode-notice catalog), `tools/agent-extensions/source-search-guard.test.mjs`,
  `code-pattern-declaration.test.mjs`, `mode-notice-catalog.test.mjs`.
- The session the model sees: fewer refused calls, one more class of advice that is advice and not a wall.