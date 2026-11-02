# Tasks — pibot-managed-pi-cli-path

## 1. Red test first (it reproduces what the live daemon actually hit)

- [x] 1.1 `TestARecordedPiCLIPathThatCannotBeRunIsReplacedWithTheDefault` (`internal/config`): the runtime
  file records a pi CLI path that does not exist. Without the guard it is accepted — measured before the
  guard was put back:
  `config_test.go:198: the daemon accepted a pi CLI path that cannot be run:
  "/tmp/TestARecordedPiCLIPathThatCannotBeRunIsReplacedWithTheDefault907871675/001/pi-cli-from-an-install-that-moved.js"`,
  `FAIL`. The live shape is the same: `pibot.json` records
  `…/nvm/versions/node/v24.22.0/…/dist/cli.js`, and reading that path returns `ENOENT`.
- [x] 1.2 `TestAPiCLIPathIsJudgedByWhatTheAdapterDoesWithIt` (`internal/config`): the rule table itself —
  bare name accepted, executable launcher accepted, `.js` bundle accepted without an executable bit,
  missing path refused, non-executable file refused, empty refused.

## 2. Implementation

- [x] 2.1 `defaultConfig`: `piCliPath` defaults to `/home/brom/.local/bin/pi` (the managed launcher), still
  overridable by `PI_CLI_PATH`, still falling back to `"pi"` when that is set to empty.
- [x] 2.2 `usablePiCLI`: judges a recorded value by how `piCommand` would run it (design Decision 3).
- [x] 2.3 `Load`: a recorded `piCliPath` that differs from the deployment default and cannot be run is
  replaced by that default, logged with both locations, and marked changed so the corrected value is
  persisted.
- [x] 2.4 `piCommand`, its `--mode rpc` composition, its `.js`/Node branch and its `"pi"` fallback:
  untouched (design Decision 4).

## 3. Verify and deploy

- [x] 3.1 Red observed first (1.1), then green with the guard restored: `go test ./internal/config/` →
  `ok github.com/brom/pibot/internal/config`.
- [x] 3.2 `gofmt -l internal/config/` clean; `go test ./...` green across the repository (exit 0).
- [x] 3.3 `./install.sh -n` ran (16:09): rebuilt, wrote the unit, restarted the daemon, getMe
  smoke-check passed; `systemctl --user is-active pibot.service` → `active`,
  `ExecMainStartTimestamp=Mon 2026-11-02 16:09:28 MSK`, main PID 1042275. Provenance of the running
  binary: `vcs.revision=7415e3d1abe35073b3668cee96b5bd66c00bb93d`, `vcs.modified=true` — the daemon
  carries this change together with the bridge work still uncommitted in the tree.
- [x] 3.4 The stale record repaired itself on that start, exactly as the design claims:
  `pibot: config records piCliPath "/home/brom/.nvm/versions/node/v24.22.0/…/dist/cli.js", which cannot be
  run as the pi CLI; the deployment default "/home/brom/.local/bin/pi" is used instead` (journal, 16:09:28),
  and `jq .piCliPath ~/.pi/agent/pibot.json` now reports `/home/brom/.local/bin/pi`.
