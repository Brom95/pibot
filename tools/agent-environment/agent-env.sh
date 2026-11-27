#!/usr/bin/env bash
# The agent environment this repository declares, installed and checked by one code path.
#
# Two verbs, one table of declared parts, so the answer to "is this machine the machine this repository
# expects" cannot drift from the answer to "make it so":
#
#   install   bring every declared part to what the repository holds
#   check     read the machine and the repository, write nothing, exit non-zero on a drift
#
# Each declared part answers one of four words, and the words mean the same thing in both verbs:
#
#   installed  the machine holds exactly what the repository holds
#   differs    the machine holds our file but not our content - install brings it back
#   missing    the machine holds nothing of ours - install writes it (and check does not call this a failure)
#   unowned    a file stands where ours belongs and did not come from us - nothing overwrites it
#
# The last word is the reason this file exists at all. A hand-written file in a home directory is true on one
# machine and false on the next; here it is named rather than quietly replaced. Pass --force to install to say
# that the foreign file is yours to overwrite.
#
# Everything is stated once, in the table below: the repository's copy, the place it belongs, and the line that
# says the copy at that place came from here. `install.sh` in this repository's root runs this with `install`,
# and `tools/agent-environment/check.sh` runs it with `check`.
#
#   tools/agent-environment/agent-env.sh install [--force] [--agent-dir DIR]
#   tools/agent-environment/agent-env.sh check   [--agent-dir DIR]

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "${SCRIPT_DIR}/../.." && pwd)"

# The marker is what separates our file from a stranger's. It is an HTML comment because every part of this
# table is markdown or prose that a model reads, and a comment is the one line a reader's eye skips.
MARKER="pibot:tools/agent-environment"

usage() {
  cat <<'EOF'
Использование: agent-env.sh install|check [--force] [--agent-dir DIR] [--repo-dir DIR]

  install  Установить всё, что объявляет репозиторий, в директорию pi (--agent-dir,
           по умолчанию ~/.pi/agent). --force перезаписывает файл, который нам не принадлежит.
  check    Сообщить состояние каждого объявленного файла и ничего не писать.
           Отдельный выход, если что-то из этого отличается или нам не принадлежит.
  --repo-dir DIR   читать объявленные части из этого checkout, а не из того, где лежит скрипт.
EOF
}

VERB=""
FORCE=0
AGENT_DIR="${PI_CODING_AGENT_DIR:-${HOME}/.pi/agent}"

for ((i = 1; i <= $#; i++)); do
  arg="${!i}"
  case "${arg}" in
    install|check) VERB="${arg}" ;;
    --force) FORCE=1 ;;
    --agent-dir) i=$((i + 1)); AGENT_DIR="${!i}" ;;
    --agent-dir=*) AGENT_DIR="${arg#--agent-dir=}" ;;
    --repo-dir) i=$((i + 1)); REPO_DIR="${!i}" ;;
    --repo-dir=*) REPO_DIR="${arg#--repo-dir=}" ;;
    -h|--help) usage; exit 0 ;;
    *) echo "ERROR: unknown argument: ${arg}" >&2; usage >&2; exit 2 ;;
  esac
done

if [[ -z "${VERB}" ]]; then
  usage >&2
  exit 2
fi

# The declared parts. A line is "kind|name|where it belongs|what it is for", and a part this table does not
# name is a part no installer brings up - which is the failure mode of the one-off fix.
#
#   file  a copy of something the repository holds
#   link  a program this machine already built, put where a session can resolve it
#   build a program the repository pins a version of, produced on the machine that lacks it - the verb for a
#         declared part no copy in this repository can supply and no link can find, which is what the rehearsal
#         of a second machine found about the Go language server: it was declared as a link of something this
#         machine had built by hand, so a clean clone had nothing to link and the answer was `missing` forever
#   command a step that reads the machine and writes what the machine implies - a settings file no repository
#           can hold, because it is true on one machine and false on the next, or a declaration list pi itself
#           reconciles
#
# A command part is called with the verb and nothing else: each step finds its own place to work through the
# environment pi and pi-lens already agree on (PI_CODING_AGENT_DIR, PILENS_CONFIG_PATH, PI_LENS_HOME), so a
# reader who moved one of those directories moves the whole layer with it.
# The record of what this layer installed and from where, in the shape tools/agent-extensions/install.sh
# already keeps: `installedPath<TAB>sha256<TAB>sourcePath`, one line per destination,
# newest write winning. It exists so that the installed surface can answer where it came from: a session in another
# repository that finds a defect in a file installed by this layer has no tool that writes rows back here, and
# without this line its only choice is to search the filesystem - or to fix the installed copy and lose the fix on
# the next install (measured 2026-11-17: two defects fixed in the installed copy, the row that found them naming no
# source). The name is held until the arguments are read, because `--agent-dir` moves the whole installation and a
# record left at the default path would describe a directory this run never wrote.
RECORD="${AGENT_DIR}/.installed-record"
# Row 1.4 of the-workbench-unit-stands-in-its-own-package: the rules-file record takes the one name every
# installer on this machine writes, and a machine holding the old name is migrated by moving the file.
if [[ -e "${AGENT_DIR}/.pibot-installed" && ! -e "${RECORD}" ]]; then
  mv "${AGENT_DIR}/.pibot-installed" "${RECORD}"
  echo "migrated install record: ${AGENT_DIR}/.pibot-installed -> ${RECORD}"
