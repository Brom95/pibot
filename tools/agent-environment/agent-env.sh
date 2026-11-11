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
#   command a step that reads the machine and writes what the machine implies - a settings file no repository
#           can hold, because it is true on one machine and false on the next, or a declaration list pi itself
#           reconciles
#
# A command part is called with the verb and nothing else: each step finds its own place to work through the
# environment pi and pi-lens already agree on (PI_CODING_AGENT_DIR, PILENS_CONFIG_PATH, PI_LENS_HOME), so a
# reader who moved one of those directories moves the whole layer with it.
declare -a PARTS=(
  "file|AGENTS.md|tools/agent-rules/AGENTS.md|${AGENT_DIR}/AGENTS.md|the machine-wide routing table between the shell and the tools"
  "link|gopls|gopls|${PI_BIN_DIR:-${HOME}/.local/bin}/gopls|the Go language server: without it a session of this repository reads no Go types, and pi-lens says tool-not-found"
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
  if ! grep -q "${MARKER}" "${dest}" 2>/dev/null; then
    echo unowned
  elif cmp -s "${src}" "${dest}"; then
    echo installed
  else
    echo differs
  fi
}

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
    # No `| head -1` here. The candidates are read whole and the first one taken: a pipe closed early kills the
    # writer with SIGPIPE, and under `set -o pipefail` that number becomes this script's exit - which is what a
    # fixture machine hit at random until this line said so. A race is not a flake; it is a bug with a scheduler.
    candidates="$(program_candidates "${rel}")"
    src="${candidates%%$'\n'*}"
    if [[ -z "${src}" && ! -L "${dest}" ]]; then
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
      missing) [[ "${kind}" == "link" ]] && broken=$((broken + 1)) || true ;;
    esac
    continue
  fi

  case "${state}" in
    installed)
      printf '%-9s %s  (%s)\n' "${state}" "${dest#"${HOME}/"}" "${purpose}"
      ;;
    missing|differs)
      mkdir -p "$(dirname "${dest}")"
      if [[ "${kind}" == "link" ]]; then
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
