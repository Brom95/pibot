# Proposal

## Why

On 2026-11-18 one session of this project wrote three tool calls as text, each naming `tools__read`, and each
ended with the reader being told the run asked for a tool "this session declares no tool of that name" instead of
getting an answer. The ask the bridge sent the agent for that ending named the form `tools._read({ ... })` - a call
that exists nowhere in the harness - because the nested-name reading strips exactly one underscore and keeps the
second. The agent then re-wrote the same call: the steer pointed at a form that cannot work. The class is not rare:
over the last 14 days the journal carries 100 lines whose own signal is a tool call written as text, 43 more
mention it inside quoted payload.

## What Changes

- The nested-name reading in the bridge accepts `tools` followed by **one or more** underscores and hands on the
  inner name with its leading underscores gone: `tools_write` and `tools__read` both yield `read`-style inner names
  (`write`, `read`).
- The call form the ask states is checked against what a codemode script declares. For the inner names it declares
  today (`read`, `write`, `edit`, `bash`) the ask states `tools.<inner>({ ... })`. For an inner name outside that
  set the ask states no form at all: it says no top-level call of that name exists and points at the readings that
  list what a script can call (`searchTools`, `describeTool`, `ALL_TOOLS`).
- The head sentence of the ask does not change, and the reader's line does not change: what changes is only whether
  the form offered to the agent is a real one.
- Tests in `internal/agent/pi` cover both underscore counts, an inner name outside the declared set, and the rule
  that the ask never names a form built by keeping an underscore in front of the inner name.

## Capabilities

### Modified Capabilities

- `run-interruption`: the requirement "A name with the nested shape is answered with the form" changes - the nested
  shape now includes the doubled-underscore spelling the runs actually write, and the form the ask states is one the
  run's script declares rather than one made by string surgery.

## Impact

- `internal/agent/pi/protocol.go`: `nestedToolScriptName` (the one-underscore strip at the prefix `tools_`) and
  `ClosingAskForUnexecutedCallNamed` (the sentence that offers the form), plus its companion
  `codemodeCarriesToolName`, which today lists exactly four names.
- Tests in `internal/agent/pi`: `closing_ask_named_test.go` and a new file for the doubled-underscore case.
- Nothing changes on the wire to the reader: `internal/ui/telegram/wording.go` keeps its line, and the existing
  wording test keeps asserting it.
- No change to pi's own tool registry or to the workbench extension: this is the bridge's reading of a name it has
  already read out of text.
