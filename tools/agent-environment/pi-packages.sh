#!/usr/bin/env bash
# The pi packages this repository's sessions assume, brought up by the same installer as everything else.
#
# A pi package is not a file in a home directory: it is a declaration in the personal settings plus a copy pi
# keeps in its own npm directory, and pi reconciles those on every start and on `pi update --extensions`. That
# is why an extension installed by hand with `npm install` into the npm directory is a worse state than an
# absent one: it is loaded today, it is not in the declaration list, and nothing reconciles or updates it. The
# word for that state here is `undeclared`, and the fix is the same command the reader would run himself.
#
#   tools/agent-environment/pi-packages.sh [install|check] [--agent-dir DIR]
#
# check reads and writes nothing. install declares and installs what is missing - it never removes, never
# pins, and never updates a package that is already there.

set -euo pipefail

AGENT_DIR="${PI_CODING_AGENT_DIR:-${HOME}/.pi/agent}"
VERB="install"

for ((i = 1; i <= $#; i++)); do
  arg="${!i}"
  case "${arg}" in
    install|check) VERB="${arg}" ;;
    --agent-dir) i=$((i + 1)); AGENT_DIR="${!i}" ;;
    --agent-dir=*) AGENT_DIR="${arg#--agent-dir=}" ;;
    -h|--help) sed -n '2,15p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "ERROR: unknown argument: ${arg}" >&2; exit 2 ;;
  esac
done

SETTINGS="${AGENT_DIR}/settings.json"
NPM_DIR="${AGENT_DIR}/npm/node_modules"

# The packages a session of this repository is built on, the source pi installs them from, and what a session
# loses without them. Every line here was read off a real session's tool list, not off a wishlist: a package no
# session of this project calls is not this repository's to declare. Two packages sit in this machine's npm
# directory and are deliberately not here, and that is the measurement rather than an oversight:
# `ask_user_question` is registered by pibot's own `user-ask` extension, so the third-party questionnaire is
# not what a session of this project uses; and `@oh-my-pi/pi-mnemopi` declares no `pi` key at all - its own
# package description calls it a memory engine for omp agents, another program on this machine.
MANIFEST=(
  "pi-lens|npm:pi-lens|the code-intelligence tools - symbol_search, module_report, lens_diagnostics, the language servers - and every code question goes back to grep through bash"
  "@sting8k/pi-vcc|npm:@sting8k/pi-vcc|session compaction and vcc_recall, so a long session loses its earlier work instead of summarising it"
  "pi-unsloth-webtools|npm:pi-unsloth-webtools|web_search and web_fetch, so a session cannot look up anything outside the checkout"
)

if ! command -v pi >/dev/null 2>&1; then
  printf '%-9s %s  (%s)\n' "missing" "the pi CLI itself" "nothing here can be declared or installed: install pi, then run this again"
  exit 1
fi

if [[ ! -f "${SETTINGS}" ]]; then
  # Two states wore one word, and the rehearsal of a second machine showed that only one of them is a defect: a
  # machine where pi has never run has no personal settings to read, while a machine that has run them - a session
  # directory is pi's own doing, so its presence is pi saying it got here - lost a file it should have kept.
  #
  # The rehearsal hit the first state and was reported as the second: `install.sh --rehearse` in a temporary HOME
  # where pi had never run printed `missing` and exited 1, and the row that proves a clean machine can be brought
  # up from this repository had to stop for it. So the state that pi itself resolves is named, carries the one
  # command that resolves it, and does not fail a run over a file whose owner has not been here yet.
  if [[ ! -d "${AGENT_DIR}/sessions" ]]; then
    printf '%-9s %s  (%s)\n' "deferred" "${SETTINGS}" "pi writes this itself, and no session has run on this machine yet - the sessions would be under ${AGENT_DIR}/sessions; run pi once, and this step reads what it wrote"
    exit 0
  fi
  printf '%-9s %s  (%s)\n' "missing" "${SETTINGS}" "pi has run here - ${AGENT_DIR}/sessions holds its transcripts - and its personal settings are not there; run pi once to have pi write them again"
  exit 1
fi

declared="$(python3 - "${SETTINGS}" <<'PY'
import json, sys
try:
    with open(sys.argv[1], encoding="utf-8") as handle:
        doc = json.load(handle)
except (OSError, ValueError):
    print("unreadable")
    sys.exit(0)
for entry in doc.get("packages") or []:
    print(entry if isinstance(entry, str) else entry.get("source", ""))
PY
)"

if [[ "${declared}" == "unreadable" ]]; then
  printf '%-9s %s  (%s)\n' "unreadable" "${SETTINGS}" "pi's own settings file does not parse; nothing is changed until it does"
  exit 1
fi

