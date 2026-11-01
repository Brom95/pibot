# Tasks — pibot-config-file-authority

## 1. Red tests first (each one reproduces the incident)

- [x] 1.1 `TestASavedConfigNeverWritesAFileItWasNotLoadedFrom` (`internal/config`): the runtime file is
  seeded and `PI_CONFIG_FILE` points at it; a hand-built `Config` is saved. Today it overwrites the
  seeded file; it must instead refuse with a reason and leave the file byte-identical.
- [x] 1.2 `TestLoadDoesNotRewriteAConfigurationItChangedNothing` (`internal/config`): a complete
  runtime file is loaded and its bytes are compared before and after. Today `Load` always saves.
- [x] 1.3 `TestAChatUpdateCannotRewriteTheRuntimeConfiguration` (`internal/bot`): the runtime file is
  seeded with deployment-shaped values, the bridge is built over a hand-made `Config` with no allowed
  user, and one private text update is handled — the path `registerAllowedUserFrom` takes
  (`internal/bot/bot.go:2336`). This is the exact shape of both poisonings (07:08:41 and 08:02 on
  2026-11-01). The file must be unchanged and the refusal logged.
- [x] 1.4 `TestARecordedPathThatDoesNotExistIsNotUsed` (`internal/config`): the runtime file records a
  working directory and a state file inside a directory that has been deleted. Today they are
  trusted, which is what made the ledger unwritable (`…/pibot-runs.json.tmp: no such file or
  directory`). The defaults must be used instead, with the substitution logged.
- [x] 1.5 `TestAUsableRecordedPathIsRespected` (`internal/config`): a recorded path that exists and is
  writable is used as recorded — the fallback is for unusable paths, not a preference.

## 2. Implementation

- [x] 2.1 `Config` remembers the file it was loaded from (unexported, so it never enters the JSON), and
  `Load` sets it.
- [x] 2.2 `Save` writes that file, and refuses with a named reason when the configuration has none. No
  call site picks the destination.
- [x] 2.3 `Load` writes only when reconciliation or a default actually changed a value; the credential
  reconciliation from `~/.pi/agent/telegram.json` itself is untouched.
- [x] 2.4 `Load` distrusts a recorded working directory / state file whose directory does not exist,
  substitutes the deployment default, and logs the substitution.
- [x] 2.5 `registerAllowedUserFrom` keeps its behavior when the configuration has a file, and reports
  the refusal through the journal when it does not. No caller is allowed to treat that refusal as a
  reason to retry or to pick another destination.

## 3. Verify

- [x] 3.1 `gofmt -l` clean, `go vet ./...` silent, `go test ./... -count=1` green,
  `go test -race ./internal/config` clean.
- [x] 2.6 The existing `TestLoadPersistsTelegramProjectRoot` still passes for the reason it was written
  for: a value that was filled in is a value that changed, and a changed value is written.
- [x] 3.2 The runtime file's bytes are recorded before and after a full `go test ./... -count=1` run:
  nothing a test does may change them. This is the check the incident proves was missing.
- [ ] 3.3 `./install.sh` reinstalls the daemon, and the journal for the start after it shows the working
  directory, state file and ledger of the deployment — not anything a test left behind.
- [ ] 3.4 Live check owed to the Master: after this change is applied, running the bridge tests and then
  restarting the service must produce a daemon that reports the same paths it reported before the tests
  ran.
