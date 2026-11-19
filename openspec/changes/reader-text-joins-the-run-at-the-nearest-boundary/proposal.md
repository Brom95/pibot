# reader-text-joins-the-run-at-the-nearest-boundary

## Why
The reader's words already join the run while it is going. Over the 7 days read on 2026-11-19 (window 2026-11-12 07:00 to 2026-11-19 07:30, unit pibot.service) the bridge handed 36 reader texts to a running chat and never once queued one that it could have steered. What costs him time is the boundary: from the hand-over to the assistant block that follows it, 22.6 s at the median, 114.7 s at p90 and 383.7 s at the top. And pi puts one queued steering message through per boundary unless it is told otherwise - its `steeringMode` defaults to `one-at-a-time` (docs/settings.md of the installed release), and this bridge sent no `set_steering_mode` frame in 14 days of journal. Of the 22 runs that took a reader text mid-run, 6 took two or more, so the later of his texts waited for a boundary after the one he could have shared.

The count above is the centre's own records only. Reading the same window without the `pibot: chat <n>:` prefix finds 37 matches, because one of them is that very sentence quoted inside another record; the reading script carries the prefix in its pattern for that reason.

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
Measured baseline the change re-runs: `tools/measure/steer-boundary-wait.py`, taken again after the rows close, on the same unit and window.
No change to what the reader sees in Telegram beyond one more fact in the run's record.