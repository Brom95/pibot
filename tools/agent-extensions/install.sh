#!/usr/bin/env bash
# pibot agent extensions installer
#
# Installs the tools this repository ships for pi processes - the bridge integration unit, from
# tools/agent-extensions/ - as ONE pi package the machine can name with its own package commands, and
# reports what it did. The workbench unit is not shipped from this checkout: it stands in its own
# repository (pi-workbench) with its own installer.
#
# THE LAYOUT IS NOT COSMETICS. pi takes EVERY .ts and .js file sitting at the top of the directory it
# discovers extensions in for an extension of its own (docs/extensions.md, "Extension Locations"), so a plain
# module there makes pi refuse to start with "Extension does not export a valid factory function". Each unit
# therefore lives inside the package, in its own directory, with its own entry point, and the manifest names
# the entry points instead of leaving the package to conventional discovery:
#
#   <dest>/package.json                        the manifest pi reads  (--dest IS this package directory)
#   <dest>/units/pibot-integration/index.ts        the extension pi loads
#   <dest>/units/pibot-integration/journal-core.js the verb core it imports by a relative name
#
# The directory is named units/, not extensions/, on purpose: a manifest and a conventional resource directory
# in one package are two ways for pi to find the same file, and a path only the manifest knows ends that.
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
DEST_DIR="${PI_CONFIG_DIR:-$HOME/.pi/agent}/packages/pibot-agent"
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
Usage: tools/agent-extensions/install.sh [--dest DIR] [--extensions-dir DIR]
                                                [--extension NAME[,NAME...]] [--force] [--list] [-h|--help]

  --dest DIR        The package directory this installer writes (default
                    ${PI_CONFIG_DIR:-~/.pi/agent}/packages/pibot-agent). The machine is told about it through
                    pi own package install command, so pi list can name it.
  --extensions-dir DIR
                    The directory pi discovers extensions by directory - where the layouts this installer used
                    to write still stand on a machine being upgraded, and where a second copy of a unit would
                    load twice (default: extensions two levels above --dest). No unit of this installer stands there.
  --extension NAME  Install only the named extension, comma-separated
                    (known: pibot-integration).
  --force           Replace the files in the destination even when they differ from the repository copies.
  --list            List the known extensions and exit.
  --check           Report the state of each declaration only: same, differs, missing. Writes nothing.
  -h, --help        Show this help and exit.

PIBOT_AGENT_EXTENSIONS=0 - skip the whole step, touching nothing.

--check exists because the machine's own check (install.sh --check - no backticks here, because this heredoc is
                    unquoted and a backtick inside it is a command the shell runs, not a quotation) read the declared agent environment and
knew nothing of this repository's files: a missing tool named by a rules table row passed that check as
"everything is in place". The files of this repository are checked here now, walked the same way the install walks them.
EOF
}

known_names() { printf "pibot-integration\n"; }

