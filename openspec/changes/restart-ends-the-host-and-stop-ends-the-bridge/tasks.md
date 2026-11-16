# Tasks

## 1. The fact on the record

- [x] 1.1 The sequence of the failed restart is recorded where the next session can re-read it.
  Verify: `design.md` carries the stamps measured from the journal of `pibot.service` on 2026-11-16 - ask armed
  16:29:07, host ended and idle-exit handling 16:29:28, wake-up driven and spent 16:29:31, the woken process pid
  1512402 dying in that same second with `status="running" draft="3"` and an empty `run_end`, the reader's message
  16:30:59, his `/reboot` 16:31:16, his stop 16:32:36 with "1 run(s) in flight", the give-up 16:32:56 after 20.18s,
  the `stop-sigterm` timeout and SIGKILL 16:35:57, the fresh process 16:35:58 - with the derived waits (24s, under
  1s, 1m28s, 1m20s, 3m05s, 3m01s, 6m51s), the live bounds (180/120/on-failure) and the counts (148 stops in 14 days, 1
  timer kill of the main binary), and names each reading by its window and pattern so it can be re-run. No number is
  carried that a reading does not print.
  Measured 2026-11-16: design.md written from re-readings of the journal of pibot.service (user scope) on 2026-11-16, all stamps quoted as printed: ask armed 16:29:07 (t=1794835747), host ended 16:29:28 with `exited its process while idle with draft "2" still on it`, wake-up driven and spent 16:29:31 (`self-restart wake-up driven … owed=false`, 74f158241a1ea1ac.wake.json spentMs 24 s after the ask), the woken pid 1512402 died in that same second (`onProcessExit chat=123456789 detached=false status="running" draft="3"` then `emit run_end chat=123456789 draft="3" text=""`), the reader's message 16:30:59 and his `/reboot` 16:31:16 each with no line following them, his stop 16:32:36 (`Stopping pibot.service`, `drain: waiting up to 2m0s for 1 run(s) in flight`), the give-up 16:32:56 (`giving up on chat 123456789 after 20.183855308s`, `second signal, exiting without waiting for the drain`), the timeout kill 16:35:57 (`State 'stop-sigterm' timed out. Killing.`, `Killing process 1489592 (pibot) with signal SIGKILL.`), the fresh process 16:35:58. Waits stated from those stamps only: 24 s, under 1 s, 1 m 28 s, 1 m 20 s, 3 m 05 s, 3 m 01 s, 3 m 21 s, 6 m 51 s. The first writing of this note gave 1 m 52 s and 1 m 37 s for the death-to-message and reboot-to-stop pairs; recomputed from the stamps above those pairs are 1 m 28 s and 1 m 20 s, and 1 m 37 s is the reader's own message to his stop. Counts measured: 148 lines `Stopped pibot.service` in the 14-day window read, 1 line `Killing process .* \(pibot\) with signal SIGKILL`, and the live bounds read from the unit - TimeoutStopSec=180, PIBOT_DRAIN_WINDOW_SECONDS=120, Restart=on-failure. Every reading is named in the page by its window and pattern (find 16:28-16:37; fold 16:29:20-16:32:40, 60 lines 38 shapes; find run_end|onProcessExit|notice 16:29:25-16:33:00, 18 matched; around the /reboot match, 8 lines; count of the three kill/stop patterns at a 20000-line ceiling; service_journal state). The deeper reading contradicted this change's first proposal, which said no next process had started: one did start (pid 1512402) and died in the second it began, so proposal.md and both spec deltas were rewritten to the measured shape - `openspec validate restart-ends-the-host-and-stop-ends-the-bridge --type change --strict --json` now answers valid: 1 of 1, issues [].

## 2. The run whose process ended is ended at that exit

