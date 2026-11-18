# Proposal

## Why

In a codemode-only session a tool call written as text ends the run, and the reader is the first to hear about it: the
bridge sends its "the run asked for a tool … the bridge executed nothing" line, and only afterwards the agent is told
about the ending. Measured 2026-11-18 in one session of this project: three text-only calls of 161, 240 and 233
characters, each ending a run and each costing the reader a line of its own; over the 14 days before that day the
journal carries 100 lines where this ending is the line's own signal, with 43 more quoting it inside payload text. The
run can fix this itself — in codemode the call is one line of a script, `tools.write({ ... })` — so the machine should
use that fact inside the run instead of reporting the failure to the reader.

## What Changes

- The workbench extension, in a session whose harness reports codemode-only, reads the assistant message at the turn
  boundary where pi decides whether the run continues: when that message carries harness tool-call markup and the turn
  executed no call, the extension hands the agent a message naming the script form that reaches the tool and asks pi
  for one further provider request. The run re-issues the call and answers, and the reader gets one answer.
- The correction is bounded: at most two continuations per run, and never a second one for the same tool name. A run
  that does not recover ends as it does today.
- Each correction writes one line to the agent program's error output, naming the tool asked for, the form offered and
  which attempt it was, so the count of catch-ups is readable from the journal rather than from a chat transcript.
- Unchanged: the bridge's closing ask and its reader-facing line keep their wording and still cover the endings this
  boundary does not reach — an aborted run, a host that is not codemode-only, a session resumed with an older declared
  tool set, a run that repeated the same broken call after being corrected.
- No breaking change: the reader still learns when the machine could not repair the ending itself.

## Capabilities

### Modified Capabilities

- `run-interruption`: the ending where a run wrote its call as text gains a boundary in front of it. In a codemode-only
  run the machine carries that fact back to the agent and asks for one continuation; the reader's line and the agent's
  closing ask arrive only when no continuation was asked or the continuation did not produce a call. The requirement
  about a name of the nested shape keeps its ask sentence and loses the clause that says the reader's line never
  changes.

## Impact

- `tools/agent-extensions/workbench.ts` — a new turn-boundary handler plus its per-run counter; installed by
  `tools/agent-extensions/install.sh` (5 declared file parts).
- `tools/agent-extensions/written-call-boundary.test.mjs` — new fixtures for the correction, the no-form case, the
  bound and the log line.
- `openspec/specs/run-interruption/spec.md` via this change's delta.
- No Go change: `internal/agent/pi/protocol.go` and `internal/ui/telegram/wording.go` keep their current sentences; the
  reader's line stays in the wording table and simply arrives in fewer endings.
- The boundary exists in the harness this machine runs: pi 1.5.2 (`turn_end` can append session entries and request one
  continuation, docs/extensions.md "turn_start / turn_end").