# One line per installed file, "source=relative destination". The entry point is index.ts inside a
# subdirectory: a module file at the top of the extensions directory is mistaken for an extension.
files_for() {
  case "$1" in
    # One extension, one directory. The workbench unit - the OpenSpec tools, the guards, the prompt
    # composition - is no longer shipped from this checkout: it stands in its own repository (pi-workbench) with its
    # own installer, because pi discovers packages one level under extensions/ and a directory that names a
    # package and holds nothing installable makes pi list no extension at all (the reader's word of 2026-11-26).
    # The bridge unit: the tools whose act is the bridge's, or whose subject is the process and the service that
    # carry this conversation - the question tool for the reader, the one host restart a run may reach, the
    # journal reader (row 2.1 of bridge-tools-and-session-handoff moved them out of the workbench; row 1.1
    # declared the directory). `user-ask` is no longer a unit of its own: the question tool is a bridge
    # capability, and one claimant of ask_user_question is what row 1.2's retirement exists to keep true.
    # unit-support-core.js stands in BOTH directories as a byte-identical copy: no import crosses an extension
    # directory, because pi reads every top-level .ts or .js there as an extension of its own.
    pibot-integration|pibot_integration|integration)
      printf "pibot-integration.ts=units/pibot-integration/index.ts\n"
      printf "user-ask-core.js=units/pibot-integration/user-ask-core.js\n"
      printf "journal-core.js=units/pibot-integration/journal-core.js\n"
      printf "send-file-core.js=units/pibot-integration/send-file-core.js\n"
      printf "unit-support-core.js=units/pibot-integration/unit-support-core.js\n"
      ;;
    *) return 1 ;;
  esac
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --dest) [[ $# -ge 2 ]] || fail "--dest needs a directory"; DEST_DIR="$2"; shift 2 ;;
    --dest=*) DEST_DIR="${1#--dest=}"; shift ;;
    --extensions-dir) [[ $# -ge 2 ]] || fail "--extensions-dir needs a directory"; EXTENSIONS_WANTED="$2"; shift 2 ;;
    --extensions-dir=*) EXTENSIONS_WANTED="${1#--extensions-dir=}"; shift ;;
    --skills-dir) [[ $# -ge 2 ]] || fail "--skills-dir needs a directory"; SKILLS_WANTED="$2"; shift 2 ;;
    --skills-dir=*) SKILLS_WANTED="${1#--skills-dir=}"; shift ;;
    --extension) [[ $# -ge 2 ]] || fail "--extension needs a name"; WANTED="${WANTED}${WANTED:+,}${2}"; shift 2 ;;
    --extension=*) WANTED="${WANTED}${WANTED:+,}${1#--extension=}"; shift ;;
    --force) FORCE=1; shift ;;
    --check) CHECK=1; shift ;;
    --list) known_names; exit 0 ;;
    -h|--help) usage; exit 0 ;;
    *) fail "unknown argument: $1" ;;
  esac
done

# The record belongs to the destination, so it is named after the arguments are read: `--dest` moves the whole
# installation, and a record that stayed behind at the default path would describe a directory it never wrote.
PACKAGE_DIR="${DEST_DIR}"
# The directory pi discovers extensions by directory is where the layouts this installer used to write still
# stand on a machine being upgraded, and where a stray unit would load twice beside the package. It is the
# directory two levels above the package, which is what the default path says; --extensions-dir names another.
# The record belongs to the package it describes, so the provenance answer (agent_files) reads the bytes
# this run wrote beside the manifest that names them.
EXTENSIONS_DIR="${EXTENSIONS_WANTED:-$(dirname "$(dirname "${PACKAGE_DIR}")")/extensions}"
# The directory pi discovers skills in, named the same way: two levels above the package. Row 2.3 of
# each-extension-stands-in-its-own-repository retires the loose skill copy this repository used to write there,
# because the skill now travels inside the package and the manifest declares its directory.
SKILLS_DIR="${SKILLS_WANTED:-$(dirname "$(dirname "${PACKAGE_DIR}")")/skills}"
RECORD="${PACKAGE_DIR}/.installed-record"
# Row 1.4 of the-workbench-unit-stands-in-its-own-package: one record name for every installer on this machine.
# A machine installed under the old name is migrated by moving the file, never by rewriting it - the bytes are
# the install's own, and a record that names a file no longer on disk is worse for the next session than none.
RECORD_NAME=".installed-record"
LEGACY_RECORD_NAME=".pibot-installed"
migrate_record() {
  local dir="$1"
  if [[ -e "${dir}/${LEGACY_RECORD_NAME}" && ! -e "${dir}/${RECORD_NAME}" ]]; then
    mv "${dir}/${LEGACY_RECORD_NAME}" "${dir}/${RECORD_NAME}"
    echo "migrated install record: ${dir}/${LEGACY_RECORD_NAME} -> ${dir}/${RECORD_NAME}"
  fi
}
migrate_record "${PACKAGE_DIR}"
migrate_record "${EXTENSIONS_DIR}"
migrate_record "${SKILLS_DIR}"
sha_of() { sha256sum "$1" | cut -d' ' -f1; }

