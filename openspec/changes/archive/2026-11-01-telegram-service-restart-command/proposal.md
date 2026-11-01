## Why

The bridge can be interrupted but it cannot be brought back up on purpose. Live evidence from
2026-10-31: asking for a restart from inside a run spends the whole drain window (the process waited
4m0s at 22:09:55 → 22:13:55 for a run that was blocked on the restart request it was issuing, then
stated the interruption and lost the answer), while the same restart asked for from *outside* the
run's own process tree lands clean (22:51:57 → 22:52:14: drain reported "0 run(s) in flight", the new
binary started, and the ledger reconciled without burning anything).

The Master's decision is that a run must not own its own restart at all. What is missing instead is a
command: the manager gets the door, the bot surfaces it in the Telegram menu as an online command —
`/online`, the command that brings the service back online on the current code.

## What Changes

- A bridge-owned operator command `/online` in the Telegram menu (allowlisted chat only): it rebuilds
  the daemon the way `install.sh` does, restarts `pibot.service`, and tells the chat what it did.
- The door is a manager seam (`RequestServiceRestart` on `pi.Harness`), not an agent tool and not a
  shell command the agent runs: no run gets the power to restart the process that owns it.
- Sequencing rule: a restart request never waits for a run that is not itself the restart. If nothing
  is in flight the restart happens now; if a run is in flight, the answer is delivered, the run's
  record closes, and the restart is issued then. Repeated requests collapse into one.
- The restart is issued **outside the service cgroup** — a transient systemd unit — so the process that
  asked survives long enough to finish its delivery and the drain policy is never the mechanism that
  carries the restart.
- **New capability:** `telegram-bridge` gains a service-restart requirement. The drain change keeps
  owning what happens to a run that is in flight when the service stops; this change makes that path
  the last resort rather than the normal one.

## Impact

- `internal/bot`: command dispatch case, menu registration, a pending-restart state on the Bot, and the
  settle-time hook that issues the restart.
- `internal/pi`: `RequestServiceRestart` on the `Harness` seam and its manager implementation.
- `main.go`: wires the real runner (transient `systemd-run --user` unit) behind the seam.
- Tests: `internal/bot` command/sequencing tests with a fake runner; no live systemd in tests.
- Related specs: `telegram-bridge` (restart requirement), composition with `pibot-daemon-restart-drain`.