fi
sha_of() { sha256sum "$1" | cut -d' ' -f1; }
record_note() {
  local tmp="${RECORD}.tmp.$$"
  if [[ -f "${RECORD}" ]]; then
    awk -F'\t' -v d="$1" '$1 != d' "${RECORD}" > "${tmp}"
  else
    : > "${tmp}"
  fi
  printf '%s\t%s\t%s\n' "$1" "$(sha_of "$2")" "$2" >> "${tmp}"
  mv "${tmp}" "${RECORD}"
}

# The record belongs to the destination, so it is named after the arguments are read: `--agent-dir` moves the whole
# installation, and a record left at the default path would describe a directory this run never wrote.
# Row 2.1 of the-machine-rules-come-from-the-extension: the machine-wide rules are no longer a file this layer
# installs. They are composed by the workbench extension as one named part of every run's prompt
# (tools/agent-extensions/workbench.ts, standingMachineRules), so a copy at the agent directory would be the same
# text paid for twice. What this table now declares is one program and two steps; the words this layer is allowed
# to answer - installed, differs, missing, unowned - are probed on those parts, in test/drift.sh.
declare -a PARTS=(
  "build|gopls|golang.org/x/tools/gopls@v0.24.0|${PI_BIN_DIR:-${HOME}/.local/bin}/gopls|the Go language server, pinned to v0.24.0 (the version this repository was worked against, read off its own version line on 2026-11-10): without it a session reads no Go types and pi-lens says tool-not-found; a machine that already has a binary at that place is left alone"
  "command|lens-settings|tools/agent-environment/lens-config.sh||the machine's own pi-lens settings: runners off for want of a binary here, and back on the day a binary appears"
  "command|pi-packages|tools/agent-environment/pi-packages.sh||the pi packages a session of this project is built on, declared through the pi CLI so a pi update does not quietly lose them"
)

# Where a program the machine built by hand is looked for, in the order a person would look.
program_candidates() {
  local name="$1"
  local gopath=""
  if command -v go >/dev/null 2>&1; then gopath="$(go env GOPATH 2>/dev/null || true)"; fi
  local dirs=()
  [[ -n "${gopath}" ]] && dirs+=("${gopath}/bin")
  dirs+=("${HOME}/go/bin" "/usr/local/go/bin" "/usr/local/bin")
  for d in "${dirs[@]}"; do
    [[ -n "${d}" && -x "${d}/${name}" ]] && printf '%s\n' "${d}/${name}"
  done
  return 0
}

state_of() {
  local kind="$1" src="$2" dest="$3"
  if [[ ! -e "${dest}" && ! -L "${dest}" ]]; then
    echo missing
    return 0
  fi
  if [[ "${kind}" == "link" ]]; then
    if [[ ! -L "${dest}" ]]; then
      echo unowned
    elif [[ "$(readlink -f "${dest}")" == "$(readlink -f "${src}")" ]]; then
      echo installed
    else
      echo differs
    fi
    return 0
  fi
  if [[ "${kind}" == "build" ]]; then
    # A built binary carries no marker of who wrote it, and nothing here overwrites one that exists: the part is
    # declared because a session needs *a* Go language server at that path, and whose build it was is not a fact
    # this layer can read. Absence is the only state this verb can act on.
    echo installed
    return 0
  fi
  if ! grep -q "${MARKER}" "${dest}" 2>/dev/null; then
    echo unowned
  elif cmp -s "${src}" "${dest}"; then
    echo installed
  else
    echo differs
  fi
}

