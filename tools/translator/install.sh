#!/usr/bin/env bash
# Installs the translator service of this machine: one systemd user unit running llama.cpp with a Hy-MT3 GGUF on
# loopback. It is a standalone solution - its own installer, its own record, its own check - and the reader may
# leave it out of the install entirely (architecture word of 2026-11-25: only the extension that integrates with
# pibot is tied to the Go package; everything else stands on its own and is optional).
#
#   tools/translator/install.sh [--model=<gguf>] [--server=<llama-server>] [--port=18083]
#                               [--dest=<unit dir>] [--check] [--restart] [--force] [--help]
#
# What it promises:
#   * the unit file it writes is pibot-translator.service from this directory with three placeholders filled -
#     the model, the runner and the port, each checked on this machine before anything is written;
#   * the record .pibot-installed holds `installedPath<TAB>sha256<TAB>sourcePath` lines like the other
#     installers of this repository. Here the sha is the agreement --installed bytes against the bytes this
#     installer wrote - because the installed unit is a filled-out template, and comparing it with the
#     placeholder text of the template would call every install a difference (the mistake the extension
#     installer's generated manifest already carries);
#   * --check answers same / differs / absent and exits non-zero when either of the last two is not zero;
#   * it never touches pibot.service. The bridge is restarted by the reader's own command.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TEMPLATE="${HERE}/pibot-translator.service"
UNIT_NAME="pibot-translator.service"
UNIT_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"
MODEL="${PIBOT_TRANSLATOR_MODEL:-}"
SERVER="${PIBOT_TRANSLATOR_SERVER:-}"
PORT="${PIBOT_TRANSLATOR_PORT:-18083}"
CHECK=0
RESTART=0
FORCE=0

usage() {
  sed -n "2,26p" "${BASH_SOURCE[0]}" | sed "s/^# \{0,1\}//"
}

for arg in "$@"; do
  case "$arg" in
    --model=*)  MODEL="${arg#--model=}" ;;
    --server=*) SERVER="${arg#--server=}" ;;
    --port=*)   PORT="${arg#--port=}" ;;
    --dest=*)   UNIT_DIR="${arg#--dest=}" ;;
    --check)    CHECK=1 ;;
    --restart)  RESTART=1 ;;
    --force)    FORCE=1 ;;
    -h|--help)  usage; exit 0 ;;
    *) printf "ERROR: unknown argument %s\n" "$arg" >&2; usage >&2; exit 2 ;;
  esac
done

RECORD="${UNIT_DIR}/.pibot-installed"
UNIT_FILE="${UNIT_DIR}/${UNIT_NAME}"

sha_of() { sha256sum "$1" | cut -d" " -f1; }

# record_get <installed path> -> the sha this installer says it left there, or empty.
record_get() {
  [[ -f "${RECORD}" ]] || return 0
  awk -F'\t' -v want="$1" '$1 == want { print $2; exit }' "${RECORD}" || true
}

record_put() {
  mkdir -p "$(dirname "${RECORD}")"
  local tmp="${RECORD}.tmp.$$"
  { [[ -f "${RECORD}" ]] && awk -F'\t' -v want="$1" '$1 != want' "${RECORD}"; printf "%s\t%s\t%s\n" "$1" "$2" "$3"; } > "${tmp}"
  mv "${tmp}" "${RECORD}"
}

if [[ "${CHECK}" == "1" ]]; then
  same=0
  differs=0
  absent=0
  if [[ ! -f "${RECORD}" ]]; then
    printf "translator unit check: no record at %s - nothing this installer wrote is claimed on this machine\n" "${RECORD}"
    exit 1
  fi
  while IFS=$'\t' read -r installed recorded source; do
    [[ -n "${installed}" ]] || continue
    if [[ ! -f "${installed}" ]]; then
      printf "absent   %s  <- %s\n" "${installed}" "${source}"
      absent=$((absent + 1))
    elif [[ "$(sha_of "${installed}")" == "${recorded}" ]]; then
      printf "same     %s  <- %s\n" "${installed}" "${source}"
      same=$((same + 1))
    else
      printf "differs  %s  (bytes are not the ones this installer left; the fix belongs to %s)\n" "${installed}" "${source}"
      differs=$((differs + 1))
    fi
  done < "${RECORD}"
  printf "translator unit check: same %d, differs %d, absent %d\n" "${same}" "${differs}" "${absent}"
  [[ "${differs}" == 0 && "${absent}" == 0 ]] || exit 1
  exit 0
