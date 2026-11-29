# the-bridge-keeps-no-client-method-nothing-calls

## Why

The sweep the workbench change built (`measure/checkout-sweep.mjs`) was run against this store, and the same
day a name scan read this checkout's Go sources. The numbers:

- 633 tracked files, 543 of them Go.
- 3931 Go function declarations; 550 are named nowhere else in the tracked tree. 515 of those are test
  functions, which the Go runner discovers - normal, and they stay. 35 are not, and all 35 stand in one file:
  `internal/agent/pi/client.go`, the wrapper over pi's RPC. It reads as an API surface nothing in this
  repository asks for: GetAvailableModels, SetThinkingLevel, GetAvailableThinkingLevels, SetFollowUpMode,
  SetAutoCompaction, SetAutoRetry, AbortRetry, Bash, AbortBash, ExportHTML, Fork, Clone, GetForkMessages,
  GetEntries, GetTree, GetLastAssistantText, GetMessages, Steer, FollowUp, ClearQueue, CycleModel.
- `go.mod` is 38 bytes and `go.sum` is empty, while the same directory carries `node_modules`,
  `package.json` and `package-lock.json`: a Go bridge with a JavaScript dependency tree standing in it.
- `analyses/` holds 10 dated analysis documents that no tracked file of this store names.

This change is queued work: a proposal and no rows yet, so the next run picks it up from the checklist
rather than from memory.

## What Changes

- The 35 uncalled methods of `internal/agent/pi/client.go` are read against the question each answers: a
  surface the bridge means to expose at the reader's word, or a wrapper for a need that no longer exists.
  The ones with no answer are removed; the ones kept are named by the code or the test that keeps them.
- The sweep runs against this store as well, so a file nothing names here is named with its size, its kind and
  the reason no name was found - including the JavaScript dependency tree standing in a Go checkout.
- `analyses/` is decided: an analysis a change cites stands under that change's record, and an analysis
  nothing cites is not kept in a directory no tool of this store reads.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `harness-boundary` - what the bridge's own wrapper over pi's RPC may carry is said, so a method nothing
  calls becomes a fact the repository refuses rather than keeps.

## Impact

- `internal/agent/pi/client.go` and the tests beside it that exercise the wrapper.
- `analyses/` and this repository's rules file, where the decision about an analysis belongs.
- Nothing the reader can feel in Telegram changes: what is at stake is what a run must read and maintain
  before it can change the bridge at all.