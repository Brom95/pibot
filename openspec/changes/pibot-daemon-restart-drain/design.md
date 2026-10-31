# Design — pibot-daemon-restart-drain

## Context

`main.go` turns SIGTERM into `context.Cancel`, `Bot.Run` returns, and the process
exits while a run is in flight; `install.sh` performs `systemctl --user restart`,
whose stop job delivers exactly that signal. The pi child is left writing into a
closed pipe, and the chat gets neither the answer nor a run end.

## Decision 1: the installer requests, the daemon restarts

Options considered:
- `systemctl --user restart` from a detached background process: the restart races
  the answer anyway, and a stop that is not deferred still kills the agent.
- The service restarting itself with `systemctl --user restart`: the systemctl
  client runs in the service's own cgroup, so systemd's stop job kills the client
  that issued it — the restart never completes.
- Chosen: the installer sends a stop signal and returns; the drained process
  exits by itself; the unit's `Restart=always` starts the new binary. No client
  lives inside the cgroup, nothing blocks the caller, and the answer finishes.

The unit therefore changes: `Restart=always`, `RestartSec` unchanged, and
`TimeoutStopSec` set above the drain timeout so systemd does not SIGKILL a process
that is legitimately waiting for a reply to finish.

## Decision 2: drain stops polling, not the run

On the stop signal the bridge:
1. marks itself draining and stops issuing `getUpdates`, so no new update is
   acknowledged and Telegram replays it to the next process (Bot API keeps
   unacknowledged updates for 24 hours, `core.telegram.org/bots/api#getupdates`);
2. lets the in-flight run reach its normal end, so delivery, the run-end flush and
   the one notification all happen as they do today;
3. exits when the run has ended or when the drain timeout expires, in which case
   the interruption delivery from the run-interruption change reports the cut.

A drain with no run in flight exits immediately, so the ordinary reinstall path
stays as fast as it is now.

## Decision 3: bounded and overridable

The drain timeout is a setting (default five minutes, bounded by the unit's
`TimeoutStopSec`), and `install.sh --immediate` keeps the old kill-now behaviour
for deliberate emergency restarts.

## Risks

- `Restart=always` also restarts a process that exits cleanly for other reasons;
  the unit already restarts on failure, and the bridge has no clean-exit path
  other than drain or a fatal error.
- A drain that outlives the stop timeout is killed anyway; the interruption notice
  then covers it.

## Decision 6: what actually happens to updates during the drain

Implementation revealed the precise mechanism, so it is recorded here rather than
assumed. The bridge persists its Telegram poll offset **after each handled update**,
so a prompt whose update had already been handled is not replayed by Telegram — the
"do not re-queue prompts in flight at death" rule already covers that and no
prompt-stash is needed. What a drain protects is the other half: the poll loop
returns as soon as a drain is requested, **before the next `getUpdates` fetch**, so
updates Telegram had queued but this process never fetched stay unacknowledged and
are delivered to the process that starts next. The drain waits for the run in flight
(buffer state active) and, if it must give up, delivers the accumulated content
silently and one plain notifying interruption line rather than exiting quietly.
