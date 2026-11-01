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

The drain timeout is a bounded default (four minutes, inside the unit's `TimeoutStopSec`) with a
per-bot override the tests use — no key was added to `internal/config` — and a run that refuses to finish inside it is ended by the manager rather than waited out (Decision 8). The
`install.sh --immediate` flag this proposal once promised was never implemented; the bounded window is
the escape hatch, and that is recorded here so the artifacts do not claim a feature that does not exist.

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

## Decision 7: a live restart test proved the drain alone was not enough

The first live test was a restart issued while this very run was in flight, and the run was lost.
The journal for PID 299546:

```
19:02:54 pibot: received signal terminated
19:02:54 pibot: shutdown signal received, draining the run in progress
19:02:54 pibot: drain requested, the poll loop will stop fetching new updates
19:02:57 pibot: drain: waiting up to 5m0s for 1 run(s) in flight
19:04:25 systemd: pibot.service: State 'stop-sigterm' timed out. Killing.
19:04:25 systemd: Killing process 299546 (pibot) with signal SIGKILL.
```

The bridge drained exactly as designed. It was defeated by two unit facts, both corrected:

1. **KillMode was the default, `control-group`** (systemd.kill(5): SIGTERM to every process in the
   unit), and the agent process lives in the same cgroup, so it was signalled directly and died
   before the bridge finished waiting. The unit now sets `KillMode=mixed`, which sends SIGTERM to
   the main process only.
2. **There was no `TimeoutStopSec` at all** — the default 90s applied, and the SIGKILL arrived 91
   seconds after the signal, while the drain had a 5-minute window. Earlier notes in this change
   claimed a 15-minute deadline, which was wrong for this unit. The unit now sets
   `TimeoutStopSec=300` and `defaultDrainTimeout` is 4 minutes, so the bridge always decides,
   delivers, and announces before systemd acts.

The bridge then closes its own agent sessions (`CloseAll`) once the delivery decision is made, so
nothing is left for systemd to kill with an answer still inside.

## Decision 8: the drain asks the manager to end the run it cannot wait for

The second live test, 2026-11-01, reproduced the case the drain could not serve. The restart was
issued by the run itself (`install.sh`, blocked in `systemctl --user restart`), so the run could not
reach its end no matter how long the bridge waited:

```
08:35:10 pibot: drain requested, the poll loop will stop fetching new updates
08:35:28 pibot: drain: waiting up to 4m0s for 1 run(s) in flight
08:39:28 pibot: drain timeout after 4m0s with 1 run(s) still in flight
```

A run blocked inside the command that requested the restart is a deadlock, not a slow run: the run
waits for the daemon to exit and the drain waits for the run. Waiting cannot resolve it. The Master
chose the other side of the choice this change recorded, and the research below is what decides how
the request is made.

**What the agent seam actually offers** (pi's own RPC reference, `docs/rpc-commands.md`, and the RPC
mode contract in `docs/rpc.md`):

- `abort` — "Abort the current operation **and wait for the session to become idle before
  responding**". It is a request to end the turn, and its response is the proof the turn ended. In
  the implementation it marks the run as abort-requested, aborts any retry/compaction in progress,
  aborts the run's signal — which is the signal tool handlers receive (`docs/extensions.md`,
  `docs/codemode.md`: every tool handler is given `signal: AbortSignal`) — and then waits for idle.
  So the request reaches an in-flight tool call, which is exactly the blocked case.
- `prompt` with `streamingBehavior: "steer"` — "delivered **after the current assistant turn finishes
  executing its tool calls**". Asking the agent politely in conversation is therefore useless here:
  a steering message lands behind the very tool call that is blocking. The request has to go to the
  manager, not into the transcript.
- Closing stdin is an *orderly* shutdown that "completes after the current command or after the
  active run emits `agent_settled`" — so `CloseAll` cannot end a blocked run either, and it belongs
  after the abort, which is where it already sits.
- The bridge's own `rpcTimeout = 120 * time.Second` exists precisely because `abort` does not return
  until the session is idle.

**The general shape** (graceful-shutdown practice: stop admitting work, drain in-flight work with a
deadline, then cancel what refuses to finish) is what the drain already did in its first two steps; the
missing step was the third one — cancelling the unit of work that will never finish on its own.

**The decision, as implemented:** a short grace for a run that would otherwise finish naturally (so a
nearly-finished answer is never aborted), capped at a third of the drain window; then
`Harness.Abort(chatID)` for every run still in flight, concurrently, each bounded by the remaining
window; then the wait for that run's delivery to complete, which is the normal delivery path with its
normal single notifying message; and only then the existing flush-and-announce fallback. The run the
drain ended gets an outcome line that names the daemon restart, because "the run was interrupted"
without saying by what is a half-truth in a chat that is watching a reinstall happen.

**Why this is safe for the installer that triggered it:** the abort may kill the very command that
asked for the restart, and by then the restart has already been delivered — `install.sh` builds into
`~/.local/bin/pibot` at line 50, writes the unit with `TimeoutStopSec=300` and `KillMode=mixed`
before line 132, and only then calls `systemctl --user restart` at line 134. What a drain-cut abort
can cost is the installer's trailing smoke check, never the installation.
