#!/usr/bin/env bash
# pibot installer
#
# 1. Dynamically asks for the Telegram bot token (or keeps / updates the saved one).
# 2. Installs / updates the pibot bot as a systemd user daemon.
# 3. Installs the agent extension this repository ships for pi processes (the bridge integration:
#    the reader-question door, the journal reader, the one host restart). The workbench is a separate
#    project (pi-workbench) with its own installer.
#    Activation needs a new pi process: a pi that is already running keeps the tools it started with,
#    so the files land now and take effect when the next pi process begins - a new console pi, or this
#    daemon after the restart below. --no-agent-extensions skips the step; --extension=NAME installs
#    one named extension alone.
# 4. Installs the parts of the agent environment this repository declares but keeps outside itself - the
#    machine-wide routing table between the shell and the tools - through one code path in
#    tools/agent-environment/. `install.sh --check` runs that same code read-only and exits non-zero when a
#    declared part differs or belongs to somebody else, which is how a one-off edit on one machine stops
#    looking like the way things are.

set -euo pipefail

log() { printf '\n==> %s\n' "$*"; }
fail() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }

usage() {
  cat <<'EOF'
Usage: install.sh [-n] [-h]

  -n, --non-interactive  Do not ask for the token interactively. The token is taken
                         from the TELEGRAM_BOT_TOKEN environment variable or from
                         the saved config; otherwise this is an error.
      --no-agent-extensions  Do not install the agent extension (the bridge integration),
                             its machine rules and its skills.
      --extension=NAME       Install only the named extension, comma-separated
                             (known: pibot-integration).
      --allow-restart        Allow restarting the live bridge service. An installation started from
                             inside an agent session refuses by default: restarting the service would
                             stop the process that asked for this installation. A reader at a terminal
                             does not need this flag.
      --check                Only report the state of the declared agent environment
                             (installed / differs / missing / unowned) and exit; write nothing.
      --rehearse             Deployment rehearsal: build the binary, write the unit, the extensions
                             and the rules into the calling directories (HOME, PI_CONFIG_DIR, PI_BIN_DIR,
                             XDG_CONFIG_HOME), but touch nothing of the live machine's systemd and do not check
                             the bot token over the network. That is how a second machine or a container without
                             systemd and without a token checks that the environment comes from the repository.
  -h, --help             Show this help and exit.
EOF
}

SKIP_AGENT_EXTENSIONS=0
# Both flags are read under `set -u` before the loop that would set them, so a run that passes neither -
# a bare `./install.sh`, or `./install.sh --rehearse` - died on the line that asks whether a check was asked
# for. The rehearsal of the second machine found this; the check path never did, because passing `--check`
# is the only way these two variables ever got a value.
CHECK_ONLY=0
NON_INTERACTIVE=0
REHEARSE=0
ALLOW_RESTART=0
AGENT_EXTENSIONS_ONLY=""

for arg in "$@"; do
  case "${arg}" in
    -n|--non-interactive) NON_INTERACTIVE=1 ;;
    --no-agent-extensions) SKIP_AGENT_EXTENSIONS=1 ;;
    --check) CHECK_ONLY=1 ;;
    --rehearse) REHEARSE=1; NON_INTERACTIVE=1 ;;
    --extension=*) AGENT_EXTENSIONS_ONLY="${arg#--extension=}" ;;
    --allow-restart) ALLOW_RESTART=1 ;;
    -h|--help) usage; exit 0 ;;
    *) fail "Unknown argument: ${arg}" ;;
  esac
done

