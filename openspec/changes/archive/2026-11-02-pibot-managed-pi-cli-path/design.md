# Design — pibot-managed-pi-cli-path

## Decision 1: the launcher, not a copy of pi's dist

`~/.local/bin/pi` is a `sh` launcher: it resolves its own symlink chain, reads
`~/.pi/agent/install/current-version`, runs `install/releases/<version>/node_modules/.bin/pi`, exports
`PI_MANAGED_INSTALL_ROOT`, and prepends the managed Node (`~/.local/share/pi-node/current/bin`) to `PATH`
for pi's shebang and for child processes. Measured 2026-11-02: `current-version` is `1.5.0`, and the
launcher is a symlink to `~/.pi/agent/bin/pi`.

Pointing at `install/releases/1.5.0/…/dist/cli.js` instead would hardcode a version the next `pi update`
removes — the exact failure this change exists to end.

`piCommand` already prepends `--mode rpc` and passes the caller's arguments through; a path that does not
end in `.js` is exec'd directly, so the launcher needs no adapter change and no Node fallback. RPC mode is
what this pi speaks (`docs/rpc.md`, "Start RPC mode").

## Decision 2: only a recorded value other than the default is judged

`Load` applies the guard as `c.PiCLIPath != defaults.PiCLIPath && !usablePiCLI(c.PiCLIPath)`.

A file that omits `piCliPath` already holds the deployment default after unmarshal, so re-checking it would
log a substitution that changed nothing and mark the configuration dirty for a write it does not need — the
discipline `pibot-config-file-authority` exists to impose. And an explicit `PI_CLI_PATH` is a deployment's
own claim: the guard is for a stale record, not for second-guessing an operator.

## Decision 3: usable is defined by what the adapter does with the value

| Recorded value | How it is run | Rule |
|---|---|---|
| `pi` (no separator) | resolved by the OS at exec time | never refused here: this function cannot see that PATH |
| `…/cli.js` | handed to node, which reads it | must exist as a regular file; no executable bit needed |
| `…/bin/pi` | exec'd directly | must exist as a regular file and carry `0o111` |
| empty | nothing | refused |

Keeping bare names out of the judgement is also what keeps the existing tests honest: three of them seed
`"piCliPath":"pi"` (`internal/config/config_test.go`) and one asserts the runtime file is left
byte-for-byte alone.

## Decision 4: what was deliberately not touched

- `piCommand`'s `cliPath == ""` fallback to `"pi"` stays: it is a last resort for a caller that bypasses
  `config`, and hardcoding a machine path inside the adapter would move deployment knowledge to the wrong
  layer.
- The Node fallback in the `.js` branch stays for the `.js`-bundle deployments it was written for.

## Limits

- `usablePiCLI` is a stat, not a proof that the program runs: a launcher with its bit set that fails for
  another reason (missing `current-version`, bad shebang) passes the guard and still fails at spawn. The
  bridge's agent-death reporting is what covers that class.
- The guard judges a recorded value once per load; a path that dies mid-run is revisited only at the next
  start.
- `pibot.json` is repaired by `Load`, not by this change directly: it takes one restart on the new binary.