# Row 1.1 of the-agent-home-rules-file-has-no-source-in-any-repository: a record line whose source checkout is
# gone names an install this machine cannot rebuild, cannot edit, and cannot attribute a defect to, and the
# installed-surface reading repeats the fact on every question a run asks. The prune drops those lines and names
# each one it drops; a line whose source exists is kept. PIBOT_PRUNE_RECORD_ONLY=1 stops after the prune, which
# is what the test runs so the prune is exercised without installing anything.
prune_record() {
  local record="${RECORD}"
  [[ -f "${record}" ]] || return 0
  local tmp="${record}.tmp.$$"
  local dest sha src kept=0
  : > "${tmp}"
  while IFS=$'\t' read -r dest sha src; do
    [[ -z "${dest}" ]] && continue
    if [[ -n "${src}" && ! -e "${src}" ]]; then
      echo "pruned install record: ${dest} (source gone: ${src})"
      continue
    fi
    printf '%s\t%s\t%s\n' "${dest}" "${sha}" "${src}" >> "${tmp}"
    kept=$((kept + 1))
  done < "${record}"
  mv "${tmp}" "${record}"
  echo "install record at ${record}: ${kept} line(s) kept"
}
prune_record
if [[ "${PIBOT_PRUNE_RECORD_ONLY:-0}" == "1" ]]; then
  exit 0
fi

broken=0