# A rehearsal that writes into the HOME it was run from is not a rehearsal of a second machine: it is an
# unannounced deploy into the first one. Measured the morning of 2026-11-12 - `install.sh --rehearse`, run
# without thinking about it, built the binary, rewrote the live unit at ~/.config/systemd/user/pibot.service,
# and re-copied every extension into the live ~/.pi/agent/extensions, then printed "OK: pibot rehearsed into
# /home/brom/.pi/agent" over the top of what it had done. It asked nothing of systemd, which is the only reason
# the reader was still talking to a daemon whose files had just been replaced under it.
#
# So the rehearsal asks for the scratch root it means to rehearse into, and then owns it: HOME and the XDG
# directories move inside it before a single path below is computed, and everything derived - the binary, the
# unit, the agent directory, the extensions - follows them. The
# variables a caller could have exported that name a place on the real machine are dropped for the same reason,
# including Go's caches: a rehearsal of a clean machine that borrows this one's module cache is a clean machine
# with a hidden appendage, and the gopls it builds would be a rehearsal of a build already done.
if [[ "${REHEARSE}" == "1" ]]; then
  if [[ -z "${PIBOT_REHEARSE_HOME:-}" ]]; then
    fail "--rehearse refuses to run without PIBOT_REHEARSE_HOME=<directory>: otherwise it writes the binary, the unit and the agent files into this machine, which is an installation and not a rehearsal. Run it as: PIBOT_REHEARSE_HOME=\$(mktemp -d) ./install.sh --rehearse"
  fi
  mkdir -p "${PIBOT_REHEARSE_HOME}"
  export HOME="${PIBOT_REHEARSE_HOME}"
  export XDG_CONFIG_HOME="${HOME}/.config" XDG_CACHE_HOME="${HOME}/.cache" XDG_DATA_HOME="${HOME}/.local/share" XDG_STATE_HOME="${HOME}/.local/state"
  unset PI_CODING_AGENT_DIR PI_BIN_DIR PILENS_CONFIG_PATH PI_LENS_HOME GOPATH GOCACHE GOMODCACHE GOBIN GOFLAGS
  printf '\n==> Deployment rehearsal in %s: HOME, the XDG directories and the Go caches are moved there too.\n' "${HOME}"
  printf '    The live machine is untouched: the unit, the binary and the extensions are written inside this root.\n\n'
fi

SERVICE_NAME="pibot"
SERVICE_DESCRIPTION="pi Telegram bot bridge"
# The directory this installer was run from. It is recorded in the unit below because it is the
# only directory a rebuild can happen in, and this installer is the only component that knows it.
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CONFIG_DIR="${PI_CONFIG_DIR:-$HOME/.pi/agent}"
CONFIG_FILE="${CONFIG_DIR}/pibot.json"
UNIT_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"
UNIT_FILE="${UNIT_DIR}/${SERVICE_NAME}.service"
BIN_DIR="${PI_BIN_DIR:-$HOME/.local/bin}"
BIN="${BIN_DIR}/${SERVICE_NAME}"

# The drift answer compares the machine with the repository and touches nothing, so it is asked before the
# token, the build and the restart: a run that only wants to know whether this machine is the machine this
# repository expects gets its answer, and its exit code, without an install happening around it.
if [[ "${CHECK_ONLY}" == "1" ]]; then
  rc=0
  bash "${SCRIPT_DIR}/tools/agent-environment/agent-env.sh" check --repo-dir "${SCRIPT_DIR}" || rc=$?
  # The files this repository ships are declared here too, and a check that reads only the agent environment can
  # say "everything declared is installed" while the tool of a table row is not on the machine at all.
  bash "${SCRIPT_DIR}/tools/agent-extensions/install.sh" --check || rc=$?
  exit "${rc}"
fi

# A run of this installer started by a session of the very bridge it restarts is a trap, and it was sprung
# twice on 2026-11-13: `systemctl --user restart` stops the unit, and this script runs in that unit's process
# tree, so both installs died half-done and the tool call that started each was reported as aborted. The unit
# exports PIBOT_RESTART_PROJECT_DIR (the Environment= line written below), the daemon inherits it, and every
# process the daemon starts inherits it with it - so one string tells whose shell this is. `--check` and
# `--rehearse` touch no live service and pass; a run that means the restart says so with `--allow-restart`.
if [[ "${REHEARSE}" != "1" && "${ALLOW_RESTART}" != "1" && -n "${PIBOT_RESTART_PROJECT_DIR:-}" ]]; then
  printf 'ERROR: this installer runs under the bridge it would restart (PIBOT_RESTART_PROJECT_DIR=%s): systemctl --user restart %s.service would stop the process that asked for this installation, and the installation would break off in the middle.\n' "${PIBOT_RESTART_PROJECT_DIR}" "${SERVICE_NAME}" >&2
  printf '  Without restarting the bridge, the agent files are installed: bash "%s/tools/agent-environment/agent-env.sh" install --repo-dir "%s" - it is also what carries the extensions (%s/tools/agent-extensions/install.sh).\n' "${SCRIPT_DIR}" "${SCRIPT_DIR}" "${SCRIPT_DIR}" >&2
  printf '  Restarting the bridge is a word the reader gives himself: he runs this script from a terminal, or passes --allow-restart when the installation is meant to restart the service.\n' >&2
  exit 1
