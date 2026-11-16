# Tasks

## 1. The fact on the record

- [ ] 1.1 The sequence of the failed restart is recorded where the next session can re-read it.
  Verify: `design.md` carries the seven stamps measured from the journal on 2026-11-16 - ask accepted 16:29:07,
  settle ask 16:29:28, wake-up marked spent 16:29:31, the reader's stop 16:32:36, the drain given up 16:32:56, the
  `stop-sigterm` timeout and SIGKILL 16:35:57, the fresh process 16:35:58 - with the derived waits (3m05s of nothing
  before the reader acted, 3m01s from his stop to the kill, 6m50s from his tap to the fresh process) and the journal
  readings that produced them, named by their windows and patterns. No number is carried that the journal reading
  does not show.

## 2. The wake-up is spent by the process that receives it

- [ ] 2.1 An armed ask whose run settles does not consume its own wake-up.
  Verify: a test states the two states separately - at the settle of the run that carried the ask the obligation is
  owed, no wake-up line is said and no wake marker is written; when a fresh session of that conversation starts, the
  wake-up line is said, the prompt is built from the ask, and only then is the obligation spent. It must fail first
  against the code as measured: `74f158241a1ea1ac.wake.json` written at 16:29:31 with `spentMs` set 24 seconds after
  the ask, while the next process of that conversation did not exist until 16:35:58.
- [ ] 2.2 The wait is visible while it lasts.
  Verify: a test or its live cousin asserts that while the obligation is owed, the conversation carries one line
  naming the owed wake-up with the age of the wait, and the journal carries the same fact with the unit name and the
  control a reader can use. The measured pair this rests on is 16:29:31 to 16:35:57: seven minutes in which the
  conversation said nothing and the reader had no name for the thing to stop.

## 3. A stop leaves instead of waiting to be killed

- [ ] 3.1 After the drain gives up on a run, the process is gone inside the bound it named.
  Verify: a test drives the give-up path (`drain: giving up on chat … after 20.18s` then `second signal, exiting
  without waiting for the drain`) and asserts the exit is reached with no held work keeping the process alive; the
  live reading after the fix shows no `State 'stop-sigterm' timed out. Killing.` line for a stop of this shape. The
  same two journal lines on 2026-11-16 were followed by three more minutes of life and a SIGKILL, which is what this
  row makes impossible.
- [ ] 3.2 The three bounds agree in size, smallest first.
  Verify: a reading of the live unit and of the process's own settings prints `PIBOT_DRAIN_WINDOW_SECONDS`,
  `TimeoutStopSec` and the exit bound the bridge names after giving up on a run, and the test asserts the exit bound
  is the smallest of the three. Measured on 2026-11-16: the drain window 120s, the unit's stop timeout 180s, and the
  exit bound after the give-up unstated - which is why the unit's timer was the only one that could fire.

## 4. The same tap, measured again

- [ ] 4.1 One accepted self-restart, timed end to end.
  Verify: after the fix, one journal reading of the window quotes the ask line, the settle line, the moment the host
  ended and the first run line of the fresh process, and states the seconds between the reader's tap and that run;
  the same reading carries no SIGKILL line and no `stop-sigterm` timeout for that restart. The row's note quotes the
  seconds measured, and the conversation's own line about the wake-up is quoted from the chat rather than described.
