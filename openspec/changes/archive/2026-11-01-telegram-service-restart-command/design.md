## Context

Two live measurements from 2026-10-31 define the problem space:

- Restart asked for **from inside the run** — an agent running `install.sh` as a tool call: the old
  process held `DrainAndWait` for the full `StopTimeout` (4m0s, 22:09:55 → 22:13:55) waiting for a run
  that was itself blocked on the restart request, then stated the interruption and the answer was lost.
- Restart asked for **from outside the run's process tree** — a transient unit that waits for the run
  to settle and then installs and restarts: drain reported "0 run(s) in flight", the new process came
  up on the new binary at 22:52:12, and reconciliation ran against the ledger with nothing burned.

The Master's ruling (2026-10-31): a run should not be able to ask for its own restart. This change is
therefore not about making self-restart safe; it is about giving the service a **command**, the way it
already has `/stop`, `/compact` and `/status` — an operator command the bot handles itself.

## Research findings

- Telegram command rules (`setMyCommands`, BotCommand): a command is 1–32 characters, lowercase Latin
  letters, digits and underscores only, and at most 100 commands may be registered per scope
  (descriptions up to 256 characters). `online` satisfies the rules. The bridge already caps its menu at
  100 entries and already dedups bot-owned names against the agent's own commands, so adding a name
  here cannot push the menu over the limit.
- A menu command arrives as an ordinary text update. The bridge already parses `/name` with
  comma-separated arguments, so the command needs no new transport work — only a dispatch case and a
  menu entry, which is exactly how `/status` and `/compact` are built.
- systemd user semantics: `systemctl --user restart <unit>` issued *by a process inside that unit*
  terminates the caller, which is why the drain path is what carries it today. `systemd-run --user
  --unit=…` starts a separate transient unit whose cgroup is not the caller's, so the bridge survives
  the request. Both shapes were used live in this session; only the transient one was clean.
- `install.sh` is the project's own rebuild-and-restart path: it builds, writes the unit,
  `daemon-reload`s, restarts the service and smoke-checks `getMe`. It is the action the command should
  perform, not a bare `systemctl restart`, because a restart that does not rebuild would leave the
  daemon running the code it already had — which is the gap the Master named.

## Decision 1: the door is on the manager, and it is not an agent capability

`pi.Harness` grows a capability seam — `ServiceRestarter.RequestServiceRestart(ctx) error` — beside the
resume seam, and the bridge's command handler reaches it the way it reaches any other manager capability.
The manager performs nothing itself: it is injected with a `RestartFunc` and reports `ErrNoRestartRunner`
when none is wired, so a bridge with no deployment says it cannot restart instead of inventing a way. It is deliberately **not** a tool the agent can call and
not a shell command the agent is expected to run: the process that owns a run must not be the one that
decides when it dies. That is the whole difference between the two measurements above, and it is the
Master's decision, not an implementation convenience.

## Decision 2: a request is a fact, not an action in place

`/restart` records a pending restart on the Bot and answers the chat with what will happen. The action is
issued at the points where a run's record closes — the run reporting its end, a prompt that never became a
run, a run the bridge gave up on — and immediately when nothing is on the record. This is what keeps the drain window out of the picture: the
restart is never issued into a live run, so `DrainAndWait` is not the mechanism that carries it.

One pending request at a time. A second request while one is pending is answered as "already underway"
and does not queue a second restart. A request that arrives while the process is already draining is
dropped with a journal line rather than queued for a settle that will never come. A request that could not
be issued is consumed: it is reported once, not retried on every settled run.

## Decision 3: the runner lives outside the service cgroup

The runner is injected into the manager by the composition root that builds a real bridge (`bot.New`),
because the manager must not know how a service is started. It starts a transient unit, with the request
time in the unit name because a transient unit cannot be created twice under one name while its record
still exists — which is what a restart followed by another restart would hit:

```
systemd-run --user --unit=pibot-restart … <shell> -c 'cd <project> && ./install.sh'
```

Which `<project>` is — Decision 5. It is not the bridge's working directory.

The unit does the rebuild and the restart; the bridge keeps running until systemd stops it, which by
then is after its own answer. The seam is an interface so the tests use a fake runner and no test ever
touches systemd. If the runner cannot be started — no `systemd-run`, no user session — the chat is told
the restart was not issued and the journal names why. The bridge does not fall back to killing itself,
because that fallback is the drain-burning path this change exists to replace.

## Decision 4: what the chat hears

`/restart` answers once, saying what was started (the rebuild and the restart) and whether it is happening
now or after the current answer. The service coming back is already announced by the startup status
line, so the bridge does not announce the same event twice. Nothing is said about the run that was in
flight: the ledger and the drain policy own that, and `telegram-durable-run-ledger` already specifies
what a chat hears about a run.

## Decision 5: the rebuild target is recorded by the deployment, not guessed

The runner as shipped rebuilds in `cfg.WorkingDir`. The live deployment has `workingDir =
/media/brom/storage/Projects/personal` while `install.sh` lives in
`/media/brom/storage/Projects/personal/pibot`, and `Config` has no `ProjectDir` field, so the command would
answer "Restarting:" and rebuild nothing — the runner only checks that `systemd-run` accepted the unit, not
that the script inside the unit could run.

The installer is the only component that knows the directory it installed from, and `install.sh` has a
standing rule never to touch the settings file (it reports "Settings file already exists … leaving untouched").
So the record goes where the installer already writes: the unit it generates carries
`Environment=PIBOT_RESTART_PROJECT_DIR=<the installer's own directory>`, and `wireRestartRunner` wires the
runner only to a directory that actually carries `install.sh`. Where no such directory is recorded nothing is
wired, and the chat hears the refusal `ErrNoRestartRunner` already produces instead of a restart that was never
going to happen.

## Held for the Master, and settled

The Master chose the name: `/restart`, and `/online` is not registered. The rebuild is part of the command
by default, because a restart that keeps the binary the daemon already had does not close the gap this
change exists to close. There is no "restart without building" variant: if the Master wants one, it is a
separate small command, not a flag to guess at.
