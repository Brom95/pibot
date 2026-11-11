# The bridge finds pi and node on PATH

## Why

The binary carries this machine's address in its defaults: the pi CLI default is `/home/brom/.local/bin/pi`,
the node fallback is `/home/brom/.nvm/versions/node/v24.22.0/bin/node`, and the working directory default is
`/media/brom/storage/Projects/personal`. A daemon built from this source therefore starts on this box and
nowhere else, and a pi update that moves the managed install only keeps working by way of a symlink the
deployment happens to have. The reader asked for the bridge to take pi from `PATH`.

Measured 2026-11-10, so this is a measurement and not a guess:

| fact | how it was measured |
|---|---|
| the service's PATH | `tr '\0' '\n' < /proc/$(systemctl --user show pibot.service -p ExecMainPID --value)/environ` → `PATH=/home/brom/.local/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin:/usr/games:/usr/local/games/snap/bin` |
| what a bare `pi` resolves to for the service | `/home/brom/.local/bin/pi` → symlink → `/home/brom/.pi/agent/bin/pi`, a launcher that reads `~/.pi/agent/install/current-version` and execs `releases/<version>/node_modules/.bin/pi` |
| which pi that launcher carries now | `cat ~/.pi/agent/install/current-version` → `1.5.1` |
| what the runtime file records now | `~/.pi/agent/pibot.json` → `"piCliPath": "/home/brom/.local/bin/pi"`, a value the product wrote for itself, not one the reader chose |

## What Changes

- The pi CLI default becomes the bare command name `pi`, resolved by the operating system at exec time —
  the path the reader's environment carries is what decides which pi the bridge runs.
- The node fallback path is dropped: a configured `.js` bundle is read by the `node` the environment names,
  and when the environment names none, the failure says so instead of trying one compiled address.
- The working-directory default comes from the home directory, not from a mounted volume path. Env
  `PI_WORKDIR` and the runtime file keep overriding both, exactly as they do today.
- The bridge names, in the journal, the executable it resolved `pi` to at startup, and names the `PATH` it
  searched when `PATH` carries no `pi`. Today an unresolvable CLI is only visible as a per-run failure.
- The runtime file on this machine has its recorded `piCliPath` rewritten to `pi` as a deployment step,
  so the change reaches the running daemon rather than only the next checkout.

No capability requirement is removed, and nothing an operator can configure stops working: `PI_CLI_PATH`,
`PI_ARGS` and `piCliPath` in the runtime file keep their meaning.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `telegram-bridge`: the deployment defaults for the external programs the bridge runs carry no machine
  identity, `pi` is resolved through the environment by default, and what the bridge resolved is named in
  the journal. The requirement that refuses an unusable recorded path is modified, because the default it
  falls back to is now a bare command name.

## Impact

- `internal/config/config.go` — the defaults and the recorded-path substitution.
- `internal/agent/pi/client.go` — the node fallback for a `.js` bundle; the resolved CLI is named once.
- `~/.pi/agent/pibot.json` on this machine — `piCliPath` rewritten to `pi` (deployment step, recorded).
- The unit file needs no change: `PATH` is already inherited from the user environment, and the launcher it
  resolves to is the one that follows the managed pi install.
