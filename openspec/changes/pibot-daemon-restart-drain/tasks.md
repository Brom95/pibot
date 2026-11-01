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
- [ ] 4.2 Live check: run the installer while a reply is being written and confirm
      the answer arrives and the daemon comes back on the new binary.
      Ran on 2026-11-01 at 08:35, with this run itself in flight: the daemon came back on the new
      binary (built 08:35:09, up at 08:39:29, `active`) — but the answer did not arrive. The drain
      waited the full `4m0s` and gave up (`drain timeout after 4m0s with 1 run(s) still in flight`),
      and what reached the chat was the cutover notice, not the answer. Kept open: the installer's
      restart is initiated from inside the run it is draining, which is the case this design cannot
      serve (see 5.6 and 6.1).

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
- [ ] 5.5 Live check of the drain end to end after the unit change: a restart while a run is in
      flight must deliver that run's answer, log `drain finished, the answer being written was
      delivered`, and never log a `stop-sigterm` timeout.
      No `stop-sigterm` timeout appeared, and the drain honoured the poll half exactly as designed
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

## 6. What this change leaves for the next one

- [ ] 6.1 Decide what a drain does with a run that cannot finish on its own. Waiting for an agent that
      is blocked inside the command that triggered the restart only spends the whole drain window and
      then cuts the same agent. The two candidate answers — asking the manager to end the run's turn so
      the answer it has already written is delivered, or delivering the partial answer deliberately
      instead of a bare cutover notice — are a design decision of their own, and neither belongs in
      this change.
