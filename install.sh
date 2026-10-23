#!/usr/bin/env bash
# pibot installer
#
# 1. Dynamically asks for the Telegram bot token (or keeps / updates the saved one).
# 2. Installs / updates the pibot bot as a systemd user daemon.

set -euo pipefail

SERVICE_NAME="pibot"
SERVICE_DESCRIPTION="pi Telegram bot bridge"
CONFIG_DIR="${PI_CONFIG_DIR:-$HOME/.pi/agent}"
CONFIG_FILE="${CONFIG_DIR}/pibot.json"
UNIT_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"
UNIT_FILE="${UNIT_DIR}/${SERVICE_NAME}.service"
BIN_DIR="${PI_BIN_DIR:-$HOME/.local/bin}"
BIN="${BIN_DIR}/${SERVICE_NAME}"

log() { printf '\n==> %s\n' "$*"; }
fail() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }

command -v go >/dev/null 2>&1 || fail "Go toolchain not found in PATH"
command -v jq >/dev/null 2>&1 || fail "jq not found in PATH"
command -v curl >/dev/null 2>&1 || fail "curl not found in PATH"

mkdir -p "$BIN_DIR" "$CONFIG_DIR"

log "Building pibot binary"
go build -o "$BIN" .
chmod +x "$BIN"

TOKEN="${TELEGRAM_BOT_TOKEN:-}"
if [[ -z "${TOKEN}" ]]; then
  EXISTING=""
  if [[ -f "${CONFIG_FILE}" ]]; then
    EXISTING="$(jq -r '.telegramBotToken // empty' "${CONFIG_FILE}")"
  fi
  if [[ -n "${EXISTING}" ]]; then
    read -r -p 'Сохранённый токен бота найден. Введите новый токен или нажмите Enter, чтобы оставить: ' TOKEN
    [[ -n "${TOKEN}" ]] || TOKEN="${EXISTING}"
  else
    read -r -p 'Введите токен Telegram-бота: ' TOKEN
  fi
fi
[[ -n "${TOKEN}" ]] || fail "Bot token is required"

if [[ -f "${CONFIG_FILE}" ]]; then
  TMP="$(mktemp)"
  jq --arg token "${TOKEN}" '.telegramBotToken = $token' "${CONFIG_FILE}" > "${TMP}"
  mv "${TMP}" "${CONFIG_FILE}"
else
  jq -n --arg token "${TOKEN}" '{telegramBotToken: $token}' > "${CONFIG_FILE}"
fi
chmod 600 "${CONFIG_FILE}"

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