- [x] 2.1 A process that exits while its run is running closes that run's record in the same pass.
  Verify: a test drives `onProcessExit` for a non-detached session in the running state and asserts the record is
  closed, the outcome line naming the process's exit is delivered, and the drain's unsettled ledger counts nothing
  for that chat afterwards. It must fail first against the code as measured: the idle case of 16:29:28 closes the
  draft and lets the session go, while `status="running" draft="3"` at 16:29:31 left a record the drain counted as
  "1 run(s) in flight" 185s later. The idle behaviour of that same handler stays asserted, unchanged.
  Measured 2026-11-16: Red first, in internal/manager/dead_midrun_process_test.go: two tests written before any Go change, run with `go test ./internal/manager/ -run 'TestARunEndedByProcessDeathLetsTheDeadSessionGo|TestTheNextMessageAfterADeadMidRunProcessIsNotHandedTheDeadSession' -v`, both printed --- FAIL: the first at dead_midrun_process_test.go:35 - "the session of a process that died mid-run stayed bound to the chat: the next reader message is sent to a process that is gone, and the run record the bridge opened for it is never closed"; the second at :66 - "Reattach handed the chat back the session of a process that died mid-run: the next prompt reaches a process that is gone instead of a host raised for it", FAIL github.com/brom/pibot/internal/manager 0.006s. The mechanism those failures name is in retireExitedSession (internal/manager/manager.go): the `status="running"` with a draft branch cleared the running mark and published the ending - the journal line `emit run_end chat=123456789 draft="3" text=""` of 16:29:31 is that publish - but unlike the `draftID == ""` branch and the idle-with-draft branch it never called removeLocked, so the dead session stayed in m.sessions. Reattach then returns that session for the chat, which is what carried the reader's 16:30:59 message to a process gone 88 s: bot.go:3873 opens the run record before the prompt leaves and closes it only on SendPrompt's error or on a reported ending, so the record stood and became the "1 run(s) in flight" the drain counted at 16:32:36, 185 s after the death. The fix sends that branch the way the other two already go: clear the running mark and the draft mark, publish the ending, then removeLocked the dead session. Green after: the same two tests pass; the whole manager package is ok in 18.963s; `go test ./...` reports ok for all 11 packages with no FAIL (internal/ui/telegram 7.713s, internal/app 0.044s); `go vet ./...` printed nothing.
- [x] 2.2 The reader's next message reaches a fresh host instead of waiting for a control.
  Verify: a test or its live cousin feeds a reader message to a chat whose run record stands with no process behind
  it, and asserts a host is raised and an answer reaches the chat within the quiet window a draft already keeps. The
  pair this must not repeat is measured in the journal: his message at 16:30:59 and no line after it, his stop at
  16:32:36 - 1m37s of unanswered silence that no control of his could shorten.
  Measured 2026-11-16: Two tests, each proved to go red by mutation rather than by assertion alone. (1) internal/manager/dead_midrun_process_test.go - TestTheMessageAfterADeadMidRunProcessReachesTheRaisingDoor: after the exit is recorded, the next reader message is read as Reattach for that chat, and the reading asserts it reaches the raising door, which on a centre with no live-agent ports answers agent.ErrHarnessGone (internal/manager/no_live_agent.go) - the answer that lets the bridge tell its reader the conversation is not being worked on - instead of being handed a live session. Mutation: with only the session release removed from the running branch (anchor 393 chars read from manager.go, sha 27fc43bd0e399bb2 -> 3e52086b5368a139), the test failed at dead_midrun_process_test.go:73 with "the chat was handed a live session after its process died mid-run, and no host was raised for the next message", test exit 1, file restored to sha 27fc43bd0e399bb2. (2) internal/ui/telegram/dead_run_bridge_test.go - TestAChatWhosePromptReachesNoHostIsAnsweredWithItsRecordClosed: a reader message whose SendPrompt answers with "the conversation's process is gone" leaves no open record on the ledger (b.runs.HasOpenRun(chatRef(4243)) false) and the chat carries the refusal. Mutations, both against bot.go as it stands: dropping b.runs.CloseRun(chatRef(msg.Chat.ID)) turned it red at dead_run_bridge_test.go:54 - "the run record this message opened is left standing with no host behind it: this is the state that held the chat for 1 min 37 s on 2026-11-16" (sha 1e99bcb57014f5e6 -> 4e2cee254f6357aa, exit 1); dropping the Failure send turned it red at :66 - "the chat was left silent after its prompt reached no host: sent texts = [], want one carrying the reason the send gave" (sha 1e99bcb57014f5e6 -> 89e9ccdf96bcb55d, exit 1); bot.go restored to 1e99bcb57014f5e6 both times. The bound asked for is met structurally rather than by a timer: the raise is asked in the same call that takes the message (Reattach -> startLocked), and the bridge's answer goes out in the same handling pass as the update (bot.go:3876-3882), so no quiet window is spent - the draft pass that would otherwise keep a chat waiting runs every 30 s (batchFlushInterval, the "quiet=30s" line in the journal), and neither path waits for it. Suite after both tests: `go test ./...` rc=0 with no FAIL line printed, `gofmt -l internal` printed nothing, commit 663c754.
