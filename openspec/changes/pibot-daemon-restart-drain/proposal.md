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
- A forced path stays available: `install.sh --immediate` restarts now, for the
  cases where the answer in progress does not matter.

## Impact

- `install.sh` (unit contents and the restart step).
- `main.go` and `internal/bot/bot.go`: drain state, poll stop, drain timeout.
- `internal/config`: drain timeout setting.
- Tests: `internal/bot` drain tests.
