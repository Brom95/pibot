#!/usr/bin/env bash
# pibot agent extensions installer
#
# Installs the tools this repository ships for pi processes - the workbench and the ask door, from
# tools/agent-extensions/ - into a pi extensions directory, and reports what it did.
#
# THE LAYOUT IS NOT COSMETICS. pi takes EVERY .ts and .js file sitting at the top of the extensions
# directory for an extension (docs/extensions.md, "Extension Locations"), so a plain module there
# makes pi refuse to start with "Extension does not export a valid factory function". A multi-file
# extension therefore installs into a subdirectory whose entry point is index.ts:
#
#   <dest>/workbench/index.ts               the extension pi loads
#   <dest>/workbench/openspec-core.js       the verb table it imports by a relative name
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
# stops with a diff, and --force says the reader means it. A leftover file from an older flat layout is
# removed only when it is byte-identical to what this installer ships; anything else stops the run.

set -euo pipefail

SOURCE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEST_DIR="${PI_CONFIG_DIR:-$HOME/.pi/agent}/extensions"
FORCE=0
# The check verb, defaulted where FORCE is defaulted: this file runs under `set -u`, and a variable first named
# inside `--check` kills the ordinary install path instead - the trap this file fell into once, when the check
# path was the only one that declared it, and twelve installer tests died on the sentence "unbound variable"
# before reaching an assertion.
CHECK=0
WANTED=""

log()  { printf "  %s\n" "$*"; }
fail() { printf "ERROR: %s\n" "$*" >&2; exit 1; }

usage() {
  cat <<EOF
Использование: tools/agent-extensions/install.sh [--dest DIR] [--extension NAME[,NAME...]]
                                                [--force] [--list] [-h|--help]

  --dest DIR        Каталог pi для расширений (по умолчанию ${PI_CONFIG_DIR:-~/.pi/agent}/extensions).
  --extension NAME  Установить только названные расширения через запятую (известные: workbench, user-ask).
  --force           Заменить файлы в каталоге назначения, даже если они отличаются от копий репозитория.
  --list            Перечислить известные расширения и выйти.
  --check           Только сообщить состояние каждого объявления: same, differs, missing. Ничего не писать.
  -h, --help        Показать эту справку и выйти.

PIBOT_AGENT_EXTENSIONS=0 - пропустить шаг целиком, ничего не трогая.

--check существует потому, что общая проверка машины (`install.sh --check`) читала объявленное окружение
агента и ничего не знала про файлы этого репозитория: отсутствующий инструмент ряда проходил проверку как
"всё на месте". Теперь про файлы этого репозитория проверяются здесь, тем же обходом, что и установка.
EOF
}

known_names() { printf "workbench\nuser-ask\n"; }

# One line per installed file, "source=relative destination". The entry point is index.ts inside a
# subdirectory: a module file at the top of the extensions directory is mistaken for an extension.
files_for() {
  case "$1" in
    # One extension, one directory. The workbench registers the verbs this repository adds to a session -
    # today the OpenSpec ones - and it is where a measured habit of the runs is allowed to turn into a tool,
    # or into a rewrite of a tool description that already exists. Its core keeps the name of the CLI it
    # wraps, because that is the fact the file holds.
    workbench|workbench.ts|openspec|openspec.ts)
      printf "workbench.ts=workbench/index.ts\n"
      printf "openspec-core.js=workbench/openspec-core.js\n"
      printf "journal-core.js=workbench/journal-core.js\n"
      ;;
    user-ask|user_ask|user-ask.ts)
      printf "user-ask.ts=user-ask/index.ts\n"
      printf "user-ask-core.js=user-ask/user-ask-core.js\n"
      ;;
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
    --check) CHECK=1; shift ;;
    --list) known_names; exit 0 ;;
    -h|--help) usage; exit 0 ;;
    *) fail "Неизвестный аргумент: $1" ;;
  esac
done

# The record belongs to the destination, so it is named after the arguments are read: `--dest` moves the whole
# installation, and a record that stayed behind at the default path would describe a directory it never wrote.
RECORD="${DEST_DIR}/.pibot-installed"
sha_of() { sha256sum "$1" | cut -d' ' -f1; }

