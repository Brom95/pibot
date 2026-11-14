# Proposal: the agent restarts the host that answers it

## Why

The reader's word, 2026-11-14: «меняй спеку, ты можешь перезапускать свой же процесс», and the tap on the
question that followed — «Мне перезапускать свой процесс самому, или просить тебя подтвердить одним тапом?» —
was «Я сам, без тапа (рекомендую)», whose option text carried the guard this change implements: a word in the
chat before the host ends, and not more often than once per session per ten minutes.

The need is measured, not imagined. A change to this project's extension code is read by a *host process*, and
the process that answers a session does not re-read it. Measured today: the process answering this session began
at 10:59:03 local (`ps -o lstart=` on the `pi` process, parent `pibot` at 10:58:29), while the extension it
loaded was rewritten on disk at 16:36:20 the same day — `~/.pi/agent/extensions/workbench/index.ts` and
`openspec-core.js`, 4 files, 6 490 characters of tool description (the number the wiring test prints). The
installed text is current; the running process has never read any of it. Every reload since morning therefore
went through the reader: `journalctl --user -u pibot.service --since today` shows six `Stopped → Started` pairs
(01:27:17, 07:12:50, 08:38:35, 10:10:25, 10:11:05, 10:58:30), and each of them took the bridge and every agent
host with it: the unit the installer writes carries `KillMode=mixed`, so the main process is asked to drain and
the rest of the control group, where the agent processes live, is SIGKILLed at the stop deadline
(`internal/app/unit_window_test.go:157` pins that line) — and three chats were being served that day.
Reloading one session's extension cost a restart of the whole service, with the other chats' runs in it.

What the live spec says today, in `Restart the daemon service on command`: the bridge «SHALL NOT give a run the
ability to restart the process that owns it», and its scenario `A run cannot restart its own process` refuses
any «prompt, tool or composed text» that hands the bridge's rebuild-and-restart command to the agent. The Go
side states the same reading outright (`internal/pi/restart.go`): "not an agent tool, not a command offered to
the agent … the process that owns a run must not be the one that decides when that run dies." That is why this
run told the reader on 2026-11-14 that it could not restart its own host, and why the sentence has to be
narrowed rather than worked around: what the guard protects is the **service** — every chat, every run in
flight, and the loop a service-restarting run can start — and the same sentence, read whole, also covers the
one process whose restart reloads one session's code and reaches nobody else.

## What Changes

- A new capability, `agent-host-restart`: a tool a session can call that ends **the agent host that called it**
  and nothing else. It arms the act at the ask, asks pi to shut the host down when the run settles (pi's own RPC
  deferral, `ctx.shutdown()` in `docs/extensions.md`), and keeps the marker of the accepted ask outside the
  process, because the process that restarts is the one that must not restart again.
- It never rebuilds, never starts a unit, never signals `pibot.service`, the bridge, or another session's host.
  A change to the Go code still needs the reader's `/restart`; this change does not touch that command, its
  drain, its pending approval, or its notices.
- `telegram-bridge`: the requirement `Restart the daemon service on command` is removed and re-issued as
  `No run reaches the service restart`, with six of its seven scenarios word for word and the seventh retitled
  and rewritten so that its prohibition names the service. The replacement is explicit rather than a MODIFIED
  block because a scenario title cannot be renamed inside one: the validator reports the old title as omitted.
  The run's own host moves to the new capability, where it is bounded by a window rather than by a refusal.
- Added on 2026-11-14, from the first live act (the change's own rows 4.2-4.4 are the reading that found them).
  Both are Go behaviour, and both belong here because both are the act of a host that ended itself:
  - The host that ended itself left a **draft open behind it**: the run delivered and settled, the bridge opened a
    successor draft for a block the run would never carry, and `onProcessExit` took its "no run in flight, nothing
    to finalise" branch and left it. That draft was replayed on the 30-second timer four times and delivered
    4 min 3 s after the run's end, which is the stale block of thoughts the reader saw, and the `draft="3"` that
    row 4.2's Verify line already refuses. Added to `agent-host-restart`.
  - The reader's **emergency control refused to be emergency**: his `/reboot` arrived while his own `/restart`
    was held behind his run, and the drain collapsed it (`internal/manager/drain.go:725-741`) with the reason "two
    rebuilds for one reader's complaint". The held request only fires at an ending that may never come, so the
    collapse left him with 84 seconds of standing still and the message «уже запланирован перезапуск». Added to
    `run-interruption`: an emergency ask that names a conversation whose restart is held escalates that request —
    it cuts, closes the record as cut, and asks the door once.

## Capabilities

### New

- `agent-host-restart`: what a run may end (its own host), what it may never end (the service, another chat),
  the window that keeps the act from looping, and the account the reader and the journal each get.

### Modified

- `telegram-bridge` — `Restart the daemon service on command` removed, `No run reaches the service restart`
  added in its place: the prohibition is on the service, not on the process the run is living in.
- `agent-host-restart` — besides the capability's own requirement, what the ending of a self-ended host owes the
  chat that was answering: no draft left open, no block delivered after the ending, no unsettled record behind it.
- `run-interruption` — a new requirement: the emergency ask escalates a restart already held behind the run it
  names, and asks the door once.

## Impact

- `tools/agent-extensions/workbench.ts`: the tool, the window guard, and the settle-time shutdown; the
  registration test that says "exactly the six tools" becomes seven, and the description-cost test carries the
  seventh number.
- `tools/agent-extensions/workbench.wiring.test.mjs`: red first, then green — the ask arms, the window refuses
  with the age it measured, a host with no shutdown request is refused, the shutdown arrives once and only at
  settle, and the tool ends no process by any other route.
- No Go file changed for the tool itself. The properties this capability leans on are already the bridge's:
  `onProcessExit` clears a session's running mark and closes its open questions, a later reader message raises a
  fresh host, and a graceful exit sets no `restartNotices` entry, so the fresh host is not told its turn was cut —
  section 4 measures all three in the live journal instead of trusting the reading. The fresh host on the next
  prompt is the live requirement `Resume a detached session on the next prompt`.
- Sections 5 and 6 do change Go, on the reading section 4 produced:
  - `internal/pi/manager.go` — `onProcessExit`: the branch taken for a session whose run has already settled
    returns "nothing to finalise" while a draft of that run is still open; it owes that draft an ending.
  - `internal/bot/` (the draft chain and its replay) — a successor draft opened at a closing that has no run
    behind it is what rode the 30-second timer for four minutes; its tests are `draft_replay_test.go` and
    `cadence_delivery_test.go`.
  - `internal/manager/drain.go` — `RequestReboot`: the `d.held` collapse that refuses the emergency ask; its
    tests are `drain_reboot_test.go`.
  - `internal/bot/restart.go` and the wording table in `internal/ui/telegram/` — the sentence the escalated
    emergency ask answers with, in place of the «already underway» refusal.
- The machine's rules file is not edited: the rule that this act is the reader's word lives in the tool's own
  description and guidelines, where the agent reads it before calling, and a second copy in `AGENTS.md` would
  only be a second thing to keep true.
