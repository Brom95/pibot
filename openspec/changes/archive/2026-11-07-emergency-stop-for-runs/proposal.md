# Proposal: emergency /stop and /reboot that cut at once

## Why

The Master reports that `/stop` no longer stops the agent immediately, and says it should behave like an emergency stop button. Today the command is an ordinary command in the update-handling path: it is handled after the update is parsed and dispatched, and the abort it performs is conditional. Measured: `internal/bot/bot.go:3098` dispatches `case "stop": return b.stopRun(ctx, msg.Chat.ID)`, and `internal/pi/manager.go:1369-1389` is `Manager.Abort` which returns early when the session status is not `running` and otherwise calls `s.Client.Abort(ctx)`.

This is a stop-button design question, not a single bug: what has to be proven is how much time the daemon spends between the update arriving and the agent process being told to stop, and where that time comes from - the bridge queue, the conditional abort, or the agent program's own abort semantics.

## What changes (after the measurement)

- The command stops being an ordinary chat command: it is recognised before the run-specific handling, so a chat that is busy streaming still takes the command.
- A stop is remembered per chat even while the daemon is mid-delivery, and the pending stop is applied to the run that is in flight rather than only to a session found in the `running` state.
- The stop reports what it did in one line: which run was stopped, and what happens to the draft that was mid-delivery.
- Research first, per `AGENTS.md`: read pi's own abort semantics (`internal/pi/vocabulary.go`, pi RPC docs) and the Telegram side (callback and message updates racing a long edit) before changing anything.
- `/reboot` becomes an emergency control: it ends the run in flight with no grace phase and no wait for delivery, closes that run's record as cut, and asks for the process to be replaced immediately afterwards. The Master chose the hard axe deliberately - a button that waits is not an emergency control.
- `/stop` keeps the same axe over the run: it ends the run in flight now rather than at the next convenient boundary, and reports what was cut and what happened to a draft that was mid-delivery.
- `/restart` stays the soft path already built: a restart the centre holds behind the run's record, for the case where the answer should still reach the chat.
- `AGENTS.md`'s standing rule that the daemon is reinstalled after every code edit is removed by this change, with these controls as what replaces it: the daemon is rebuilt when a build is meant to run, and an emergency control reaches the running process without a rebuild at all.

## Measured 2026-11-06: the cut is asked and never lands

The Master's requirement of 2026-11-06: «команда /stop должна обрывать ран! /reboot должен перезапускать сервис
сразу, а не ждать конца рана 3 минуты». The journal of that day says why the present shape cannot.

- `/stop` is reached and answered, and the run keeps going. At 07:08:29 five `/stop` updates
  (ids 988562289-988562313) each got "🛑 Stopping agent..." within a second; the run was still in flight at the
  next restart, which the drain counted: `drain: waiting up to 4m0s for 1 run(s) in flight`.
- The cut request is a promise the kernel does not owe us in the shape we send it. pi's `abort` «Abort the
  current operation and wait for the session to become idle before responding»
  (`docs/rpc-commands.md:94-105`, release 1.5.0). So the call returns only once the run is already over: it is
  an acknowledgement, not a lever, and a run that never idles never answers it.
- That call is then silenced by our own ceiling. `rpcTimeout = 120 * time.Second`
  (`internal/agent/pi/client.go:28`) bounds every RPC, so an abort that is waiting for idle is abandoned at
  120 s with `ErrRPCTimeout`, and nothing in the drain reads that as "the cut was not acknowledged".
- Measured outcome, twice in four minutes: `07:09:14 drain: 1 run(s) still unsettled after the grace, asking the
  agent adapter to end their turns`, then `07:12:59 drain timeout after 4m0s with 1 run(s) still unsettled`,
  `07:12:59 drain: giving up on chat 123456789 after 4m18.7s`, and only then
  `⚠️ The run was interrupted by a daemon restart before its answer finished`. A stop that takes 4 min 18 s is
  not a stop valve; and the stop valve is what the Master says the process must be.
- The kernel does have the lever this bridge never sends. `abort_bash` («Abort a running bash command»,
  `docs/rpc-commands.md:511-520`) is a separate command, and the runs that will not idle are runs sitting inside
  a tool call - including the run that called `systemctl --user restart` and is waiting for the daemon that is
  waiting for it (`internal/manager/drain.go:24-27` names that deadlock in a comment).
- The children do not go quietly. With `KillMode=mixed`, systemd SIGKILLs what the daemon left alive at the
  deadline: `pibot.service: Killing process 3762568 (ripwire)`, `(npm exec duckdu)`, `(sh)`,
  `(node-MainThread)` at 07:08:24. A daemon that reaches for systemd to kill its own children is a daemon whose
  valve is not in its own hands.

## What changes, on top of the rows already written here

- The cut is sent in the kernel's own order: `abort_bash` first when a tool call is executing, then `abort`, and
  the abort is given its own short deadline instead of the ordinary RPC ceiling, because pi's `abort` is known
  to wait for idle.
- A cut that is not acknowledged within the named bound ends the run anyway: the centre closes that run's record
  as cut, the interface says so in the run's own outcome line, and the daemon kills the agent process it owns.
  That is the reserve valve, and it is the daemon's own act, not systemd's deadline.
- The drain stops standing still for a run that ignored the cut. The window today is grace, then the request,
  then the whole rest of four minutes; the bound at which a run is given up on becomes the cut bound, so the
  worst stop is the bound plus the delivery wait, and the numbers are named in the row that re-tunes them.
- `/reboot` leaves inside its own bound and stops inheriting the drain at all, and the unit's
  `TimeoutStopSec=300` stays what it is named to be - a reserve nobody should be waiting on. The row that
  re-tunes the drain names what the unit keeps and why `KillMode=mixed` stays.
- A stop is not undone by the thing that was running. At the time this change was proposed, a goal extension
  re-armed a run right after an abort, so a chat that was stopped was running again within seconds. That extension
  is off this machine: the goal pair was withdrawn on 2026-11-06 (`2283700`, this repository's own
  `pi-extensions/goal/` deleted by `67bd09c`) and the reader removed `pi-goal-x` from `~/.pi/agent`. The requirement
  stays regardless of who the asker was: an ended run must not be followed by a run the reader never asked for, and
  row 12.3 measures whether anything on this machine still re-arms. The rows that used to own that behaviour live in
  `archive/2026-11-06-withdrawn-goal-rides-the-agent-loop`; this change adds no goal rule of its own.

## Impact

The command path in the bridge, the stop path in the centre, the abort path in the pi adapter, and the drain
window this deployment configures (`PIBOT_DRAIN_WINDOW_SECONDS`, `TimeoutStopSec` in `install.sh` and in
`~/.config/systemd/user/pibot.service`). One new user-facing command (`/reboot`) and one emergency row on the
keyboard. `AGENTS.md` changes: the standing reinstall rule is dropped and replaced by the emergency controls
plus a deliberate rebuild step. A test-first change: the delay is reproduced as a failing test before the design
is applied.

Relationships. `layered-module-architecture` 6.4 is ticked - the centre drain, the restart door and the
restartability declaration are in the tree (`internal/manager/drain.go`, `internal/app`), so the dependency row
7 noted is satisfied and the gate is open. `reader-text-steers-the-run` owns how fast a control reaches the
daemon while a reader message is mid-handover; this change owns what the control does once it is handled -
neither moves the other's code. What used to re-arm a run an abort ended was the goal loop of
`goal-rides-the-agent-loop`; that change was withdrawn on 2026-11-06 and the extension behind it is off this
machine, so nothing declares that owner any more - row 12.3 measures whether any re-arm is still reachable here.