# Files on disk are not a surface until the harness that runs sessions knows about them, and the check has to
# answer that too. The declaration is asked for with the harness's own command, never written into its settings
# by hand: pi owns the shape of a package entry - scope, relative versus absolute path, what pi update
# reconciles afterwards. PIBOT_PI_BIN names the binary, which is how the installer test watches the asking
# instead of editing this machine's settings.
PI_BIN="${PIBOT_PI_BIN:-pi}"
pi_listing() {
  "${PI_BIN}" list 2>/dev/null || true
}
declared_already() {
  local listing
  listing="$(pi_listing)"
  grep -Fq -- "${PACKAGE_DIR}" <<<"${listing}"
}
# A package under the system temporary directory is a rehearsal, not a machine install. Asking the harness to
# declare one would leave a throwaway path in the machine's own package settings - measured 2026-11-25, when a
# row of this change put 57 scratch paths there and every later pi start read them. PIBOT_PI_BIN is the caller's
# own word about which harness to ask, so naming it (as the installer test does) is the opt-in.
scratch_destination=0
case "${PACKAGE_DIR}/" in
  "${TMPDIR:-/tmp}/"*) scratch_destination=1 ;;
esac
ask_the_harness=1
if [[ "${scratch_destination}" == 1 && -z "${PIBOT_PI_BIN:-}" ]]; then
  ask_the_harness=0
fi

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

# Row 2.3 of each-extension-stands-in-its-own-repository: the skill of the bridge - the question tool a run asks
# the reader through - is declared beside the unit of the bridge, inside this package, instead of being copied
# loose into the machine's skills directory by an installer of its own. A resource the manifest declares needs no
# second tool; a copy the machine holds loose is a file no package update reaches.
for skill_dir in "${SOURCE_DIR}"/skills/*/; do
  [[ -d "${skill_dir}" ]] || continue
  skill_name="$(basename "${skill_dir}")"
  while IFS= read -r skill_file; do
    [[ -n "${skill_file}" ]] || continue
    entries="${entries}${entries:+ }${skill_file#"${SOURCE_DIR}/"}=skills/${skill_name}/${skill_file#"${skill_dir}"}"
  done < <(find "${skill_dir}" -type f | sort)
done

# The manifest is a declaration too, and it is GENERATED rather than shipped: it has to name exactly the units
# this run installs, because a run asked for one unit (--extension) must not leave a manifest pointing pi at a
# file the machine does not hold. @generated is the marker the two walks below read as this source is the one
# this installer just wrote, and the record names the installer as where it came from.
MANIFEST_DIR="$(mktemp -d)"
trap 'rm -rf "${MANIFEST_DIR}"' EXIT
MANIFEST_FILE="${MANIFEST_DIR}/package.json"
INSTALLER_SOURCE="${SOURCE_DIR}/install.sh"

unit_indexes=""
unit_names=""
skills_declared=0
for entry in ${entries}; do
  rel="${entry#*=}"
  case "${rel}" in
    skills/*) skills_declared=1; continue ;;
    units/*/index.ts) ;;
    *) continue ;;
  esac
  unit="${rel#units/}"; unit="${unit%/index.ts}"
  unit_indexes="${unit_indexes}${unit_indexes:+ }./${rel}"
  unit_names="${unit_names}${unit_names:+, }${unit}"
