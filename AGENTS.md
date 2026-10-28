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

## Bugfix workflow

When a bug is found: write a test that reproduces it first (red), then fix the
code (green). Never fix without the regression test.

## Code editing

Prefer ripwire (`mcp__ripwire__replace_symbol_body`, `insert_before_symbol`,
`insert_after_symbol`, plus read/search verbs) for code edits and
investigation whenever possible; fall back to standard tools only when ripwire
cannot handle the edit.

## OpenSpec workflow

Any change to this project — code, specs, or docs — must go through the full
OpenSpec pipeline (propose, apply, archive) before implementation:

1. `openspec propose` — create the change (proposal, spec delta, design, tasks).
2. `openspec apply` — implement the tasks from the change.
3. `openspec archive` — archive the finished change and sync the specs.

No code or docs edits outside an active change in `openspec/changes/` are
allowed; start new work with the propose step (`/opsx-propose`).
