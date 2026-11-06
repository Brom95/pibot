# One conversation runs one turn at a time

## Why, as the journal and git wrote it

The reader asked for a rebuild and a restart at 11:42 of 2026-11-06 (chat 123456789; old daemon pid 3906985, new
daemon pid 3948366, pi child 3948419). What followed is in the record:

- 11:43:15 drain waiting up to 4m0s for 1 run(s) in flight; 11:44:00 `drain: giving up on chat 123456789 after
  1m9.857152563s: the run outlived the delivery its ended turn was promised`; the reader received «⚠️ The run was
  interrupted by a daemon restart before its answer finished … Send your message again to continue.»
- 11:44:02 the new process is up. 11:44:06 `startLocked chat=123456789`. 11:44:08 `reboot announced to chat=123456789
  at the wake-up of its session: owed=false`, then `emit run_start chat=123456789 draft=1 text=empty` - the
  continuation the startup reconciliation drives, with no chat message behind it.
- 11:45:55 that continued turn is at work: its reasoning is in the journal under pid 3948366.
- The reader then sent another message. Nothing between 11:44:02 and 12:35 records it: no `stage=dispatch`, no
  `stage=park`, no second `run_start`, no queue entry.
- Two turns of that one conversation nevertheless ran side by side. In git: 0c4d7e9 at 12:18:01 «pi: name the
  prompts a queue still holds when the daemon goes down»; 2cbde14 at 12:20:21 «openspec: close the menu and removal
  rows this run measured; add the change for the phantom run»; f93c730 at 12:21:45 «openspec: record what the
  phantom-run change measured, and close the removal change». In the tree: two writers creating the same new file
  with the same helper names, and two sets of closure notes in one tasks file.
- The turns noticed each other; the bridge did not notice either. At 12:11:53 «В файле задач появились строки,
  которых я в этом прогоне не писал», at 12:13:14 «В репозиторий пишет второй writer», and only at 12:16:50 did one
  of them conclude that the other writer was the same session, resumed beside itself.

## What this costs

Two turns share one agent session, one working tree and one chat. Each undoes the other's files, each writes a
second version of the same work, and the reader sees the same half-finished sentence arrive twice. Nothing in the
bridge's bookkeeping saw the second turn, so `/status`, the queue, the run ledger and the drain all describe a
conversation that is not the one actually running. This is the same family as the two losses of the same morning:
the bridge reporting, or failing to report, a run the agent had already stopped being part of.

## Not established, and said so on purpose

No component is named as the culprit yet. The bridge logged no dispatch, no park and no `run_start` for the
reader's message, so the bridge did not knowingly send a second prompt - and the harness running inside the session
can start a turn of its own from a queued message without the bridge seeing it. Task 1 is the diagnosis that names
the mechanism from code and journal together, and nothing below it is designed before that reading exists.

## Direction, not yet a design

One conversation carries one turn at a time. A continuation the startup reconciliation starts and a turn a reader
message would start cannot both hold the same session: whichever came second waits, or is refused with a reason the
reader sees. Every prompt the agent receives is one the bridge recorded, so a run nobody opened cannot exist.

## Not in this change

- What a second reader message should do while a run is going - join it as a steer, or wait - belongs to
  `reader-text-steers-the-run`. This change owns only the invariant that two turns never run at once.
- The emergency stop (`emergency-stop-for-runs`) and the phantom-mark fix (`a-handled-prompt-never-opens-a-run`)
  stay the separate changes they already are.

## Impact

- Affected spec: `telegram-bridge` (one added requirement; the startup reconciliation requirements already live there).
- Affected code: named by task 1. Candidates are the startup reconciliation in `internal/manager/resume.go`, the
  dispatch and park path in `internal/pi`, and the run ledger.
- Affected tests: a red-first reproduction, per the bugfix workflow in AGENTS.md - this is behaviour already wrong,
  not a feature being asked for.