fi

# The drain window the daemon is given, and the stop deadline the unit must give it.
#
# The bridge drains a restart instead of being cancelled: it stops fetching updates and spends up to
# PIBOT_DRAIN_WINDOW_SECONDS on the answer that is being written (internal/manager/drain.go). With
# KillMode=mixed systemd sends SIGTERM to the main process only and SIGKILLs every remaining process of
# the unit's control group once the stop job's deadline is spent (systemd.kill(5); TimeoutStopSec= in
# systemd.unit(5)), and a restart waits for the stop job to finish before the new instance starts. A
# deadline shorter than the window therefore cuts the drain off mid-wait: the agent's children are
# SIGKILLed before the bridge ever closed them, and the chat never gets the line saying its answer was
# cut short.
#
# Measured live on 2026-11-02: a drain that spent its whole 4m0s window held the stop job 264 s
# (SIGTERM 07:40:31, the bridge gone and the leftover ripwire SIGKILLed at 07:44:55) against a deadline
# of 300 s - 36 s of slack, and only because the two numbers happened to agree. Both come from here
# now: the window is exported into the unit this installer writes, the deadline is that window plus the
# margin, and a test in internal/app reads this file and refuses a unit whose deadline does not outlast
# the window it exports.
#
# Re-tuned on 2026-11-07 by `emergency-stop-for-runs` row 12.5, once a run that will not end stopped
# being a reason to stand still: the centre gives up on it grace + cut + delivery after the ask - 15 s +
# 30 s + 30 s = 75 s on the centre's own defaults - and everything after that point is an answer whose
# delivery is already in the water. Two minutes carries that with 45 s to spare; the extra two minutes
# the window used to have bought nothing but a slower return for the reader who asked for the restart.
# A guard in internal/app refuses an exported window that cannot hold the give-up point plus a delivery.
DRAIN_WINDOW_SECONDS=120
DRAIN_STOP_MARGIN_SECONDS=60
DRAIN_STOP_TIMEOUT_SEC=$((DRAIN_WINDOW_SECONDS + DRAIN_STOP_MARGIN_SECONDS))

# The bounds of a leaving, stated where they are set (row 4.2 of restart-ends-the-host-and-stop-ends-the-bridge).
# Measured 2026-11-16 at 18:58:24: the drain had already reported forcing five streams closed, and the process
# stood on until the unit timer expired and killed the whole control group. The order that makes a leaving real:
#   process own leaving bound  <  TimeoutStopSec  <  the kill that follows it
# The first is the number the bridge names for itself (the drain window plus the slack below); the second is the
# deadline in this unit. A bound the unit beats to is not a bound, so the installer says so and stops.
DRAIN_LEAVING_MARGIN_SECONDS=30
LEAVING_BOUND_SECONDS=$((DRAIN_WINDOW_SECONDS + DRAIN_LEAVING_MARGIN_SECONDS))
if [ "$LEAVING_BOUND_SECONDS" -ge "$DRAIN_STOP_TIMEOUT_SEC" ]; then
  fail "leaving bound $LEAVING_BOUND_SECONDS s is not below TimeoutStopSec $DRAIN_STOP_TIMEOUT_SEC s: the unit would beat the process to the leaving, which is the shape of the 18:58:24 hang"
fi

command -v go >/dev/null 2>&1 || fail "Go toolchain not found in PATH"
command -v jq >/dev/null 2>&1 || fail "jq not found in PATH"
command -v curl >/dev/null 2>&1 || fail "curl not found in PATH"

mkdir -p "$BIN_DIR" "$CONFIG_DIR"

