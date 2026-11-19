# reader-text-joins-the-run-at-the-nearest-boundary

## Why
The reader's words already join the run while it is going: in the last 7 days the bridge handed 36 reader texts to a run in flight and never once queued one that it could have steered. What costs him time is the boundary. Measured over the same 7 days on this machine, the wait between the bridge's hand-over and the assistant block that follows is 22.6 s at the median, 91.9 s at p90 and 383.7 s at the maximum (37 hand-overs, journal of pibot.service). And pi takes one queued steering text per boundary unless it is told otherwise: its setting `steeringMode` defaults to `one-at-a-time` (docs/settings.md of the installed release), and this bridge sends no `set_steering_mode` frame at all. Of the 22 runs that took a reader text mid-run, 6 took two or more, so the later of his texts waited for a boundary after the one he could have shared.

## What Changes
- A raised pi is asked once, when it is ready, to take every reader text queued at one boundary at that same boundary. The frame is the `set_steering_mode` the client already knows how to send and never sends.
- The run's record says when the agent actually read the reader's text, with the wait from the hand-over to that boundary, instead of only that the text joined. The reader's own status line keeps its two names.
- Nothing else about the stop, the park or the queue changes: a text that cannot join still waits for the run and is delivered when it ends.

## Capabilities
### New Capabilities
None.

### Modified Capabilities
- `prompt-steering` (openspec/specs/prompt-steering/spec.md): a reader text joins the run at the nearest boundary, several queued texts share one boundary, and the record carries the wait to that boundary.

## Impact
Code: `internal/agent/pi` (the readiness sequence sends the mode frame; the run reader's turn-opening event marks the boundary), `internal/manager` (the run's record carries the wait and the read), tests in those two packages.
Measured baseline the change re-runs: the journal reading quoted in Why, taken again after the rows close.
No change to what the reader sees in Telegram beyond one more fact in the run's record.