fi

if [[ ! -f "${TEMPLATE}" ]]; then
  printf "ERROR: the unit template %s is not in this checkout.\n" "${TEMPLATE}" >&2
  exit 1
fi
if [[ -z "${MODEL}" || ! -f "${MODEL}" ]]; then
  printf "ERROR: no model file to install: %s\n" "${MODEL:-PIBOT_TRANSLATOR_MODEL is unset}" >&2
  printf "       pass --model=<path to a GGUF> or set PIBOT_TRANSLATOR_MODEL.\n" >&2
  exit 1
fi
if [[ -z "${SERVER}" ]]; then
  SERVER="$(command -v llama-server || true)"
fi
if [[ -z "${SERVER}" || ! -x "${SERVER}" ]]; then
  printf "ERROR: no runnable llama-server to install: %s\n" "${SERVER:-none found on PATH}" >&2
  printf "       pass --server=<path to llama-server> or set PIBOT_TRANSLATOR_SERVER.\n" >&2
  exit 1
fi
if ! [[ "${PORT}" =~ ^[0-9]+$ ]]; then
  printf "ERROR: port %s is not a number.\n" "${PORT}" >&2
  exit 2
fi

filled="$(mktemp)"
sed -e "s|__SERVER__|${SERVER}|" -e "s|__MODEL__|${MODEL}|" -e "s|__PORT__|${PORT}|" "${TEMPLATE}" > "${filled}"

install_unit() {
  mkdir -p "${UNIT_DIR}"
  install -D -m 644 "${filled}" "${UNIT_FILE}"
  record_put "${UNIT_FILE}" "$(sha_of "${UNIT_FILE}")" "${TEMPLATE}"
}

if [[ -f "${UNIT_FILE}" ]]; then
  recorded="$(record_get "${UNIT_FILE}")"
  if cmp -s "${filled}" "${UNIT_FILE}"; then
    printf "translator unit: unchanged %s\n" "${UNIT_FILE}"
    record_put "${UNIT_FILE}" "$(sha_of "${UNIT_FILE}")" "${TEMPLATE}"
  elif [[ -n "${recorded}" && "${recorded}" == "$(sha_of "${UNIT_FILE}")" ]]; then
    install_unit
    printf "translator unit: updated %s - the bytes here were the ones this installer left, and the template has moved on\n" "${UNIT_FILE}"
  elif [[ "${FORCE}" == "1" ]]; then
    install_unit
    printf "translator unit: replaced, it differed (--force) %s\n" "${UNIT_FILE}"
  else
    printf "ERROR: %s differs from the unit this installer would write, and its bytes are not the bytes this installer left.\n" "${UNIT_FILE}" >&2
    printf "       The installed unit was edited on the machine. diff it against %s, then run with --force to replace it or keep the difference on purpose.\n" "${TEMPLATE}" >&2
    rm -f "${filled}"
    exit 1
  fi
else
  install_unit
  printf "translator unit: installed %s\n" "${UNIT_FILE}"
fi
rm -f "${filled}"

if [[ "${RESTART}" == "1" ]]; then
  if ! command -v systemctl >/dev/null 2>&1; then
    printf "ERROR: --restart asked for, but this machine has no systemctl.\n" >&2
    exit 1
  fi
  systemctl --user daemon-reload
  systemctl --user restart "${UNIT_NAME}"
  printf "translator unit: restarted %s\n" "${UNIT_NAME}"
fi

printf "model  %s\nserver %s\nport   %s\nunit   %s\nrecord %s\n" "${MODEL}" "${SERVER}" "${PORT}" "${UNIT_FILE}" "${RECORD}"