- [ ] 2.3 An emergency ask that finds a dead record acts in one pass, or says why it did not.
  Verify: a test asks the emergency reboot for a chat whose record stands with no process behind it, and asserts the
  handling pass ends with the record given up on and the process replacement asked, or with a line naming the reason
  neither happened, and that the journal carries one of those two either way. The failure it answers is measured:
  `/reboot` fetched at 16:31:16, logged as the only trace, and followed by no line at all.

## 3. The wake-up is spent by an ending that reached the chat

- [ ] 3.1 An armed ask's wake-up is spent by a delivered ending, not by the drive.
  Verify: a test states the two states separately - the drive picks the debt up and the woken run exits with an empty
  ending: the debt is owed again, the marker keeps the ask, and the next start of that conversation is offered the
  same wake-up; a woken run that ends with something delivered: the debt is spent and `spentMs` is written then and
  not before. It must fail first against the code as measured, where `74f158241a1ea1ac.wake.json` carries
  `spentMs` set at 16:29:31, in the second the woken process died with `run_end … text=""`.
- [ ] 3.2 A wake-up that is still owed says so, with its age and with the door the reader can use.
  Verify: a test or its live cousin asserts that while the debt is owed, the conversation carries one line naming the
  owed wake-up with the age of the wait, and one journal line carries the same fact with the unit name and the
  control named in words. The silence this answers is measured: 16:29:31 to 16:32:36 with nothing in the chat, and
  the reader's own report that the restart "did not even let him reach the service by hand".

## 4. A stop leaves instead of waiting to be killed

- [ ] 4.1 After the drain gives up on a run, the process is gone inside the bound it named.
  Verify: a test drives the give-up path (`drain: giving up … after 20.18s`, then `second signal, exiting without
  waiting for the drain`) and asserts the process reaches its exit with no held work keeping it alive, and that the
  give-up line prints the bound that leaving runs inside. The live reading after the fix must show no `State
  'stop-sigterm' timed out. Killing.` line for a stop of this shape. The same two journal lines on 2026-11-16 were
  followed by 3m01s of life and a SIGKILL of the main binary, which is what this row makes impossible.
- [ ] 4.2 The three bounds agree in size, smallest first.
  Verify: a reading of the live unit and of the process's own settings prints the exit bound the bridge names,
  `PIBOT_DRAIN_WINDOW_SECONDS` and `TimeoutStopSec`, and a test asserts the exit bound is the smallest of the three;
  `install.sh` writes the two it owns in that order. Measured on 2026-11-16: drain window 120s, `TimeoutStopSec`
  180s, and no bound of its own for the leaving - which is why the unit's timer was the only one that could fire.

## 5. The same tap, measured again

- [ ] 5.1 One accepted self-restart, timed end to end.
  Verify: after the fix, one journal reading of the window quotes the ask line, the settle line, the moment the host
  ended and the first line of the fresh process, and states the seconds between the reader's tap and that process;
  the same reading carries no SIGKILL line and no `stop-sigterm` timeout for that restart, and the woken run's
  `run_end` carries text rather than an empty ending. The row's note quotes the seconds measured, and the
  conversation's own line about the wake-up is quoted from the chat rather than described.
