# Daemon restart drain

## Why

Reinstalling the daemon cuts the reply that is being written. `install.sh` runs
`systemctl --user restart`, which stops the bridge at once, and the bridge exits
immediately on the stop signal — so the agent process serving the current chat
answer dies with it. Live shape of the defect: the run started at 17:01:15 never
produced a run end because the unit was restarted at 17:12:45, and the same
install path is what left the chat menu registered from a half-initialised agent
earlier today. The agent most often asking for the reinstall is the one whose
answer it destroys.

## What Changes

- `install.sh` no longer stops the running bridge: it builds, installs the binary
  and the unit, reloads systemd, and *requests* the restart with a stop signal
  that returns immediately.
- The bridge drains instead of dropping: on a stop signal it stops polling for new
  updates — leaving an unacknowledged prompt to be replayed to the next process —
  and finishes the run that is in flight, exiting only once that reply has been
  delivered or a bounded drain timeout expires.
- The unit becomes the restart mechanism: `Restart=always` with a stop timeout
  longer than the drain, so the new binary starts when the drained process exits
  rather than when the installer asked.
- A forced path was proposed (`install.sh --immediate`) and **was never implemented**: the
  installer has no such flag, and the bounded drain window is the escape hatch. The proposal is
  corrected here rather than left claiming a flag that does not exist.
- The drain now asks the manager to end a run it cannot wait for. A short grace is given to a run
  that would finish naturally; a run still in flight after that grace is ended through the agent
  manager (`Harness.Abort`, per chat, concurrently, bounded by the remaining drain window), and the
  drain then waits for that run's delivery. Only if the run still did not end does the bridge fall
  back to flushing the accumulated content with one notifying interruption line. The line for a run
  the drain ended names the daemon restart instead of a generic interruption.

## Impact

- `install.sh` (unit contents and the restart step).
- `main.go` and `internal/bot/bot.go`: drain state, poll stop, drain timeout, drain grace, the
  request to the manager, the drain-specific outcome line.
- `internal/bot`: the drain window is a bounded default (`defaultDrainTimeout`, 4 minutes, inside the
  unit's `TimeoutStopSec`) with a per-bot override used by the tests; no new key was added to
  `internal/config`, and this proposal no longer claims one.
- Tests: `internal/bot` drain tests (`drain_test.go`, `drain_manager_test.go`).
