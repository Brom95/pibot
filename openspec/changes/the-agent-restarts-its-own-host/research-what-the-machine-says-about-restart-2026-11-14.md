# What the machine says today about a run restarting a process (2026-11-14)

Rows 1.1 and 1.2 of this change. Everything here is quoted or measured, with the place it was read from, so the
next reader argues with text and not with anyone's memory.

## 1. The live prohibition, in its own words

`openspec/specs/telegram-bridge/spec.md:1235-1238`, requirement `Restart the daemon service on command`:

> The system SHALL expose a bridge-handled command that rebuilds and restarts the service, reached through
> a manager seam, and SHALL NOT give a run the ability to restart the process that owns it. The command is
> handled by the bridge itself, is available only on the chat the bridge answers, and is issued through a
> mechanism outside the service's own cgroup.

Its scenario, `openspec/specs/telegram-bridge/spec.md:1252-1256`, `A run cannot restart its own process`:

> - **WHEN** a run is working in the bridge
> - **THEN** no capability given to that run restarts the service, and no prompt, tool or composed text
>   hands the bridge's rebuild-and-restart command to the agent

The Go side states the same reading more bluntly, `internal/pi/restart.go:11-16`, above `ServiceRestarter`:

> The door is deliberately absent from everything a run can reach. It is not an agent tool, not a command
> offered to the agent, and not a shell the agent is expected to run: the process that owns a run must not be
> the one that decides when that run dies. A run that wants the service brought up on new code says so in its
> answer, and the operator types the command. That is the difference between a bridge that restarts cleanly and
> a run that blocks on killing its own host.

Read as written, all three cover the process the run is living in, not only the service. That is why this run
told the reader on 2026-11-14 that it could not restart its own host. Two of the three sentences name the
service in the same breath ("restarts the service", "the bridge's rebuild-and-restart command"), and the third
(`SHALL NOT give a run the ability to restart the process that owns it`) does not: the process that owns a run
is also the host the run is speaking through. This change narrows that sentence to the service, and puts the
run's own host under a new capability with its own bound.

## 2. What the reading costs the reader today

| Fact | Number | How it was read |
| --- | --- | --- |
| Restarts of the service today | 6 | `journalctl --user -u pibot.service --since today`: `Stopped → Started` pairs at 01:27:17, 07:12:50, 08:38:35, 10:10:25, 10:11:05, 10:58:30 |
| Chats the bridge served today | 3 | `journalctl --user -u pibot --since today \| grep -oE "chat=[0-9]+" \| sort -u \| wc -l` |
| The host answering this session began | 10:59:03 local | `ps -o lstart= -p 3234103` (`cmd=pi`), its parent `pibot` 3233920 began 10:58:29 |
| The extension that host loaded was rewritten at | 16:36:20 local | `stat -c '%y' ~/.pi/agent/extensions/workbench/index.ts ~/.pi/agent/extensions/workbench/openspec-core.js` |
| Tool-description text that host has never read | 6 490 characters over six tools | the `DESCRIPTION LENGTHS ... total=6490` line printed by `tools/agent-extensions/workbench.wiring.test.mjs` |

So the installed text is current and the running process carries the text of five hours earlier. Nothing in the
bridge can re-read an extension in place: the reload is a new host process, and today the only way to one is a
service restart, which takes the bridge and every host in its control group — the unit carries `KillMode=mixed`,
main process asked to drain, the rest SIGKILLed at the stop deadline (`internal/app/unit_window_test.go:157`).

## 3. What the change narrows, and what it leaves exactly as it is

Replaced: the requirement `Restart the daemon service on command` is removed and re-issued as `No run reaches
the service restart` — six scenarios word for word, the seventh retitled and rewritten so its prohibition names
the service. A scenario title cannot be renamed inside a MODIFIED block (the validator reports the old title as
omitted), which is why the delta says plainly what it does.

Untouched: the reader's `/restart`, the rebuild in the recorded directory, the transient unit outside the
service's cgroup (`internal/app/restart.go:88-105`), the drain and the stop order, `KillMode=mixed`, the
restart notices (`manager.go:2902-2908`), and the bridge's own refusal to be restarted by anything it hands a
session. A Go change still costs the reader a command, and this change says so in the tool's description.

What the new capability adds: a tool whose reach is the calling process, the window of section 4 of
`design.md`, and a journal line per ask. No Go file changes.

## 4. The numbers a later review re-measures rather than re-argues

1. Whether one host reload still costs a service restart for anything that does not need one: recount the
   `Stopped → Started` pairs per day, and count `self-restart:` journal lines instead.
2. Whether the window guard held across a restart: the refusal the fresh process gets, and the age it names
   (row 4.2 of this change quotes it for the first time).
3. Whether an accepted ask ever costs the reader an answer: count `Agent process exited unexpectedly` lines in
   the journal next to `self-restart:` lines (`manager.go:986` is where that text is emitted).
4. Whether the description's cost is still paid: the `DESCRIPTION LENGTHS` line, now with the seventh tool in
   the sum.
5. Whether the two chats of one project directory ever want separate windows: the refusals that name a shared
   window's age, if any are ever reported.