log "Building pibot binary"
# The service version the boot report names is stamped here (change the-boot-report-carries-service-version):
# the checkout's tags carry it, and a checkout without tags stamps "dev", which the report says out loud.
VERSION="$(git -C "$SCRIPT_DIR" describe --tags --always --dirty 2>/dev/null || echo dev)"
go build -ldflags "-X github.com/brom/pibot/internal/build.Version=${VERSION}" -o "$BIN" .
chmod +x "$BIN"

TOKEN="${TELEGRAM_BOT_TOKEN:-}"
TOKEN_EXPLICIT=0
if [[ -n "${TOKEN}" ]]; then
  TOKEN_EXPLICIT=1
fi
if [[ -f "${CONFIG_FILE}" ]]; then
  # An existing settings file is authoritative: the installer must not touch
  # it. It only reports that settings were detected and moves on to the binary
  # update / daemon start-restart steps.
  log "Settings file already exists at ${CONFIG_FILE}: detected, leaving untouched."
  EXISTING_TOKEN="$(jq -r '.telegramBotToken // empty' "${CONFIG_FILE}")"
  if [[ -z "${TOKEN}" && -n "${EXISTING_TOKEN}" ]]; then
    TOKEN="${EXISTING_TOKEN}"
    TOKEN_EXPLICIT=1
  fi
  if [[ -z "${TOKEN}" ]]; then
    TELEGRAM_SETTINGS="${HOME}/.pi/agent/telegram.json"
    TOKEN="$(jq -r '.botToken // empty' "${TELEGRAM_SETTINGS}" 2>/dev/null || true)"
    if [[ -n "${TOKEN}" ]]; then
      TOKEN_EXPLICIT=1
    fi
  fi
elif [[ "${REHEARSE}" == "1" && -z "${TOKEN}" ]]; then
  # A rehearsal proves that a second machine gets this environment out of the repository, and a bot token belongs
  # to one machine and its chat, so a rehearsal cannot be asked to have one. The placeholder is written to the
  # caller's own settings file, is not a secret, and is never used: a rehearsal skips the reachability check
  # below, so nothing is asked of Telegram with it. It lands here, before the non-interactive failure, because
  # that failure is exactly what a machine with no token would otherwise be stopped for.
  TOKEN="0000000000:REHEARSAL-PLACEHOLDER-NOT-A-BOT"
  log "Rehearsal: no bot token here and none asked for; a placeholder is written to ${CONFIG_FILE} and the reachability check will be skipped."
  jq -n \
    --arg token "${TOKEN}" \
    '{telegramBotToken: $token, telegramAllowedUserId: 0, telegramProjectRoot: "", piCliPath: "", piArgs: null, piProvider: "", piModel: "", workingDir: "", maxSessions: 0, stateFile: "", tempDir: "", logFile: ""}' \
    > "${CONFIG_FILE}"
  chmod 600 "${CONFIG_FILE}"
elif [[ -n "${TOKEN}" ]]; then
  jq -n \
    --arg token "${TOKEN}" \
    '{telegramBotToken: $token, telegramAllowedUserId: 0, telegramProjectRoot: "", piCliPath: "", piArgs: null, piProvider: "", piModel: "", workingDir: "", maxSessions: 0, stateFile: "", tempDir: "", logFile: ""}' \
    > "${CONFIG_FILE}"
  chmod 600 "${CONFIG_FILE}"
elif [[ ${NON_INTERACTIVE:-0} -eq 1 ]]; then
  fail "Non-interactive mode: provide the token via TELEGRAM_BOT_TOKEN or an existing config (${CONFIG_FILE})"
else
  if [[ ! -t 0 ]]; then
    fail "Cannot prompt for token: stdin is not a terminal. Provide TELEGRAM_BOT_TOKEN or an existing config (${CONFIG_FILE})."
  fi
  read -r -p 'Enter the Telegram bot token: ' TOKEN
  TOKEN_EXPLICIT=1
  jq -n \
    --arg token "${TOKEN}" \
    '{telegramBotToken: $token, telegramAllowedUserId: 0, telegramProjectRoot: "", piCliPath: "", piArgs: null, piProvider: "", piModel: "", workingDir: "", maxSessions: 0, stateFile: "", tempDir: "", logFile: ""}' \
    > "${CONFIG_FILE}"
  chmod 600 "${CONFIG_FILE}"