if [[ "${PIBOT_AGENT_EXTENSIONS:-1}" == "0" ]]; then
  printf "agent extensions: skipped (PIBOT_AGENT_EXTENSIONS=0), %s untouched\n" "${DEST_DIR}"
  exit 0
fi

known_list="$(known_names | paste -sd, -)"
names="$(known_names)"
if [[ -n "${WANTED}" ]]; then
  names="${WANTED//,/ }"
fi

entries=""
for name in ${names}; do
  if ! one="$(files_for "${name}")"; then
    fail "unknown extension: ${name} (known: ${known_list})"
  fi
  entries="${entries}${entries:+ }$(printf "%s" "${one}" | paste -sd" " -)"
done

# --check: the same walk over the same declarations, reading. The check of the whole machine asked only the
# agent environment how it stood and never looked at the files this repository ships, so a missing tool of a
# table row passed as "everything declared is installed or absent" (measured on the machine the day
# git-history arrived: `install.sh --check` said that sentence and named nothing of the two files the same
# installer had written an hour earlier). One line per declaration, and a non-zero exit when one of them is
# not the bytes of this repository - the same agreement the agent-environment check keeps with its caller.
if [[ "${CHECK}" == "1" ]]; then
  same=0
  differs=0
  absent=0
  for entry in ${entries}; do
    src="${entry%%=*}"
    rel="${entry#*=}"
    src_file="${SOURCE_DIR}/${src}"
    dst="${DEST_DIR}/${rel}"
    if [[ ! -f "${src_file}" ]]; then
      printf "missing-source %s (this checkout does not hold it) -> %s\n" "${src_file}" "${rel}"
      differs=$((differs + 1))
    elif [[ ! -f "${dst}" ]]; then
      printf "missing  %s  <- %s\n" "${dst}" "${src}"
      absent=$((absent + 1))
    elif cmp -s "${src_file}" "${dst}"; then
      printf "same     %s\n" "${dst}"
      same=$((same + 1))
    else
      printf "differs  %s  <- %s\n" "${dst}" "${src}"
      differs=$((differs + 1))
    fi
  done
  printf "agent extensions check: %d одинаковы, %d отличаются, %d отсутствуют - всего объявлений %d -> %s\n" "${same}" "${differs}" "${absent}" "$((same + differs + absent))" "${DEST_DIR}"
  if [[ $((absent + differs)) -gt 0 ]]; then
    printf "установка вернёт эти части на место; --check ничего не писал\n"
    exit 1
  fi
  exit 0
fi

# Out with the old flat layout first: pi reads every top-level .ts and .js as an extension, so a
# module left there by a previous install of this very tool stops pi from starting at all.
for entry in ${entries}; do
  src="${entry%%=*}"
  stale="${DEST_DIR}/${src}"
  [[ -f "${stale}" ]] || continue
  if cmp -s "${SOURCE_DIR}/${src}" "${stale}"; then
    rm -f "${stale}"
    log "removed stale flat install ${stale}"
  elif [[ "${FORCE}" == "1" ]]; then
    rm -f "${stale}"
    log "moved out of the way, it differed (--force) ${stale}"
  else
    printf "ERROR: %s is left over from an older flat layout and differs from %s.\n" "${stale}" "${SOURCE_DIR}/${src}" >&2
    diff -u "${stale}" "${SOURCE_DIR}/${src}" >&2 || true
    fail "pi would read it as an extension; move it away yourself, or run with --force"
  fi
done

installed=0
unchanged=0
updated=0

# What this installer wrote, and the bytes it wrote: one line per destination, tab-separated
# `destination<TAB>sha256<TAB>source`. The record exists because a plain re-run of the installer is an UPDATE,
# not an act of violence: without it, every file this tool installed months ago looks like somebody else's file
# the day the repository changes, and every update of an installed machine degenerates into `--force` over
# everything - which is the same as having no check at all. With it, the refusal keeps the precision it was
# written for: this installer refuses a file whose bytes are not the bytes it left there, and replaces its own.
record_touch() {
  [[ -f "${RECORD}" ]] || : > "${RECORD}" || return 0
}

record_get() {
  [[ -f "${RECORD}" ]] || return 0
  awk -F'\t' -v want="$1" '$1 == want { print $2; exit }' "${RECORD}" || true
}