broken=0
for entry in "${MANIFEST[@]}"; do
  IFS='|' read -r name source consequence <<<"${entry}"
  if is_declared="$(grep -Fxc "${source}" <<<"${declared}" 2>/dev/null)" && [[ "${is_declared}" != "0" ]]; then
    state="declared"
  else
    state="absent"
  fi

  version=""
  if [[ -f "${NPM_DIR}/${name}/package.json" ]]; then
    version="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["version"])' "${NPM_DIR}/${name}/package.json" 2>/dev/null || echo "present")"
  fi

  if [[ "${state}" == "declared" && -n "${version}" ]]; then
    printf '%-9s %s %s  (%s)\n' "installed" "${source}" "${version}" "declared in ${SETTINGS}"
    continue
  fi

  if [[ "${state}" == "declared" ]]; then
    # Declared but not in the npm directory: pi installs it at the next start or /reload, which is the answer
    # for a package the reader removed on purpose, and a lie for one whose install is failing.
    printf '%-9s %s  (declared, no copy in the npm directory; %s)\n' "unfetched" "${source}" "${consequence}"
    broken=$((broken + 1))
    continue
  fi

  if [[ -n "${version}" ]]; then
    # The worse state: loaded today because something once put a copy in the npm directory, and absent from the
    # declaration list, so pi neither reconciles nor updates nor reports it.
    printf '%-9s %s %s  (a copy sits in the npm directory with no declaration in %s; %s)\n' \
      "undeclared" "${source}" "${version}" "${SETTINGS}" "${consequence}"
    broken=$((broken + 1))
    if [[ "${VERB}" == "check" ]]; then continue; fi
  else
    printf '%-9s %s  (%s; pi install %s)\n' "missing" "${source}" "${consequence}" "${source}"
    # A package simply not there is a `pi install` away, which is what install is for; the words for a
    # machine that cannot bring it up at all are `unreachable` below, and those are a drift.
    if [[ "${VERB}" == "check" ]]; then continue; fi
    broken=$((broken + 1))
  fi

  if out="$(pi install "${source}" 2>&1)"; then
    new_version="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["version"])' "${NPM_DIR}/${name}/package.json" 2>/dev/null || echo "installed")"
    printf '%-9s %s %s  (%s)\n' "installed" "${source}" "${new_version}" "declared through the pi CLI"
    broken=$((broken - 1))
  else
    printf '%-9s %s  (pi install %s failed: %s)\n' "unreachable" "${source}" "${source}" "$(tail -n 1 <<<"${out}")"
  fi
done

# A pi extension that sits in the npm directory while nothing declares it: pi loads what it declares, so this
# one is neither loaded nor reconciled nor updated, and `pi update --extensions` will not even mention it. Not
# this repository's to remove and not its to keep - the line names both ways out, and the exit stays quiet,
# because a package no session of this project calls is not a drift of this project's.
extras="$(
  python3 - "${NPM_DIR}" "${declared}" "${MANIFEST[@]%%|*}" <<'PY'
import json, os, sys

npm = sys.argv[1]
declared_raw = sys.argv[2]
manifest = set(sys.argv[3:])
declared = {line.strip().split("npm:", 1)[-1] for line in declared_raw.splitlines() if line.strip()}

found = []
for entry in sorted(os.listdir(npm)) if os.path.isdir(npm) else []:
    path = os.path.join(npm, entry)
    if not os.path.isdir(path):
        continue
    if entry.startswith("@"):
        candidates = [(f"{entry}/{sub}", os.path.join(path, sub)) for sub in sorted(os.listdir(path))]
    else:
        candidates = [(entry, path)]
    for name, directory in candidates:
        manifest_path = os.path.join(directory, "package.json")
        if not os.path.isfile(manifest_path):
            continue
        try:
            with open(manifest_path, encoding="utf-8") as handle:
                doc = json.load(handle)
        except (OSError, ValueError):
            continue
        if not doc.get("pi"):
            continue  # not a pi extension at all: another program's dependency, none of this step's business
        if name in manifest or name in declared:
            continue
        found.append(f"{name}|{doc.get('version', '?')}")
print("\n".join(found))
PY
)"

if [[ -n "${extras}" ]]; then
  while IFS='|' read -r name version; do
    if [[ -z "${name}" ]]; then
      continue
    fi
    printf '%-9s %s %s  (a pi extension in the npm directory that nothing declares, loads, or updates; this repository does not assume it - pi install npm:%s would declare it)\n' \
      "extra" "npm:${name}" "${version}" "${name}"
  done <<<"${extras}"
fi

if [[ "${VERB}" == "check" ]]; then
  if [[ "${broken}" == "0" ]]; then
    echo "checked: every package a session of this repository assumes is declared and fetched"
    exit 0
  fi
  echo "checked: ${broken} assumed package(s) are missing, undeclared, or unfetched"
  exit 1
fi

if [[ "${broken}" != "0" ]]; then
  echo "ERROR: ${broken} assumed package(s) could not be brought up" >&2
  exit 1
fi