fi

# Which token the run settled on, and where it came from, is said out loud: the next run of this installer
# will not ask, and a person reading the log later is reading about this machine's settings file.
if [[ "${TOKEN_EXPLICIT}" == "1" ]]; then
  log "Bot token resolved (environment, existing settings file, or this run's prompt): ${CONFIG_FILE}"
else
  log "No bot token resolved: the daemon starts without one and cannot reach Telegram."
fi

if [[ -z "${TOKEN}" ]]; then
  fail "Telegram bot token is not set: provide TELEGRAM_BOT_TOKEN or an existing config (${CONFIG_FILE})"
fi

log "Writing systemd user unit ${UNIT_FILE}"
mkdir -p "${UNIT_DIR}"
cat > "${UNIT_FILE}" <<EOF
[Unit]
Description=${SERVICE_DESCRIPTION}
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=${BIN}
Restart=on-failure
RestartSec=5
# The bridge drains a restart: it stops polling and lets the answer being written
# reach Telegram. KillMode=control-group (the default) sends SIGTERM to every
# process in the unit, which includes the agent processes, so the run is cut before
# the drain can finish. KillMode=mixed sends SIGTERM to the bridge only; remaining
# processes are SIGKILLed at the stop deadline, so the deadline must outlast the
# bridge's own drain wait (see systemd.kill(5)).
KillMode=mixed
KillSignal=SIGTERM
# Derived above, never written here as a literal: the deadline is the window this installer exports
# plus the margin the bridge needs to close the sessions it owns and deliver the give-up line.
TimeoutStopSec=${DRAIN_STOP_TIMEOUT_SEC}
Environment=PIBOT_DRAIN_WINDOW_SECONDS="${DRAIN_WINDOW_SECONDS}"
# The slack between the drain window and the bound the process names for its own leaving, carried to the process
# so the number in its journal line and the number in this unit are the same number.
Environment=PIBOT_LEAVING_MARGIN_SECONDS="${DRAIN_LEAVING_MARGIN_SECONDS}"
# The rebuild target, recorded by the installer rather than guessed by the bridge: /restart runs
# install.sh in this directory. The bridge never falls back to its own working directory.
Environment=PIBOT_RESTART_PROJECT_DIR="${SCRIPT_DIR}"
# The unit this bridge runs under, recorded rather than guessed: while a self-restart wake-up stands owed, the
# journal names this unit and the control that restarts it, so a reader who decides the wait has run long enough
# does not have to search the machine for the name of the thing to stop.
Environment=PIBOT_SYSTEMD_UNIT="${SERVICE_NAME}.service"
# The same fact in the form the reader can type: the centre is not allowed to know how a restart is performed
# (the guard named in TestNoRunIsOfferedTheRestartPath keeps that path at the composition root), so the control is
# recorded here and only repeated there.
Environment=PIBOT_RESTART_CONTROL="systemctl --user restart ${SERVICE_NAME}.service"
# The journal keeps the decisions a run made, not the stream inside it: a delta of a message or of a tool argument is
# not written, and neither is a second record of an event the handler already wrote. Uncomment this line when the thing
# to reproduce is what the wrapper does with a delta; every agent event is logged again, as it was before that rule.
#Environment=PIBOT_LOG_AGENT_EVENTS=1

Environment="PATH=%h/.bun/bin:%h/.local/bin:/usr/local/bin:/usr/bin"

[Install]
WantedBy=default.target
EOF
chmod 644 "${UNIT_FILE}"

# Agent extensions: pi's tools, not the daemon's. The skip decision lives in the extension
# installer (PIBOT_AGENT_EXTENSIONS=0), so the two doors cannot drift apart. This runs before the
# restart below: the bridge that comes back is a new pi process, and it is what loads the tools.
if [[ "${SKIP_AGENT_EXTENSIONS}" == "1" ]]; then
  log "Skipping agent extensions (--no-agent-extensions)"
  PIBOT_AGENT_EXTENSIONS=0 bash "${SCRIPT_DIR}/tools/agent-extensions/install.sh"
