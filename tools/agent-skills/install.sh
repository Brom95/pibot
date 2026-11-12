#!/usr/bin/env bash
# pibot agent skills installer
#
# Installs the skills this repository writes for pi processes - the rules an agent reads while it works,
# from tools/agent-skills/ - into a pi skills directory, and reports what it did. The same door as
# tools/agent-extensions/install.sh, for the same reason: a rule that lives only in a checkout is read by
# nobody who works in another directory, and a second copy of a rule written somewhere else is a rule that
# drifts. So the repository keeps the source, the installer carries it to pi's own directory, and the
# pointer extension names that directory instead of restating the rule.
#
# ONE SKILL IS ONE DIRECTORY, with SKILL.md at its head: pi reads a skill as a directory whose entry file
# carries the name, the description of when to load it, and the body. Any file next to SKILL.md travels
# with it, which is how the worked examples and the words of the workflow stay beside the rule they explain.
#
# ACTIVATION NEEDS A NEW PI PROCESS. A pi that is already running keeps the skills it collected when it
# started: copying these files does not reach it. The step is complete when the next pi process starts - a
# new console pi, or the bridge after a restart.
#
#   tools/agent-skills/install.sh [--dest DIR] [--skill NAME[,NAME]] [--force] [--list] [-h|--help]
#
# PIBOT_AGENT_SKILLS=0 skips the whole step and touches nothing. pibot install.sh passes its
# --no-agent-extensions switch through as exactly that, so a fresh machine that skips the tools also skips
# the rules, and the two decisions cannot drift apart.
#
# It never overwrites a file it did not install: a destination that differs from this repository copy stops
# with a diff, and --force says the reader means it.

set -euo pipefail

SOURCE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEST_DIR="${PI_CONFIG_DIR:-$HOME/.pi/agent}/skills"
FORCE=0
WANTED=""

log()  { printf "  %s\n" "$*"; }
fail() { printf "ERROR: %s\n" "$*" >&2; exit 1; }

usage() {
  cat <<EOF
Использование: tools/agent-skills/install.sh [--dest DIR] [--skill NAME[,NAME...]]
                                            [--force] [--list] [-h|--help]

  --dest DIR   Каталог pi для навыков (по умолчанию ${PI_CONFIG_DIR:-~/.pi/agent}/skills).
  --skill NAME Установить только названные навыки через запятую (известные: $(known_names | paste -sd, -)).
  --force      Заменить файлы в каталоге назначения, даже если они отличаются от копий репозитория.
  --list       Перечислить известные навыки и выйти.
  -h, --help   Показать справку и выйти.

PIBOT_AGENT_SKILLS=0 - пропустить шаг целиком, ничего не трогая.
EOF
}

