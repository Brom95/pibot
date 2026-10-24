# pibot agent rules

Standing rules for this project.

## After editing code — reinstall the daemon

The pibot bot runs as a systemd **user** daemon (`pibot.service`), and the
running binary is what answers Telegram. Every time you finish work that
changes the source (`go build .` output), you must reinstall the daemon so the
running process picks up the new binary:

```bash
./install.sh
```

`install.sh` rebuilds the binary, writes the unit, reloads systemd, and restarts
the service (then smoke-checks `getMe`). Only skip it if the change provably
touches nothing the running binary would execute.

- Verify it is live: `systemctl --user is-active pibot.service` (must be `active`).
- The daemon binary lives at `~/.local/bin/pibot` (installed by `install.sh`).
- A manually started `~/.local/bin/pibot` (PPID 1, not under systemd) is not
  supported — kill it and run through the daemon instead.
