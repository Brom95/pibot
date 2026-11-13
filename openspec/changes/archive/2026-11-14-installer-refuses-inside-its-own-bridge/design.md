# Design

## 1. The trigger is a fact the unit already exports, not a process walk

**Chosen:** `PIBOT_RESTART_PROJECT_DIR`. The unit exports it (install.sh writes the line), the daemon
inherits it, and every process the daemon starts inherits it from the daemon - including a pi session's tool
shell. So the guard's test is one string comparison against this script's own directory: the run that
carries the variable names the bridge that this installer would restart.
**Rejected:** walking `/proc` for an ancestor named `pibot`. It works on Linux and re-implements what the
unit already states, and it would miss a run started by a supervisor that renamed the process. It also says
nothing about *which* project's daemon, which is the fact that matters when a reader keeps more than one
checkout.
**Accepted cost:** a run started from outside the unit with the variable exported by hand is refused. That is
the correct reading: exporting the variable says "I am the bridge's shell" as far as this script can know, and
`--allow-restart` is the door out.

## 2. The guard sits before the token, the build and every write

A refusal that comes after `go build` or after the token prompt is a half-install, which is what the two
aborted runs of 2026-11-13 were. The guard therefore sits right after the drift answer (`--check`) and before
the drain-window computation, which is the first step that writes.

## 3. Two ways to be legitimate, and they are named in the refusal

`--check` and `--rehearse` never touch the live unit, so the guard lets them through - the rehearsal even
moves `HOME` and the XDG roots into its own scratch root before any path is computed. For every other run
there is `--allow-restart`, whose meaning is stated in `usage()`: the run is *meant* to restart the bridge,
which is what the reader gets when he runs the installer from a terminal himself.
The refusal itself carries the working step, named with its path: `tools/agent-environment/agent-env.sh
install --repo-dir <this repository>`, which installs the machine's rules, skills and packages, plus the two
installers it calls for the extensions and the skills. That is the step the aborted run was trying to reach.