done
build_manifest() {
  {
    printf '{\n'
    printf '  "name": "pibot-agent",\n'
    printf '  "version": "1.0.0",\n'
    printf '  "private": true,\n'
    printf '  "type": "module",\n'
    printf '  "description": "Agent-side tools this repository installs for pi processes: %s.",\n' "${unit_names}"
    printf '  "pi": {\n'
    printf '    "extensions": ['
    first=1
    for idx in ${unit_indexes}; do
      [[ "${first}" == 1 ]] || printf ', '
      first=0
      printf '"%s"' "${idx}"
    done
    printf ']'
    # The skills directory is declared only when this run filled it, the same rule that keeps the manifest from
    # naming a file the machine does not hold.
    if [[ "${skills_declared}" == 1 ]]; then
      printf ',\n    "skills": ["./skills"]'
    fi
    printf '\n  }\n'
    printf '}\n\n'
  } > "${MANIFEST_FILE}"
}
build_manifest
entries="${entries} @generated=package.json"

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
    if [[ "${src}" == "@generated" ]]; then src_file="${MANIFEST_FILE}"; else src_file="${SOURCE_DIR}/${src}"; fi
    dst="${PACKAGE_DIR}/${rel}"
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
  # The declaration is a state of the machine, not of this checkout: a package that stands on disk while pi
  # does not name it is a surface no session runs on. It gets its own line and its own share of the exit code.
  declare_failure=0
  if [[ "${ask_the_harness}" == 0 ]]; then
    printf "declaration: not asked (scratch destination)  %s\n" "${PACKAGE_DIR}"
  elif declared_already; then
    printf "declaration: declared  %s\n" "${PACKAGE_DIR}"
  else
    printf "declaration: not declared  %s  (the harness's own package listing does not name it)\n" "${PACKAGE_DIR}"
    declare_failure=1
  fi
  printf "agent extensions check: %d same, %d differ, %d missing - %d declarations -> %s\n" "${same}" "${differs}" "${absent}" "$((same + differs + absent))" "${PACKAGE_DIR}"
  if [[ $((absent + differs + declare_failure)) -gt 0 ]]; then
    printf "install would bring these parts back; --check wrote nothing\n"
    exit 1
  fi
  exit 0
fi

# Out with the old flat layout first: pi reads every top-level .ts and .js as an extension, so a
# module left there by a previous install of this very tool stops pi from starting at all.
for entry in ${entries}; do
  src="${entry%%=*}"
  # A declaration whose source path is already its path inside the package - the skills directory is one -
  # is not a leftover of the flat layout this sweep cleans, and its source name must not be read as one.
  [[ "${src}" == "${entry#*=}" ]] && continue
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
# Row 2.2 retires the layout before the package, and its count belongs to the same summary line; a counter first
# named inside one branch is the unbound-variable trap this file has fallen into before.
retired=0

# What this installer wrote, and the bytes it wrote: one line per destination, tab-separated
# `destination<TAB>sha256<TAB>source`. The record exists because a plain re-run of the installer is an UPDATE,
# not an act of violence: without it, every file this tool installed months ago looks like somebody else's file
# the day the repository changes, and every update of an installed machine degenerates into `--force` over
# everything - which is the same as having no check at all. With it, the refusal keeps the precision it was
# written for: this installer refuses a file whose bytes are not the bytes it left there, and replaces its own.
record_touch() {
  [[ -f "${RECORD}" ]] && return 0
  # A fresh machine has no package directory yet, and the record lives inside it. Creating it here and not
  # earlier keeps --check from writing anything at all.
  mkdir -p "$(dirname "${RECORD}")" || return 0
  : > "${RECORD}" || return 0
}

record_get() {
  [[ -f "${RECORD}" ]] || return 0
  awk -F'\t' -v want="$1" '$1 == want { print $2; exit }' "${RECORD}" || true
}

# An optional fourth argument marks a destination this installer generates instead of copies: the line then
# carries `generated` beside the digest it already had, which is what lets the surface map tell a file it must
# not diff against a checkout file from one it must (row 1.1 of a-generated-file-is-not-a-difference).
record_put() {
  local tmp mark=''
  tmp="${RECORD}.tmp.$$"
  [[ -z "${4}" ]] || mark=$'\t'"${4}"
  { [[ -f "${RECORD}" ]] && awk -F'\t' -v want="$1" '$1 != want' "${RECORD}"; printf '%s\t%s\t%s%s\n' "$1" "$2" "$3" "${mark}"; } > "${tmp}" || return 1
  mv "${tmp}" "${RECORD}"
}