for part in "${PARTS[@]}"; do
  IFS='|' read -r kind name rel dest purpose <<<"${part}"

  if [[ "${kind}" == "command" ]]; then
    step="${REPO_DIR}/${rel}"
    if [[ ! -f "${step}" ]]; then
      echo "ERROR: the repository declares ${rel} and does not hold it" >&2
      broken=$((broken + 1))
      continue
    fi
    # Run through the interpreter the shebang names rather than through the bit. A clone checks a file out at
    # whatever mode the repository recorded, and a working tree on a FUSE mount - which is what this repository
    # sits on - reports every file executable whatever the index says. Both of those make the bit a thing to
    # work around rather than a thing to trust, and the failure was measured: the rehearsal of a second machine
    # died on `permission denied` because the tree it cloned carried no bit at all.
    if output="$(bash "${step}" "${VERB}" 2>&1)"; then rc=0; else rc=$?; fi
    printf '%s\n' "${output}"
    if [[ ${rc} -ne 0 ]]; then
      broken=$((broken + 1))
    fi
    continue
  fi

  if [[ "${kind}" == "file" ]]; then
    src="${REPO_DIR}/${rel}"
    if [[ ! -f "${src}" ]]; then
      echo "ERROR: the repository declares ${rel} and does not hold it" >&2
      broken=$((broken + 1))
      continue
    fi
  else
    # Look for a program the machine already built, in the order a person would look. A `build` part is searched
    # by the name its package ends with (`golang.org/x/tools/gopls@v0.24.0` is looked for as `gopls`), because a
    # machine that built the Go language server by hand should be linked to what it built, not made to build our
    # pin beside it; the pin governs only the case where nothing was built at all.
    #
    # A `link` part with no candidate is drift and says so; a `build` part with no candidate is work, and the
    # branch below does it.
    #
    # No `| head -1` on the candidate read: a pipe closed early kills the writer with SIGPIPE, and under
    # `set -o pipefail` that number becomes this script's exit - which is what a fixture machine hit at random
    # until this line said so. A race is not a flake; it is a bug with a scheduler.
    if [[ "${kind}" == "build" ]]; then
      probe="${rel%%@*}"; probe="${probe##*/}"
    else
      probe="${rel}"
    fi
    candidates="$(program_candidates "${probe}")"
    src="${candidates%%$'\n'*}"
    if [[ -z "${src}" && "${kind}" != "build" && ! -L "${dest}" ]]; then
      printf '%-9s %s  (%s; nothing was built by this machine to link - the consequence is named in the line)\n' "missing" "${dest#"${HOME}/"}" "${purpose}"
      broken=$((broken + 1))
      continue
    fi
    src="${src:-${dest}}"
  fi

  state="$(state_of "${kind}" "${src}" "${dest}")"

  if [[ "${VERB}" == "check" ]]; then
    printf '%-9s %s  (%s)\n' "${state}" "${dest#"${HOME}/"}" "${purpose}"
    case "${state}" in
      differs|unowned) broken=$((broken + 1)) ;;
      # A declared program that is not there is drift on any verb, including `check`: the machine is being asked
      # whether it is the machine this repository expects, and a language server that was never built means it
      # is not. The word that says how to fix it is printed on the line above, where the state is reported.
      missing) [[ "${kind}" == "link" || "${kind}" == "build" ]] && broken=$((broken + 1)) || true ;;
    esac
    continue
  fi

  case "${state}" in
    installed)
      printf '%-9s %s  (%s)\n' "${state}" "${dest#"${HOME}/"}" "${purpose}"
      ;;
    missing|differs)
      mkdir -p "$(dirname "${dest}")"
      if [[ "${kind}" == "build" && "${src}" != "${dest}" && -x "${src}" ]]; then
        # The machine built one itself, off every path a session resolves: put it where one will find it, and do
        # not make the machine build our pin beside a program it already owns.
        ln -sfn "${src}" "${dest}"
        version_out="$("${dest}" version 2>&1 | head -1)"
        printf '%-9s %s  <- %s  (%s)\n' "installed" "${dest#"${HOME}/"}" "${src}" "${version_out}"
      elif [[ "${kind}" == "build" ]]; then
        # Nothing on the machine to link, so the version the repository pins is what gets built. The Go toolchain
        # is what this repository is written in and `install.sh` already insists on it, so the build is not a new
        # dependency - only the first download of the module is, and a machine that cannot reach it hears that
        # plainly instead of hearing `missing` forever.
        if ! command -v go >/dev/null 2>&1; then
          printf '%-9s %s  (%s; the go toolchain is not on this machine, and nothing here can build it: %s)\n' "unreachable" "${dest#"${HOME}/"}" "${purpose}" "go install ${rel}"
          broken=$((broken + 1))
          continue
        fi
        if build_out="$(GOBIN="$(dirname "${dest}")" go install "${rel}" 2>&1)"; then
          printf '%-9s %s  <- %s  (%s)\n' "installed" "${dest#"${HOME}/"}" "${rel}" "$("${dest}" version 2>&1 | head -1)"
        else
          printf '%-9s %s  (%s; %s failed: %s)\n' "unreachable" "${dest#"${HOME}/"}" "${purpose}" "go install ${rel}" "$(printf '%s\n' "${build_out}" | tail -1)"
          broken=$((broken + 1))
          continue
        fi
      elif [[ "${kind}" == "link" ]]; then
        ln -sfn "${src}" "${dest}"
        version_out="$("${dest}" version 2>&1 || true)"
        printf '%-9s %s  <- %s  (%s)\n' "installed" "${dest#"${HOME}/"}" "${src}" "${version_out%%$'\n'*}"
      else
        install -m 0644 "${src}" "${dest}"
        printf '%-9s %s  <- %s  (%s)\n' "${state}" "${dest#"${HOME}/"}" "${rel}" "${purpose}"
      fi
      ;;
    unowned)
      if [[ "${FORCE}" == "1" ]]; then
        install -m 0644 "${src}" "${dest}"
        printf '%-9s %s  <- %s  (forced)\n' "replaced" "${dest#"${HOME}/"}" "${rel}"
      else
        printf '%-9s %s  (%s; this installer will not overwrite a file it did not write; --force says it is yours)\n' \
          "${state}" "${dest#"${HOME}/"}" "${purpose}"
        broken=$((broken + 1))
      fi
      ;;
  esac

  # Row 3.1 of agent-tool-surface-rework: the copy is recorded only when the bytes on disk are the bytes of this
  # repository, so the map never claims a provenance it did not write. A `file` part only - and since row 2.1 of
  # the-machine-rules-come-from-the-extension this layer declares no part of that kind, so a run of it writes no
  # record line at all: the branch stands for the day a declared file part returns to the table. a `link` part points at
  # a program this machine built itself, and a `build` part at a version this layer pinned - neither has a source
  # path here to point a fix at, and the answer says so rather than inventing one.
  if [[ "${VERB}" == "install" && "${kind}" == "file" && -f "${dest}" && -f "${src}" ]] && cmp -s "${src}" "${dest}"; then
    record_note "${dest}" "${src}"
  fi
done

if [[ "${VERB}" == "check" ]]; then
  if [[ "${broken}" == "0" ]]; then
    echo "checked: everything declared is installed or absent"
    exit 0
  fi
  echo "checked: ${broken} declared part(s) differ or are unowned"
  exit 1
fi

if [[ "${broken}" != "0" ]]; then
  echo "ERROR: ${broken} declared part(s) could not be installed" >&2
  exit 1
fi
