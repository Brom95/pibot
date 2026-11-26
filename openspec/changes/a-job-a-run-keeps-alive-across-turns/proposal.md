# Proposal

## Why

The reader's list of 2026-11-23 (item F1) asked for a job a run starts and does not wait for: start it, keep working,
be told when it lands, several at once under a CPU and memory budget. Nothing in this repository keeps work alive
across a turn today - QuickJS gives Promise.allSettled and Promise.race over the tool-call promises inside one
script, which is what a run already uses, and nothing at all between scripts.
Before building anything the same item names the measurement: how much wall time a run actually spends waiting
inside tool calls. tools/agent-measure/session-scan.mjs counts shell work and door calls per session (38 cases in
its own test) and counts no duration per call, so the number does not exist yet.

## What Changes

- A standing measure answers, per session over the machine's own session store: wall time spent inside a tool call,
  the longest call, and the share of a run's wall time that is waiting.
- If the number says the win is parallelism inside one script, the item ends there and the answer is prose in the
  workbench, not an extension. If it says jobs must outlive a turn, a task door is built: start, do not wait, be told
  when it lands, several at once, behind a resource budget read before the start.

## Capabilities

### New Capabilities

- `background-tasks`: only if the measurement asks for it - a job that outlives the turn that started it and reports
  back into the conversation that owns it.

### Modified Capabilities

- `agent-tool-review`: the measure the decision rests on is a standing measurement of this repository, so its number
  and its window are named where the next review can re-run them.

## Impact

- tools/agent-measure/ - a new measure beside session-scan.mjs, with its test beside it.
- A new extension unit when, and only when, the measurement says a job must outlive a turn.