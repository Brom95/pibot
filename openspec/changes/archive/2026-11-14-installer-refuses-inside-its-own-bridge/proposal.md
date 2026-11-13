# Proposal

## Why

An agent that changes the machine's own files reaches for the repository's installer, and the installer
restarts the daemon unit - the process tree the agent itself lives in. Measured in the session of
2026-11-13: two runs of `./install.sh` from inside a session both ended in "Command aborted" with the
install half-done, and two more calls went to finding the safe step (`tools/agent-environment/agent-env.sh
install`) by grepping the installer for its systemd calls. The reader lost the rules update until the next
turn, and the agent had no way to know in advance that the call was a trap.

The unit already records the fact the guard needs: it exports `PIBOT_RESTART_PROJECT_DIR` (install.sh line
248), so every process the bridge starts - including the pi session's tool shell - carries the path of the
project that installed it.

## What Changes

- The installer refuses, before it asks for a token or builds anything, when it runs inside the bridge it
  would restart, and says which restart would stop the process asking for the install.
- The refusal names the step that installs the agent's files without any restart: the agent-environment
  step, the extensions installer and the skills installer, with their paths.
- `--allow-restart` takes the same run past the guard, for the case where restarting the bridge is exactly
  what the run is for.
- `--check` and `--rehearse` are unaffected: neither restarts the live unit today, and the guard does not
  fire for them.

## Capabilities

- `telegram-bridge`: the installer of the daemon service knows when it stands inside the service it restarts.

## Impact

- `install.sh`: one guard before the token step, one flag, one line in `usage()`.
- New test file `tools/daemon/installer.test.mjs`, the first test that runs the repository's own installer
  against a fake `systemctl` in a fixture HOME.
- No daemon code, no unit changes, no new standing surface.
