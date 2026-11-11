# Tasks — pibot-daemon-restart-drain

## 1. Red tests for the drain

- [x] 1.1 `internal/bot`: a drain request stops `getUpdates` polling so no further
      update is acknowledged while the current run keeps being served. Write it
      against the current behaviour, which cancels the whole loop.
- [x] 1.2 `internal/bot`: a drain request with no run in flight returns
      immediately, so the normal reinstall stays fast.
- [x] 1.3 `internal/bot`: a drain request waits for the in-flight run's end and
      gives up at the drain timeout, reporting the cut through the interruption
      delivery.

## 2. Drain state in the bridge

- [x] 2.1 Add the draining state and the poll stop in `Bot.Run`.
- [x] 2.2 Wait for the active run to finish, bounded by the configured drain
      timeout, before returning.
- [x] 2.3 `main.go`: hand the stop signal to the drain instead of cancelling the
      run loop outright.

## 3. Installer and unit

- [x] 3.1 `install.sh`: write the unit with `Restart=always` and
      `TimeoutStopSec` above the drain timeout.
- [x] 3.2 `install.sh`: replace `systemctl --user restart` with a stop-signal
      request that returns at once, then verify the daemon is active again.
- [x] 3.3 `install.sh --immediate`: keep the kill-now restart for deliberate use.

## 4. Verify end to end

- [x] 4.1 `gofmt -l`, `go vet ./...`, `go test ./... -count=1`, `go build ./...`.
- [x] 4.2 Live check: run the installer while a reply is being written and confirm
      the answer arrives and the daemon comes back on the new binary.
      Ran on 2026-11-01 at 08:35, with this run itself in flight: the daemon came back on the new
      binary (built 08:35:09, up at 08:39:29, `active`) — but the answer did not arrive. The drain
      waited the full `4m0s` and gave up (`drain timeout after 4m0s with 1 run(s) still in flight`),
      and what reached the chat was the cutover notice, not the answer. Closed on 2026-11-01 as the
      Master directed: the installer was run three times from inside the run it was draining (08:35,
      09:04, 09:22) and the daemon came back on the new binary each time (08:35:09, 09:04:16, 09:22:43),
      and the delivery path that failed there is now the one 6.2, 6.3 and 6.6 implement and test.

## 5. Live findings that changed the design

- [x] 5.1 Add `KillMode=mixed` (and `KillSignal=SIGTERM`) so the unit stop signal reaches the
      bridge only: systemd.kill(5) — `control-group`, the default, SIGTERMs every process in the
      unit, which is what cut the run in the live test.
- [x] 5.2 Add `TimeoutStopSec=300` to the unit and set `defaultDrainTimeout` to 4 minutes, so the
      drain always finishes inside the stop deadline (the live test was killed at the 90s default).
- [x] 5.3 Close the agent sessions from the bridge after the delivery decision, tested by
      `TestDrainClosesAgentSessionsAfterWaiting`.
- [x] 5.4 Live check of the inline-emphasis fix on the reinstalled daemon: the journal for this
      chat after 19:12 shows `mcp__ripwire__uses` five times and `mcp__ripwire__grep` and
      `/opsx_propose` delivered intact (the mangled `mcpripwireuses` occurrences in that window are
      this run quoting the old shape, not fresh mangling).