record_drop() {
  [[ -f "${RECORD}" ]] || return 0
  local tmp
  tmp="${RECORD}.tmp.$$"
  awk -F'\t' -v want="$1" '$1 != want' "${RECORD}" > "${tmp}" && mv "${tmp}" "${RECORD}"
}

# Row 2.2 of agent-surface-travels-as-one-declared-package: the layout before the package. An installed machine
# carries each unit as a directory in the directory pi discovers extensions in, with this installer's record
# beside them. Left in place, a unit loads twice - once from there, once from the package - and the reader has
# no way to see which copy a session is running. A directory this installer owns is retired; a directory whose
# bytes are neither the shipped ones nor the record's is refused, exactly as an overwritten live file is.
LEGACY_RECORD="${EXTENSIONS_DIR}/.installed-record"
legacy_record_sha() {
  [[ -f "${LEGACY_RECORD}" ]] || return 0
  awk -F'\t' -v want="$1" '$1 == want { print $2; exit }' "${LEGACY_RECORD}" || true
}

# The package's own record: a file this installer wrote inside the package. A unit directory the package held and
# this run no longer declares is retired by this knowledge, not by the legacy layout's.
installed_record_sha() {
  [[ -f "${RECORD}" ]] || return 0
  awk -F'\t' -v want="$1" '$1 == want { print $2; exit }' "${RECORD}" || true
}

# rel inside the old layout -> the source file this installer ships for it.
legacy_map=""
for entry in ${entries}; do
  src="${entry%%=*}"
  rel="${entry#*=}"
  case "${rel}" in units/*) ;; *) continue ;; esac
  legacy_map="${legacy_map}${legacy_map:+ }${rel#units/}=${src}"
done
legacy_src_of() {
  local rel="$1" pair
  for pair in ${legacy_map}; do
    [[ "${pair%%=*}" == "${rel}" ]] && { printf '%s' "${SOURCE_DIR}/${pair#*=}"; return 0; }
  done
  return 1
}

legacy_dirs=""
for pair in ${legacy_map}; do
  dir="${EXTENSIONS_DIR}/$(dirname "${pair%%=*}")"
  case " ${legacy_dirs} " in *" ${dir} "*) ;; *) legacy_dirs="${legacy_dirs}${legacy_dirs:+ }${dir}" ;; esac
done

retire_legacy_dir() {
  local dir="$1" files file rel src recorded unowned=""
  [[ -d "${dir}" ]] || return 0
  files="$(find "${dir}" -type f | sort)"
  while IFS= read -r file; do
    [[ -n "${file}" ]] || continue
    rel="${file#"${EXTENSIONS_DIR}/"}"
    src="$(legacy_src_of "${rel}" || true)"
    if [[ -n "${src}" && -f "${src}" ]] && cmp -s "${src}" "${file}"; then
      continue
    fi
    recorded="$(legacy_record_sha "${file}" || true)"
    [[ -n "${recorded}" ]] || recorded="$(installed_record_sha "${file}")"
    if [[ -n "${recorded}" && "${recorded}" == "$(sha_of "${file}")" ]]; then
      continue
    fi
    [[ "${FORCE}" == "1" ]] && continue
    unowned="${file}"
    break
  done <<< "${files}"
  if [[ -n "${unowned}" ]]; then
    printf "ERROR: %s stands where the layout before the package wrote it, and its bytes are neither the ones this installer ships nor the ones its record says were left there.\n" "${unowned}" >&2
    src="$(legacy_src_of "${unowned#"${EXTENSIONS_DIR}/"}" || true)"
    if [[ -n "${src}" && -f "${src}" ]]; then diff -u "${unowned}" "${src}" >&2 || true; fi
    fail "pi reads it as an extension of its own, beside the package copy; remove it yourself, or run with --force to retire it"
  fi
  while IFS= read -r file; do
    [[ -n "${file}" ]] || continue
    rm -f "${file}"
    log "retired ${file} - the loose layout this installer wrote before the package"
    retired=$((retired + 1))
  done <<< "${files}"
  rmdir "${dir}" 2>/dev/null || true
}
for dir in ${legacy_dirs}; do
  retire_legacy_dir "${dir}"
done

# Row 2.1 of each-extension-stands-in-its-own-repository: a unit this package used to hold and this run no longer
# declares is retired from the package itself, by the same rule as a loose directory - only files this installer wrote
# (bytes equal to a source it ships, or bytes its own record names) are taken away. Left standing, the package would
# load one unit twice beside the package that now ships it, and pi refuses a tool name claimed twice.
declared_units=" "
for entry in ${entries}; do
  rel="${entry#*=}"
  case "${rel}" in units/*) ;; *) continue ;; esac
  unit="${rel#units/}"; unit="${unit%/index.ts}"
  case " ${declared_units} " in *" ${unit} "*) ;; *) declared_units="${declared_units}${unit} ";; esac
done
if [[ -d "${DEST_DIR}/units" ]]; then
  for dir in "${DEST_DIR}"/units/*/; do
    [[ -d "${dir}" ]] || continue
    name="$(basename "${dir}")"
    case " ${declared_units} " in *" ${name} "*) continue ;; esac
    retire_legacy_dir "${dir%/}"
  done