# A skill is a directory here that carries SKILL.md: a directory without it is a half-written skill, and
# installing half a skill would leave pi reading a body whose head the reader never sees.
known_names() {
  local dir
  for dir in "${SOURCE_DIR}"/*/; do
    [[ -f "${dir}/SKILL.md" ]] || continue
    basename "${dir}"
  done
}

# One line per installed file, "source=relative destination", every file of the skill's directory.
files_for() {
  local name="$1"
  local skill_dir="${SOURCE_DIR}/${name}"
  [[ -f "${skill_dir}/SKILL.md" ]] || return 1
  local file
  while IFS= read -r file; do
    printf "%s/%s=%s/%s\n" "${name}" "${file}" "${name}" "${file}"
  done < <(cd "${skill_dir}" && find . -type f ! -name '.*' -printf '%P\n' | sort)
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --dest) [[ $# -ge 2 ]] || fail "--dest needs a directory"; DEST_DIR="$2"; shift 2 ;;
    --dest=*) DEST_DIR="${1#--dest=}"; shift ;;
    --skill) [[ $# -ge 2 ]] || fail "--skill needs a name"; WANTED="${WANTED}${WANTED:+,}${2}"; shift 2 ;;
    --skill=*) WANTED="${WANTED}${WANTED:+,}${1#--skill=}"; shift ;;
    --force) FORCE=1; shift ;;
    --list) known_names; exit 0 ;;
    -h|--help) usage; exit 0 ;;
    *) fail "Неизвестный аргумент: $1" ;;
  esac
done

if [[ "${PIBOT_AGENT_SKILLS:-1}" == "0" ]]; then
  printf "agent skills: skipped (PIBOT_AGENT_SKILLS=0), %s untouched\n" "${DEST_DIR}"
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
    fail "unknown skill: ${name} (known: ${known_list})"
  fi
  entries="${entries}${entries:+ }$(printf "%s" "${one}" | paste -sd" " -)"
done

installed=0
updated=0
unchanged=0
# `destination<TAB>sha256<TAB>source`, in the same shape and with the same words the extension installer keeps.
# A plain re-run of this installer is an update, not an act of violence: without the record, every file this tool
# installed months ago reads as somebody else's the day the repository changes, and updating a machine degenerates
# into `--force` over everything - which is the same as having no check at all. That is exactly what happened the
# morning the review skill grew its second half: the installer refused its own older bytes.
RECORD="${DEST_DIR}/.pibot-installed"
sha_of() { sha256sum "$1" | cut -d' ' -f1; }
record_touch() { [[ -f "${RECORD}" ]] || : >"${RECORD}" || return 0; }
record_get() {
  [[ -f "${RECORD}" ]] || return 0
  awk -F'\t' -v want="$1" '$1 == want { print $2; exit }' "${RECORD}" || true
}
record_put() {
  local tmp
  tmp="${RECORD}.tmp.$$"
  { [[ -f "${RECORD}" ]] && awk -F'\t' -v want="$1" '$1 != want' "${RECORD}"; printf '%s\t%s\t%s\n' "$1" "$2" "$3"; } >"${tmp}" || return 1
  mv "${tmp}" "${RECORD}"
}
record_touch

for entry in ${entries}; do
  src="${entry%%=*}"
  rel="${entry#*=}"
  src_file="${SOURCE_DIR}/${src}"
  dst="${DEST_DIR}/${rel}"
  [[ -f "${src_file}" ]] || fail "this installer is missing its source: ${src_file}"
  if [[ -f "${dst}" ]] && ! cmp -s "${src_file}" "${dst}"; then
    recorded="$(record_get "${dst}")"
    now="$(sha_of "${dst}")"
    if [[ "${FORCE}" == "1" ]]; then
      install -D -m 644 "${src_file}" "${dst}"
      log "replaced, it differed (--force) ${dst}"
      installed=$((installed + 1))
    elif [[ -n "${recorded}" && "${recorded}" == "${now}" ]]; then
      install -D -m 644 "${src_file}" "${dst}"
      log "updated ${dst} - the bytes here were the ones this installer left"
      updated=$((updated + 1))
    else
      printf "ERROR: %s differs from %s" "${dst}" "${src_file}" >&2
      if [[ -z "${recorded}" ]]; then
        printf "; there is no record of this file in %s at all.\n" "${RECORD}" >&2
      else
        printf "; its bytes are not the bytes this installer wrote: the record says it left %s here, and the file now reads %s.\n" "${recorded:0:12}" "${now:0:12}" >&2
      fi
      diff -u "${dst}" "${src_file}" >&2 || true
      fail "run with --force to replace it, or leave it and keep the difference on purpose"
    fi
  elif [[ -f "${dst}" ]]; then
    unchanged=$((unchanged + 1))
  else
    install -D -m 644 "${src_file}" "${dst}"
    log "installed ${dst}"
    installed=$((installed + 1))
  fi
  # Every file this run saw is recorded, including the ones already here with our bytes: that is how a clone
  # prepared by hand becomes a machine this installer can update later without being forced. A file whose recorded
  # hash already matches is left alone - an unchanged run must not touch so much as its own bookkeeping.
  here="$(sha_of "${dst}")"
  [[ "$(record_get "${dst}")" == "${here}" ]] || record_put "${dst}" "${here}" "${src_file}"
done

printf "agent skills: %d file(s) installed, %d updated, %d unchanged, into %s\n" "${installed}" "${updated}" "${unchanged}" "${DEST_DIR}"
