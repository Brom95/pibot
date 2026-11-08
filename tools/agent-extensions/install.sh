#!/usr/bin/env bash
# pibot agent extensions installer
#
# Installs the tools this repository ships for pi processes - repo_read and repo_edit, from
# tools/agent-extensions/ - into a pi extensions directory, and reports what it did.
#
# ACTIVATION NEEDS A NEW PI PROCESS. A pi that is already running keeps the tools it loaded when it
# started: copying these files does not reach it. The step is complete when the next pi process starts
# - a new console pi, or the bridge after a restart.
#
#   tools/agent-extensions/install.sh [--dest DIR] [--extension NAME[,NAME]] [--force] [--list] [-h|--help]
#
# PIBOT_AGENT_EXTENSIONS=0 skips the whole step and touches nothing. pibot install.sh passes its
# --no-agent-extensions switch through as exactly that, so the skip decision lives in one place.
#
# It never overwrites a file it did not install: a destination that differs from this repository copy
# stops with a diff, and --force says the reader means it.

set -euo pipefail

SOURCE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEST_DIR="${PI_CONFIG_DIR:-$HOME/.pi/agent}/extensions"
FORCE=0
WANTED=""

log()  { printf "  %s\n" "$*"; }
fail() { printf "ERROR: %s\n" "$*" >&2; exit 1; }

usage() {
  cat <<EOF
Использование: tools/agent-extensions/install.sh [--dest DIR] [--extension NAME[,NAME...]]
                                                [--force] [--list] [-h|--help]

  --dest DIR        Каталог pi для расширений (по умолчанию ${PI_CONFIG_DIR:-~/.pi/agent}/extensions).
  --extension NAME  Установить только названные расширения через запятую (известные: repo-index).
  --force           Заменить файл в каталоге назначения, даже если он отличается от копии репозитория.
  --list            Перечислить известные расширения и выйти.
  -h, --help        Показать эту справку и выйти.

PIBOT_AGENT_EXTENSIONS=0 - пропустить шаг целиком, ничего не трогая.
EOF
}

known_names() { printf "repo-index\n"; }

files_for() {
  case "$1" in
    repo-index|repo_index|repo-index.ts) printf "repo-index.ts repo-index-core.js" ;;
    *) return 1 ;;
  esac
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --dest) [[ $# -ge 2 ]] || fail "--dest needs a directory"; DEST_DIR="$2"; shift 2 ;;
    --dest=*) DEST_DIR="${1#--dest=}"; shift ;;
    --extension) [[ $# -ge 2 ]] || fail "--extension needs a name"; WANTED="${WANTED}${WANTED:+,}${2}"; shift 2 ;;
    --extension=*) WANTED="${WANTED}${WANTED:+,}${1#--extension=}"; shift ;;
    --force) FORCE=1; shift ;;
    --list) known_names; exit 0 ;;
    -h|--help) usage; exit 0 ;;
    *) fail "Неизвестный аргумент: $1" ;;
  esac
done

if [[ "${PIBOT_AGENT_EXTENSIONS:-1}" == "0" ]]; then
  printf "agent extensions: skipped (PIBOT_AGENT_EXTENSIONS=0), %s untouched\n" "${DEST_DIR}"
  exit 0
fi

names="$(known_names)"
if [[ -n "${WANTED}" ]]; then
  names="${WANTED//,/ }"
fi

known_list="$(known_names | paste -sd, -)"
files=""
for name in ${names}; do
  one="$(files_for "${name}")" || fail "unknown extension: ${name} (known: ${known_list})"
  files="${files} ${one}"
done

installed=0
unchanged=0
for file in ${files}; do
  src="${SOURCE_DIR}/${file}"
  dst="${DEST_DIR}/${file}"
  [[ -f "${src}" ]] || fail "this installer is missing its source: ${src}"
  if [[ -f "${dst}" ]] && ! cmp -s "${src}" "${dst}"; then
    if [[ "${FORCE}" == "1" ]]; then
      install -D -m 644 "${src}" "${dst}"
      log "replaced ${dst} (it differed; --force)"
      installed=$((installed + 1))
    else
      printf "ERROR: %s exists and differs from %s - this installer did not write it.\n" "${dst}" "${src}" >&2
      diff -u "${dst}" "${src}" >&2 || true
      fail "refusing to overwrite a file it did not install; rerun with --force to replace it"
    fi
  elif [[ -f "${dst}" ]]; then
    log "unchanged ${dst}"
    unchanged=$((unchanged + 1))
  else
    install -D -m 644 "${src}" "${dst}"
    log "installed ${dst}"
    installed=$((installed + 1))
  fi
done

printf "agent extensions: %d installed, %d unchanged -> %s\n" "${installed}" "${unchanged}" "${DEST_DIR}"
printf "activation: a NEW pi process is what loads them; a running pi keeps the tools it started with.\n"
