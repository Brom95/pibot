# Proposal: the daemon runs the pi CLI the deployment actually manages

## Why

`internal/config/config.go` defaulted `piCliPath` to a copy of pi's distribution under one Node version:

    /home/brom/.nvm/versions/node/v24.22.0/lib/node_modules/@earendil-works/pi-coding-agent/dist/cli.js

That file no longer exists — reading it on 2026-11-02 returns `ENOENT`. What pi on this machine is now is
the managed install under `~/.pi/agent/install`, reached through the launcher `~/.pi/agent/bin/pi`, which
`~/.local/bin/pi` symlinks to (`lrwxrwxrwx 1 brom brom 22 … -> ../../.pi/agent/bin/pi`).

The stale path is not only a wrong default: `~/.pi/agent/pibot.json` records it as the live `piCliPath`,
and `config.Load()` falls back to a default only when the recorded value is empty. The running daemon was
therefore aiming at a binary that is not there, and the failure surfaces at agent spawn time rather than
as a usable reason.

This is the shape `pibot-config-file-authority` already guards against for directories: a runtime file
records a promise about the past, the thing it promised moved, and the record outlives the move.

## What changes

- `defaultConfig` defaults `piCliPath` to `/home/brom/.local/bin/pi` — the managed launcher. It reads
  `~/.pi/agent/install/current-version` (measured: `1.5.0`), exports `PI_MANAGED_INSTALL_ROOT`, puts the
  managed Node on `PATH`, and `exec`s the release binary with its arguments, so `--mode rpc` reaches pi
  unchanged (`docs/rpc.md`: `pi --mode rpc --no-session`). Updating pi moves the daemon with it instead of
  leaving it aimed at a path the update deleted.
- `Load` distrusts a recorded `piCliPath` that cannot be run, the way it already distrusts an unusable
  `workingDir` or `stateFile`: the deployment default is used and the substitution is logged. The live
  `pibot.json` repairs itself on the next daemon start rather than being edited by hand.
- A new `usablePiCLI` says what "can be run" means for this adapter: a bare command name is the OS's to
  resolve, a `.js` path is read by node and only has to exist, anything else is exec'd directly and has to
  carry its own executable bit.

## Impact

- `internal/config` only (`defaultConfig`, `Load`, one helper). `internal/agent/pi` is untouched:
  `piCommand` already prepends `--mode rpc` and already execs a non-`.js` path directly.
- `piCliPath` stays configurable through `PI_CLI_PATH` and `pibot.json`; the RPC protocol, the model choice
  and what the chat sees do not change.
- One daemon restart on the new binary is what replaces the stale recorded value and persists it.