record_put() {
  local tmp
  tmp="${RECORD}.tmp.$$"
  { [[ -f "${RECORD}" ]] && awk -F'\t' -v want="$1" '$1 != want' "${RECORD}"; printf '%s\t%s\t%s\n' "$1" "$2" "$3"; } > "${tmp}" || return 1
  mv "${tmp}" "${RECORD}"
}

record_drop() {
  [[ -f "${RECORD}" ]] || return 0
  local tmp
  tmp="${RECORD}.tmp.$$"
  awk -F'\t' -v want="$1" '$1 != want' "${RECORD}" > "${tmp}" && mv "${tmp}" "${RECORD}"
}

record_touch

for entry in ${entries}; do
  src="${entry%%=*}"
  rel="${entry#*=}"
  dst="${DEST_DIR}/${rel}"
  stale="${DEST_DIR}/${src}"
  [[ -f "${stale}" && "${stale}" != "${dst}" ]] || continue
  recorded="$(record_get "${stale}")"
  if cmp -s "${SOURCE_DIR}/${src}" "${stale}" || { [[ -n "${recorded}" && "${recorded}" == "$(sha_of "${stale}")" ]]; }; then
    rm -f "${stale}"
    record_drop "${stale}"
    log "removed stale flat install ${stale}"
  elif [[ "${FORCE}" == "1" ]]; then
    rm -f "${stale}"
    record_drop "${stale}"
    log "moved out of the way, it differed and was not this installer's (--force) ${stale}"
  else
    printf "ERROR: %s is left over from an older flat layout and differs from %s.\n" "${stale}" "${SOURCE_DIR}/${src}" >&2
    diff -u "${stale}" "${SOURCE_DIR}/${src}" >&2 || true
    fail "pi would read it as an extension; move it away yourself, or run with --force"
  fi
done

for entry in ${entries}; do
  src="${entry%%=*}"
  rel="${entry#*=}"
  src_file="${SOURCE_DIR}/${src}"
  dst="${DEST_DIR}/${rel}"
  [[ -f "${src_file}" ]] || fail "this installer is missing its source: ${src_file}"
  if [[ -f "${dst}" ]] && ! cmp -s "${src_file}" "${dst}"; then
    recorded="$(record_get "${dst}")"
    if [[ -n "${recorded}" && "${recorded}" == "$(sha_of "${dst}")" ]]; then
      install -D -m 644 "${src_file}" "${dst}"
      record_put "${dst}" "$(sha_of "${dst}")" "${src_file}"
      log "updated ${dst} - the bytes here were the ones this installer left, and ${src} has moved on"
      updated=$((updated + 1))
    elif [[ "${FORCE}" == "1" ]]; then
      install -D -m 644 "${src_file}" "${dst}"
      record_put "${dst}" "$(sha_of "${dst}")" "${src_file}"
      log "replaced ${dst} (the bytes here are not the ones this installer wrote; --force)"
      installed=$((installed + 1))
    else
      printf "ERROR: %s exists and differs from %s, and its bytes are not the bytes this installer wrote" "${dst}" "${src_file}" >&2
      if [[ -z "${recorded}" ]]; then
        printf "; there is no record of this file in %s at all.\n" "${RECORD}" >&2
      else
        printf "; the record says it left %s here, and the file now reads %s.\n" "${recorded:0:12}" "$(sha_of "${dst}" | cut -c1-12)" >&2
      fi
      diff -u "${dst}" "${src_file}" >&2 || true
      fail "refusing to overwrite a file it did not install; rerun with --force to replace it"
    fi
  elif [[ -f "${dst}" ]]; then
    record_put "${dst}" "$(sha_of "${dst}")" "${src_file}"
    log "unchanged ${dst}"
    unchanged=$((unchanged + 1))
  else
    install -D -m 644 "${src_file}" "${dst}"
    record_put "${dst}" "$(sha_of "${dst}")" "${src_file}"
    log "installed ${dst}"
    installed=$((installed + 1))
  fi
done

printf "agent extensions: %d installed, %d updated, %d unchanged -> %s\n" "${installed}" "${updated}" "${unchanged}" "${DEST_DIR}"

printf "layout: every extension is a subdirectory with index.ts; a .ts or .js at the top of that\n"
printf "        directory is read by pi as an extension of its own, so a module must not sit there.\n"
printf "activation: a NEW pi process is what loads them; a running pi keeps the tools it started with.\n"
