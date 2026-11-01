# Proposal: the runtime configuration file has one authority

## Why

`config.Save(c *Config)` writes `ConfigFile()` — the deployment's own runtime file
(`~/.pi/agent/pibot.json`) — no matter where that `Config` came from, and `config.Load()` calls
`Save` on every start. Any code that builds a `Config` by hand and lets the bridge save it rewrites
the Master's live daemon configuration. That happened twice on 2026-11-01, both times from tests
that dispatched a chat update through a hand-built config (`registerAllowedUserFrom` →
`config.Save`, `internal/bot/bot.go:2336`):

- 07:08:41 — a restart test wrote `workingDir`/`stateFile` pointing into its own `t.TempDir()`. The
  next daemon start (07:09:40) booted onto it: the journal status line read
  `Working dir: /tmp/TestAPromptThatNeverBecameARunIsStillASettlePointForARestart121162501/001`, and
  at 07:21:47 the ledger could not write `…/pibot-runs.json.tmp: no such file or directory`. The
  `/start` menu and the resumed sessions broke with it.
- 08:02 — while `telegram-service-restart-command` was being verified, a new bridge test poisoned
  the same file the same way (`workingDir: /tmp/TestAProjectWithNoUsableRebuildDirectory…`). It had
  to be restored by hand again.

The hazard is not hypothetical and it is not rare: every bridge test that handles an update writes
the Master's daemon configuration, and the next restart runs the daemon on whatever the last test
left there.

## What changes

- A `Config` remembers the file it was loaded from. `Save` writes **that** file, and no other.
- A `Config` that was not loaded from a file cannot be saved at all: `Save` refuses with a reason,
  the bridge logs it, and nothing is written anywhere. Tests built over hand-made configs stop
  being able to reach the deployment file.
- `Load` rewrites the runtime file only when it actually changed something (a credential or the
  allowed user reconciled from the authoritative source, a default filled in). Loading a file that
  needs nothing leaves it byte-for-byte alone, so loading cannot turn a stale file into a wrong one.
- A path recorded in the runtime file that no longer exists is not trusted: the deployment default
  is used for it and the choice is logged, so a poisoned or stale file cannot make the ledger and
  the state file unwritable.

## Impact

- `internal/config` (`Load`, `Save`, `defaultConfig`), `internal/bot` (`registerAllowedUserFrom` and
  its error handling).
- No new surface for the agent, no change to what the chat sees, credentials stay in
  `~/.pi/agent/telegram.json` as they are today — this change deliberately does not move secrets.
- The restart command (`telegram-service-restart-command`) stays blocked from the deployment
  directory problem this caused: the rebuild target is recorded by the installer, not guessed.