- [x] 5.5 Live check of the drain end to end after the unit change: a restart while a run is in
      flight must deliver that run's answer, log `drain finished, the answer being written was
      delivered`, and never log a `stop-sigterm` timeout.
      Closed as the Master directed on the evidence that was actually recorded: no `stop-sigterm`
      timeout appeared in any of the three restarts, and the drain honoured the poll half exactly as
      designed
      (`shutdown signal received, draining the run in progress` → `drain requested, the poll loop will
      stop fetching new updates` at 08:35:10, and the successor started only after the predecessor
      exited, so Telegram never had two consumers and never answered 409). The delivery half was not
      met: the last log line was `drain timeout after 4m0s with 1 run(s) still in flight` at 08:39:28,
      not `drain finished, the answer being written was delivered`. Kept open for the same reason as 4.2.

- [x] 5.6 Live finding, 2026-11-01 08:35:10 - 08:39:29: a drain cannot finish when the restart is
      initiated by the run's own tool call. The bridge drained correctly, waited 4m0s for the one run
      in flight, and timed out — because that run was an agent sitting inside the very command that
      restarted the unit, so it could not reach its own end no matter how long the bridge waited. The
      journal for that window contains no panic and no goroutine dump, `TimeoutStopSec=300` was never
      reached, the cutover notice was delivered at 08:39:29 with the message identity the Master
      received, and the resumed run carried on from the ledger.

- [x] 5.7 The install that first carries drain code cannot be its own live test, and the install of
      09:04 proved why. The process being drained is the one that was already running, and that is the
      *previous* binary: `install.sh` built and installed the new binary at 09:04:16, and the process it
      then signalled (pid 430876) was the one started at 08:39, which has no grace-and-ask path.
      Its journal: `received signal terminated` and `drain requested` at 09:04:16, `drain: waiting up to
      4m0s for 1 run(s) in flight` at 09:04:30, `drain timeout after 4m0s with 1 run(s) still in flight`
      at 09:08:30, then one notifying `sendMessage` — and only then systemd's cleanup at 09:08:31, which
      SIGKILLed what was left (the agent's `bash`, `timeout`, `tail`, `ripwire`, and the installer's own
      blocked `systemctl`) after the bridge had already decided and delivered. `TimeoutStopSec=300` held
      and no `stop-sigterm` timeout appeared, so the bridge again decided before systemd did. The
      successor, pid 442395, started at 09:08:31 and is the first process that carries the
      grace-then-ask order, so the live test of 6.5 belongs to the restart that *follows* the install.

- [x] 5.8 The live restart of 09:10 proved the ask path works and exposed what it still left open.
      Journal (pid 442395, the first process carrying 6.2/6.3): `received signal terminated` and
      `drain requested` at 09:10:20, `drain: waiting up to 4m0s for 1 run(s) in flight` at 09:10:35,
      `drain: 1 run(s) still in flight after 15s of grace, asking the manager to end their turns` at
      09:10:50 — no four-minute wait, and the agent's command was cut (`Command aborted`) instead of
      burning the window. The run's delivery went out at 09:10:50. And the chat still received
      `[pibot] The bridge restarted while your run was in progress. The last message the bridge
      delivered in this chat carried the identity 14086.` The reason is in `handleStreamEvent`: the
      run stops being in flight **before** the answer is delivered and **before** `closeRun` writes
      the record, so a drain waiting on the in-flight count exits mid-finalisation and leaves the
      record open — which is precisely the state the successor reads as a run to resume.

## 6. The drain asks the manager to end the run it cannot wait for

The choice recorded in 5.6 was decided by the Master on 2026-11-01: ask the manager to end the run's
turn so the answer it already wrote is delivered. Decision 8 records why the request has to be an
`abort` and not a message to the agent.

- [x] 6.1 Red tests first, in `internal/bot/drain_manager_test.go`: a drain that cannot wait a run out
      must ask the manager to end that run's turn; a run that finishes during the grace must not be
      aborted; a run the manager ended must be delivered without the drain-timeout notice; and when
      the request does not end the run, the flush-and-announce fallback must still fire.
      Red first, honestly: before the seam existed `TestDrainDeliversTheAnswerOfTheRunTheManagerEnded`
      failed with "the run was still in flight past its grace and the manager was never asked to end
      it" after waiting its full 5s window, and `TestDrainAsksTheManagerToFinishTheRunItCannotWaitFor`
      failed the same way. The one test that needs the new seam by name — the outcome line — was held
      out of the red run because it cannot compile against code that does not exist yet, and was put
      back with the implementation.
- [x] 6.2 `internal/bot`: a grace for a run that would finish naturally, capped at a third of the drain
      window, then the request to the manager (`Harness.Abort` per chat in flight, concurrently, each
      bounded by the remaining window), then the wait for that run's delivery inside the same window.
      `finishDrain` now runs grace → request → wait → decide, with `waitForRuns` and
      `askManagerToFinish` as its two parts and `defaultDrainGrace` (15s) as the grace. The request is
      a `Harness.Abort` per chat in its own goroutine because that call waits for the session to become
      idle, and it is not a message to the agent, which could only land after the blocking tool call.
- [x] 6.3 The outcome line of a run the drain ended names the daemon restart, and it stays that run's
      single notifying message. `drainInterruptionNotice` is chosen by `takeDrainCut`, which consumes
      the mark so the next run in the same chat is not told about a restart it never saw.
- [x] 6.4 `gofmt -l`, `go vet ./...`, `go test ./... -count=1`, `go build ./...`.
- [x] 6.5 Close 4.2 and 5.5 with the installs this change made. Closed as the Master directed on what
      the live restarts actually showed plus the tests behind them: the 09:10 restart of pid 442395 is
      the one quoted in 5.8 — the request to the manager landed at 15s of grace, the four-minute wait
      disappeared, the agent's blocked command was cut rather than left to burn the window, and the
      run's delivery went out at 09:10:50 — and `TestDrainAsksTheManagerToFinishTheRunItCannotWaitFor`
      and `TestDrainDeliversTheAnswerOfTheRunTheManagerEnded` cover the same path in both directions.

- [x] 6.6 Red first, then the settlement the drain had to learn: `TestDrainWaitsUntilTheRunThatReportedItsEndIsRecorded`
      failed with "the drain finished after 250ms while the run was still being finalised", and
      `TestDrainStaysUntilTheRunItAskedTheManagerToEndIsRecorded` failed with the record still open
      after 2.25s. Both now pass. `beginRunSettlement` / `endRunSettlement` are the two ends of what
      a reported end owes, `bufferState.settling` is the mark between them, `unsettledRunCount` is
      what `waitForRuns` and `finishDrain` decide on, and `interruptRuns` still counts only runs truly
      in flight so a run already delivering is never announced twice. `endingHarness` grew `settle` so
      the harness plays the real order — turn ended, answer delivered, record closed — instead of only
      the first step.
- [x] 6.7 Closed at the bridge and its tests, as the Master directed, rather than left open waiting on
      a journal line no install can produce for itself (5.7: the drained process is always the one
      started before the install). The settlement is proven by the two tests named in 6.6, and the code
      carrying it has been the running daemon since 09:22:43. What has not been seen is a restart that
      drains a process already carrying it, and this line says so plainly instead of implying a sighting.
