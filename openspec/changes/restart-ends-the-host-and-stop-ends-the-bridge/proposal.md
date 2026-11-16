# A self-restart ends the host and a stop really ends the bridge

## Why

The reader tapped an accepted self-restart ask at 16:29:07 on 2026-11-16 and the chat went silent for seven
minutes. The journal of `pibot.service` tells the sequence exactly, and every part of it contradicts a requirement
this project already states:

- 16:29:07 - the ask was accepted, the marker `74f158241a1ea1ac.json` was written with a 10m window.
- 16:29:28 - pi's stderr: `self-restart: the run settled with the ask armed: pi is asked to shut down now, and the
  reader's answer went out before it`.
- 16:29:31 - the bridge drove the wake-up line into the conversation and wrote `74f158241a1ea1ac.wake.json` with
  `spentMs=1794835771346`: the obligation was consumed 24 seconds after the ask, while the next process of the
  conversation had not started and never started on its own.
- 16:29:31 to 16:32:36 - nothing. The bridge kept polling, delivering drafts and answering updates, so the chat was
  not down: it was waiting for a wake-up that had already been marked spent.
- 16:32:36 - the reader stopped the unit himself: `Stopping pibot.service - pi Telegram bot bridge...`. The bridge
  drained: `drain: waiting up to 2m0s for 1 run(s) in flight`, then `drain: 1 run(s) still unsettled after the
  grace, asking the agent adapter to end their turns`, then `drain: giving up on chat 123456789 after
  20.183855308s: the run outlived the delivery its ended turn was promised` and `second signal, exiting without
  waiting for the drain`.
- 16:32:56 to 16:35:57 - the process that had just said it was exiting did not exit. `pibot.service: State
  'stop-sigterm' timed out. Killing.` then `Killing process 1489592 (pibot) with signal SIGKILL.` then `Stopped
  pibot.service`, and `restartable, rebuild happens in /media/brom/storage/Projects/personal/pibot` at 16:35:58.
- The conversation resumed only in the fresh process (MainPID 1515056 started 16:35:57, the session's `pi` pid
  1515082 started 16:35:58) - 6 minutes 50 seconds after the tap, and only because the reader forced a stop whose
  three-minute `stop-sigterm` phase ended in a SIGKILL.

Two failures are visible to the reader in that sequence. The first: a wake-up that was declared spent in the process
that armed it, leaving the conversation waiting for a next process that nothing started, with nothing in the chat
saying what is being waited for or what control the reader may reach for. The second: a stop that announced it was
exiting and then stood alive for three minutes until systemd killed it, which is what made the restart feel hung and
made the service unreadable by hand.

## What Changes

- The owed wake-up of a self-restart is spent when the next process of that conversation begins its run, not when the
  settling process notices the armed ask.
- While a wake-up is owed and has not been reached, the conversation and the journal say what is owed, how long it
  has waited, and which unit and control the reader can use - a reader who wants to move the service by hand is not
  left to guess it.
- A stop that has given up on a run leaves the process inside the bound that control names; standing until
  `TimeoutStopSec` spends itself and systemd sends SIGKILL is treated as the defect it is, not as the normal end.
- The drain window, the exit bound the bridge names, and the unit's stop timeout are read and made to agree, in that
  order from smallest to largest.

## Capabilities

- MODIFIED `agent-host-restart`: a self-restarted host wakes its own conversation with a prompt - the obligation is
  spent at the start of the next process' run, and an owed wake-up that is waiting says so.
- ADDED `agent-host-restart`: an owed wake-up names what it waits for and what the reader can reach.
- MODIFIED `run-interruption`: standing still is not how a stop or a reboot spends its time - after the drain gives
  up, the process must be gone within the bound that control names, with no `stop-sigterm` timeout spent.

## Impact

`internal/manager/drain.go` and the shutdown path it feeds, the self-restart marker and wake-up path (the code behind
the `self-restart: armed` and `self-restart wake-up driven` lines), the agent-adapter shutdown hand-off, and the live
unit's `TimeoutStopSec` against `PIBOT_DRAIN_WINDOW_SECONDS` (written by `install.sh`). Tests live with each of them;
the last row of this change is a measured re-run of the same tap through the journal, since every number above came
from the journal.