fi

# The record of that layout describes files that no longer exist. Once nothing it names stands, it goes with
# them - a stale record would otherwise answer the provenance question with directories this machine no longer
# runs.
if [[ -f "${LEGACY_RECORD}" ]]; then
  legacy_still=0
  while IFS=$'\t' read -r legacy_path _legacy_rest; do
    [[ -n "${legacy_path}" && -e "${legacy_path}" ]] && legacy_still=1
  done < "${LEGACY_RECORD}"
  if [[ "${legacy_still}" == 0 ]]; then
    rm -f "${LEGACY_RECORD}"
    log "retired ${LEGACY_RECORD} - the record of the layout this installer no longer writes"
    rmdir "${EXTENSIONS_DIR}" 2>/dev/null || true
  fi
fi

# Row 2.3 of each-extension-stands-in-its-own-repository: the loose skill copy the retired skills installer
# wrote into the machine's skills directory. It is taken back only where its bytes are the skill this package
# declares - the same rule the unit retirement keeps. A copy the reader edited is his to keep: it is left where
# it stands, and the run does not stop over it, because the declared package carries the skill either way.
loose_skill_names=""
for entry in ${entries}; do
  rel="${entry#*=}"
  case "${rel}" in
    skills/*/*) name="${rel#skills/}"; name="${name%%/*}"
      case " ${loose_skill_names} " in *" ${name} "*) ;; *) loose_skill_names="${loose_skill_names}${loose_skill_names:+ }${name}" ;; esac ;;
  esac
done
if [[ -d "${SKILLS_DIR}" && -n "${loose_skill_names}" ]]; then
  for loose_name in ${loose_skill_names}; do
    loose="${SKILLS_DIR}/${loose_name}"
    [[ -d "${loose}" ]] || continue
    while IFS= read -r loose_file; do
      [[ -n "${loose_file}" ]] || continue
      shipped="${SOURCE_DIR}/skills/${loose_file#"${SKILLS_DIR}/"}"
      if [[ -f "${shipped}" ]] && cmp -s "${shipped}" "${loose_file}"; then
        rm -f "${loose_file}"
        log "retired ${loose_file} - the loose skill copy this repository no longer writes; the package declares it"
        retired=$((retired + 1))
      else
        log "kept ${loose_file} - its bytes are not the skill this package declares, so they are the reader's"
        continue
      fi
    done < <(find "${loose}" -type f | sort)
    find "${loose}" -mindepth 1 -depth -type d -empty -delete 2>/dev/null || true
    rmdir "${loose}" 2>/dev/null || true
  done
  # The record the retired skills installer left beside what it wrote describes those copies. Once nothing it
  # names stands, it goes with them - the same rule the record of the layout before the package keeps, and for the
  # same reason: a stale record answers where a file came from with a machine that no longer runs it.
  skills_record="${SKILLS_DIR}/.installed-record"
  if [[ -f "${skills_record}" ]]; then
    skills_still=0
    while IFS=$'\t' read -r skills_path _skills_rest; do
      [[ -n "${skills_path}" && -e "${skills_path}" ]] && skills_still=1
    done < "${skills_record}"
    if [[ "${skills_still}" == 0 ]]; then
      rm -f "${skills_record}"
      log "retired ${skills_record} - the record of the skills installer this repository no longer has"
    fi
  fi
fi

record_touch

for entry in ${entries}; do
  src="${entry%%=*}"
  rel="${entry#*=}"
  [[ "${src}" != "@generated" ]] || continue
  [[ "${src}" == "${rel}" ]] && continue
  dst="${PACKAGE_DIR}/${rel}"
  stale="${EXTENSIONS_DIR}/${src}"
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
  if [[ "${src}" == "@generated" ]]; then
    src_file="${MANIFEST_FILE}"; record_src="${INSTALLER_SOURCE}"; src_label="the manifest this installer writes"; record_mark=generated
  else
    src_file="${SOURCE_DIR}/${src}"; record_src="${SOURCE_DIR}/${src}"; src_label="${src}"; record_mark=''
  fi
  dst="${PACKAGE_DIR}/${rel}"
  [[ -f "${src_file}" ]] || fail "this installer is missing its source: ${src_file}"
  if [[ -f "${dst}" ]] && ! cmp -s "${src_file}" "${dst}"; then
    recorded="$(record_get "${dst}")"
    if [[ -n "${recorded}" && "${recorded}" == "$(sha_of "${dst}")" ]]; then
      install -D -m 644 "${src_file}" "${dst}"
      record_put "${dst}" "$(sha_of "${dst}")" "${record_src}" "${record_mark}"
      log "updated ${dst} - the bytes here were the ones this installer left, and ${src_label} has moved on"
      updated=$((updated + 1))
    elif [[ "${FORCE}" == "1" ]]; then
      install -D -m 644 "${src_file}" "${dst}"
      record_put "${dst}" "$(sha_of "${dst}")" "${record_src}" "${record_mark}"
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
    record_put "${dst}" "$(sha_of "${dst}")" "${record_src}" "${record_mark}"
    log "unchanged ${dst}"
    unchanged=$((unchanged + 1))
  else
    install -D -m 644 "${src_file}" "${dst}"
    record_put "${dst}" "$(sha_of "${dst}")" "${record_src}" "${record_mark}"
    log "installed ${dst}"
    installed=$((installed + 1))
  fi
done

# Row 1.2 of bridge-tools-and-session-handoff: a unit this repository stopped shipping must not stay on an
# installed machine, where pi keeps reading it as an extension of its own and a reader has no way to tell that
# the question tool is standing twice. The record of the bytes this installer wrote is what makes a leftover its
# own to remove; bytes the record never left there are refused, exactly as an overwrite of a live file is refused,
# and --force says the reader means it.
declared_paths=""
for entry in ${entries}; do
  declared_paths="${declared_paths}${declared_paths:+ }${PACKAGE_DIR}/${entry#*=}"
done

claim_declared() {
  local want="$1" one
  for one in ${declared_paths}; do
    [[ "${one}" == "${want}" ]] && return 0
  done
  return 1
}

claim_recorded() {
  [[ -n "$(record_get "$1")" ]]
}

# retired counts from where the counters are defaulted: the layout before the package is retired first, and
# its lines belong to the same summary.
if [[ -f "${RECORD}" ]]; then
  while IFS=$'\t' read -r rec_path rec_sha rec_src; do
    [[ -n "${rec_path}" ]] || continue
    claim_declared "${rec_path}" && continue
    if [[ ! -f "${rec_path}" ]]; then
      record_drop "${rec_path}"
      continue
    fi
    if { [[ -n "${rec_sha}" ]] && [[ "${rec_sha}" == "$(sha_of "${rec_path}")" ]]; } || [[ "${FORCE}" == "1" ]]; then
      rm -f "${rec_path}"
      record_drop "${rec_path}"
      rmdir --ignore-fail-on-non-empty "$(dirname "${rec_path}")" 2>/dev/null || true
      if [[ -f "${rec_src}" ]]; then
        log "retired ${rec_path} - a unit this repository no longer declares, and these were its bytes"
      else
        log "retired ${rec_path} - a unit this repository no longer declares"
      fi
      retired=$((retired + 1))
    else
      printf "ERROR: %s stands where a unit this installer no longer declares wrote it, and its bytes are not the bytes the record says were left there.\n" "${rec_path}" >&2
      if [[ -f "${rec_src}" ]]; then
        diff -u "${rec_path}" "${rec_src}" >&2 || true
      fi
      fail "pi would still read it as an extension of its own; remove it yourself, or run with --force to retire it"
    fi
  done < "${RECORD}"
fi

# A directory the record never named is somebody else's, and pi reads it as an extension just the same. It is
# left exactly where it stands and named in the answer, so a count of "unchanged" is never read as "this run owns
# everything in this directory".
for dir in "${EXTENSIONS_DIR}"/*/; do
  [[ -d "${dir}" ]] || continue
  base="${dir%/}"
  stray=""
  stray_count=0
  while IFS= read -r one; do
    [[ -n "${one}" ]] || continue
    claim_declared "${one}" && continue
    claim_recorded "${one}" && continue
    stray_count=$((stray_count + 1))
    [[ -n "${stray}" ]] || stray="${one}"
  done < <(find "${base}" -maxdepth 2 -type f \( -name '*.ts' -o -name '*.js' -o -name '*.mjs' -o -name '*.mts' -o -name '*.cjs' \) | sort)
  [[ "${stray_count}" -gt 0 ]] || continue
  log "left alone, not installed by this tool: ${base:"${#EXTENSIONS_DIR}"+1}/${stray:"${#base}"+1} (${stray_count} code file(s) here pi reads as an extension of its own)"
done

# The declaration, after the files stand. Where the asking itself lives (PI_BIN, declared_already, the scratch
# rule) is beside the record, because --check answers the same question without writing anything.
declaration="not declared"
if [[ "${ask_the_harness}" == 0 ]]; then
  declaration="scratch destination: nothing asked of the harness"
elif declared_already; then
  declaration="already declared by the machine"
elif "${PI_BIN}" install "${PACKAGE_DIR}" >/dev/null 2>&1; then
  declaration="declared through ${PI_BIN} install ${PACKAGE_DIR}"
else
  printf "ERROR: %s install %s failed. The files of this repository stand on the machine, and pi does not know about them.\n" "${PI_BIN}" "${PACKAGE_DIR}" >&2
  fail "the package is written but not declared; fix the harness call, or run it yourself"
fi

printf "agent extensions: %d installed, %d updated, %d unchanged, %d retired -> %s\n" "${installed}" "${updated}" "${unchanged}" "${retired}" "${PACKAGE_DIR}"
printf "declaration: %s\n" "${declaration}"

printf "layout: every extension is a subdirectory with index.ts; a .ts or .js at the top of that\n"
printf "        directory is read by pi as an extension of its own, so a module must not sit there.\n"
printf "activation: a NEW pi process is what loads them; a running pi keeps the tools it started with.\n"
