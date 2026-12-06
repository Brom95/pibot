## Why

The archived change `the-status-an-extension-publishes-reaches-the-one-live-line` decided (design decision 4) that a published value
"stands until it is restated, cleared, or a new run starts", and named the reason: "a status carried from a finished run would claim
work that is not happening". Its risks section named staleness as the risk that decision 4 mitigates.

Reading the shipped code against that record: `Manager.ClearPublishedStatus` exists in `internal/manager/published_status.go` with the
comment "A run start calls it", and a `grep -rn "ClearPublishedStatus" .` over the repository answers 2 lines - the comment and the
definition. No run start calls it. `internal/manager/manager.go:2333 (Session.startStream)`, which is where a run's account is reset,
resets the thought, answer and tool counters and leaves the published map standing. So today a status an extension published during
one run keeps drawing in the status line of the next run, which is the exact claim the design refused.

## What Changes

- A run start takes the published parts out of the chat's holding place, beside the run-account reset it already does.
- The capability says it: the requirement of `published-work-status` is restated whole with the run start named as a clearing, and a
  scenario added for it.
- No new door, no new setting, no new element: the clearing method the mechanism already has gains its caller.

## Capabilities

- `published-work-status`: modified - a published status leaves the line when the run that published it starts its successor.

## Impact

`internal/manager` (the run start path), `internal/manager` tests, `internal/ui/telegram` (the drawn line after a run start). The
bridge daemon reloads through the reader's restart command.