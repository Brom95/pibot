# Changelog

Notable changes to pibot, newest first. This project adheres to semantic versioning
(`vMAJOR.MINOR.PATCH`): MAJOR when a change breaks the reader's machine or settings, MINOR when a
capability is added without breaking either, PATCH for a fix. A `v*` tag builds the release and
attaches the Linux and Windows artifacts to it (`.github/workflows/release.yml`).

## [1.1.0] - 2026-12-06

### Added

- **Agent harness selection.** The daemon now runs over a harness the reader chooses. A new runtime
  setting `harness` (environment variable `PIBOT_HARNESS`, `pi` — the default — or `omp`) names the
  agent harness the bridge starts, by its command name on `PATH`. An explicitly configured
  `piCliPath` / `PI_CLI_PATH` still outranks the selection, and a harness value the system does not
  know is not started: the daemon falls back to `pi` and the journal names the substitution. The
  Telegram settings menu offers a harness submenu listing only the harnesses this machine has, and
  the README settings table carries the new field with a note on what differs under `omp`: it keeps
  its state in its own `~/.omp` where pi keeps it in `~/.pi`, the model is configured on omp's side,
  and the agent extension this repository ships stands in the pi agent home. An env-gated live check
  reads the main statuses (`get_state`, `get_session_stats`) through the adapter's own client against
  the named harness CLI, so "the statuses read" is a measurement and not an assumption.

### Fixed

- **The installers name the extension they ship.** The root installer and the extension installer
  described what they install as the workbench and the ask door; what they ship is the bridge
  integration unit (`pibot-integration`), and the workbench stands in its own project with its own
  installer. Both now say so, and the README's install walk and Windows paragraph tell the plain
  install — unpack, settings file, run — instead of listing what is missing.

[1.1.0]: https://github.com/Brom95/pibot/releases/tag/v1.1.0