else
  log "Installing the agent extension (the bridge integration) for pi processes"
  if [[ -n "${AGENT_EXTENSIONS_ONLY}" ]]; then
    bash "${SCRIPT_DIR}/tools/agent-extensions/install.sh" --extension="${AGENT_EXTENSIONS_ONLY}"
  else
    bash "${SCRIPT_DIR}/tools/agent-extensions/install.sh"
  fi
fi

# The parts of the agent environment this repository declares but does not own: the machine-wide rules every pi
# process of this machine reads. One code path brings them up and reports drift, so the answer to "is this
# machine the machine this repository expects" is the same code that answers "make it so".
if [[ "${SKIP_AGENT_EXTENSIONS}" == "1" ]]; then
  log "Skipping the machine-wide agent rules (--no-agent-extensions)"
else
  log "Installing the machine-wide agent rules"
  bash "${SCRIPT_DIR}/tools/agent-environment/agent-env.sh" install --repo-dir "${SCRIPT_DIR}"
fi

# The skills of this repository are not installed by a step of their own. The OpenSpec pipeline and the artifact
# shape travel in pi-workbench, which declares its skills directory; the door that asks the reader travels inside
# the bridge package this step installs, whose generated manifest declares it (row 2.3 of
# each-extension-stands-in-its-own-repository). A declared resource reaches every project a session runs in
# without a copy sitting loose in the machine's skills directory, and a skill of a package must not name a path
# of the checkout it was written in.

log "Installing / updating daemon"
if [[ "${REHEARSE}" == "1" ]]; then
  # A rehearsal writes the unit into the caller's own XDG_CONFIG_HOME and asks nothing of the service
  # manager that is running. `systemctl --user` does not look at XDG_CONFIG_HOME the way the paths above
  # do - it talks to the user manager of the machine - so a rehearsal that called it would restart the
  # daemon the reader is talking through in order to test a copy of it somewhere else. The commands a
  # real deploy would run are printed instead, in the form they can be pasted.
  log "Rehearsal: not calling systemctl. The unit was written to ${UNIT_FILE}."
  log "Rehearsal: a real deploy would run: systemctl --user daemon-reload && systemctl --user enable ${SERVICE_NAME}.service && systemctl --user restart ${SERVICE_NAME}.service"
else
  systemctl --user daemon-reload
  systemctl --user enable "${SERVICE_NAME}.service"
  systemctl --user restart "${SERVICE_NAME}.service"

  if systemctl --user is-active "${SERVICE_NAME}.service" >/dev/null 2>&1; then
    log "Daemon installed and running: systemctl --user status ${SERVICE_NAME}.service"
  else
    log "Daemon was installed but is not active. Check: systemctl --user status ${SERVICE_NAME}.service"
  fi
fi

if [[ "${REHEARSE}" == "1" ]]; then
  log "Rehearsal: not asking Telegram whether the token works. The token used is not real, and a rehearsal of a second machine should not need one."
  printf '\nOK: pibot rehearsed into %s as "%s"; nothing was asked of systemd and nobody was messaged.\n' "${CONFIG_DIR}" "${SERVICE_NAME}"
  exit 0
fi

if systemctl --user is-active "${SERVICE_NAME}.service" >/dev/null 2>&1; then
  log "Daemon installed and running: systemctl --user status ${SERVICE_NAME}.service"
else
  log "Daemon was installed but is not active. Check: systemctl --user status ${SERVICE_NAME}.service"
fi

log "Smoke-checking bot reachability via getMe"
SMOKE_RESPONSE="$(curl -sS --max-time 15 -X POST "https://api.telegram.org/bot${TOKEN}/getMe" || true)"
BOT_OK="$(printf '%s' "${SMOKE_RESPONSE}" | jq -r '.ok // false' 2>/dev/null)"
BOT_USER="$(printf '%s' "${SMOKE_RESPONSE}" | jq -r '.result.username // empty' 2>/dev/null)"
if [[ "${BOT_OK}" != "true" || -z "${BOT_USER}" ]]; then
  fail "Bot reachability smoke-check failed: getMe did not return a valid bot."
fi
log "Bot reachability smoke-check passed: bot token is valid and Telegram API is reachable."

printf '\nOK: pibot installed / updated as systemd user daemon "%s".\n' "${SERVICE_NAME}"
