#!/usr/bin/env bash
# pibot installer
#
# 1. Dynamically asks for the Telegram bot token (or keeps / updates the saved one).
# 2. Installs / updates the pibot bot as a systemd user daemon.

set -euo pipefail

log() { printf '\n==> %s\n' "$*"; }
fail() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }

usage() {
  cat <<'EOF'
Использование: install.sh [-n] [-h]

  -n, --non-interactive  Не запрашивать токен интерактивно. Токен берётся
                         из переменной окружения TELEGRAM_BOT_TOKEN или из
                         сохранённого конфига; иначе — ошибка.
  -h, --help             Показать эту справку и выйти.
EOF
}

for arg in "$@"; do
  case "${arg}" in
    -n|--non-interactive) NON_INTERACTIVE=1 ;;
    -h|--help) usage; exit 0 ;;
    *) fail "Неизвестный аргумент: ${arg}" ;;
  esac
done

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

command -v go >/dev/null 2>&1 || fail "Go toolchain not found in PATH"
command -v jq >/dev/null 2>&1 || fail "jq not found in PATH"
command -v curl >/dev/null 2>&1 || fail "curl not found in PATH"

mkdir -p "$BIN_DIR" "$CONFIG_DIR"

log "Building pibot binary"
go build -o "$BIN" .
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
  read -r -p 'Введите токен Telegram-бота: ' TOKEN
  TOKEN_EXPLICIT=1
  jq -n \
    --arg token "${TOKEN}" \
    '{telegramBotToken: $token, telegramAllowedUserId: 0, telegramProjectRoot: "", piCliPath: "", piArgs: null, piProvider: "", piModel: "", workingDir: "", maxSessions: 0, stateFile: "", tempDir: "", logFile: ""}' \
    > "${CONFIG_FILE}"
  chmod 600 "${CONFIG_FILE}"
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
TimeoutStopSec=300
# The rebuild target, recorded by the installer rather than guessed by the bridge: /restart runs
# install.sh in this directory. The bridge never falls back to its own working directory.
Environment=PIBOT_RESTART_PROJECT_DIR="${SCRIPT_DIR}"

[Install]
WantedBy=default.target
EOF
chmod 644 "${UNIT_FILE}"

log "Installing / updating daemon"
systemctl --user daemon-reload
systemctl --user enable "${SERVICE_NAME}.service"
systemctl --user restart "${SERVICE_NAME}.service"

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
