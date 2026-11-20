# Design

## Decisions

1. **Measure the raise before touching it.** `internal/agent/pi/raise_read_timings_test.go` (env-gated:
   `PIBOT_RAISE_PROBE=1`) raises the real harness and probes it with the bridge own read at 0, 2, 4, 8, 16 and 32
   seconds. It answered at +441 ms in a bare directory, +624 ms over a 33,928,520-byte session record and +837 ms
   over this repository. The 15 s probe bound and the 45 s drive bound were therefore never the cause, and the
   work that followed is not a longer wait.
2. **A probe keeps what it saw.** `answersAStateRead` returns a `stateReadAttempt` (asked, took, outcome) beside its
   verdict, `raiseReady` keeps both attempts, and `errNoUsableRead` spells them. The reason is carried as data, so
   every consumer - the log line, the report, the chat - can quote it instead of re-narrating a bool.
3. **A failure the chat never hears is not a failure the reader can act on.** The blocked wake-up is its own report
   kind with the reason in `Detail` and the control in `Control`. The centre names values (it reads the unit and the
   control from what the installer recorded); the Telegram interface writes the sentence. The guard against the
   centre spelling a command (`TestNoRunIsOfferedTheRestartPath`) is untouched.
4. **Two answers to one order get two sentences.** `handoffSuccessorKind` compares the successor record with the
   record that carried the order, and the centre emits `ReportSessionHandoffContinued` or `ReportSessionHandoffOpened
   ` accordingly, each naming the record. The claim «в новой сессии» is kept only for the case it describes.
5. **The root cause was the capture, not the wording.** `captureSession` returned early when the centre holds no
   `Session` for a chat - which is exactly the state of a host replaced by a hand-off `Revive`, the exit notice having
   removed the session before the new process stood. It now asks the agent side which record the process works in
   even then, so the binding follows the process that stands rather than the one that left.
6. **The fix keeps the promise rather than rewording it.** The ordered hand-off exists to separate the run that
   changed code from the run that checks it; that separation is impossible on one transcript, so the mechanism was
   corrected to deliver the new record it promises, and the reader is told which identity actually happened in case
   the harness ever hands back the old one.
7. **Everything here is daemon-side.** The readiness probe, the blocked-wake report and the successor binding live
   in the bridge binary: they are live only when a rebuilt artifact is restarted (`install.sh --allow-restart`).