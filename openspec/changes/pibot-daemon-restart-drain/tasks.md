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
