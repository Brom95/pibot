#!/usr/bin/env bash
# The machine's own pi-lens settings, generated from what this machine has installed.
#
# pi-lens is a third-party extension: MIT, its sources are not in this repository, so everything pibot does
# with it is a settings file. Two kinds of fact reach that file, and they belong in different places:
#
#   what THIS machine has installed   a runner whose binary is absent here costs a dispatch and a failure
#                                     every time one is tried, and the answer changes the moment the reader
#                                     installs a binary - so it is generated, never hand-edited
#   what THIS PROJECT's voice is      a report script that prints by design is not a leftover console.log -
#                                     that rule belongs to the repository and lives in the repository's own
#                                     .pi-lens.json
#
# Which is why a settings file under a project root that lists Python runners is wrong the moment the reader
# opens a Python project: the first kind of fact follows the machine, not the checkout. Re-run this after
# installing a linter and its runner comes back on its own, on every project this machine opens.
#
# The generator owns two keys of the file and nothing else: dispatch.disabledRunners and
# lsp.disabledServers. Every other key, and every other subkey of those two, is the reader's and is written
# back untouched. A file with no marker of ours in it is a stranger: it is named, not overwritten.
#
#   tools/agent-environment/lens-config.sh [install|check] [--config PATH] [--force]

set -euo pipefail

CONFIG="${PILENS_CONFIG_PATH:-${HOME}/.pi-lens/config.json}"
VERB="install"
FORCE=0

for ((i = 1; i <= $#; i++)); do
  arg="${!i}"
  case "${arg}" in
    install|check) VERB="${arg}" ;;
    --config) i=$((i + 1)); CONFIG="${!i}" ;;
    --config=*) CONFIG="${arg#--config=}" ;;
    --force) FORCE=1 ;;
    -h|--help) sed -n '2,26p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "ERROR: unknown argument: ${arg}" >&2; exit 2 ;;
  esac
done

# The runners pi-lens tries by itself because of a file's type - a write or an edit of one file, not a scan of
# the tree - and the binary each one needs. Why it is worth naming them: measured in this machine's log, one
# write of one markdown file under openspec/ cost `Runner markdownlint failed: Error: Runner markdownlint timed
# out after 30000ms` - thirty seconds of a turn spent on a linter this machine does not have, and pibot's work
# is mostly markdown. The same log counts the spawn failures it could not even time out: gopls 15,
# yaml-language-server 10, bash-language-server 9, vscode-json-language-server 8, pyright-langserver 4.
#
# So the probe asks the question pi-lens asks, not the question a shell asks. pi-lens resolves a tool from PATH
# and from the directories it fills itself (~/.pi-lens/bin for release binaries, ~/.pi-lens/pip-tools/bin for
# pip tools), and what it resolves there works: ruff and yamllint live in the venv and run, so this generator
# must not disable them - a PATH-only probe would have disabled three working linters on this machine.
#
# An id pi-lens does not know is dropped by its own schema check (PILENS_CFG_0005, counted by effective_config,
# itemised per tier in its ledger), so this list holds only ids measured accepted: each one appeared in a
# `disabled-by-config` answer of effective_config, or survived a probe of the installed pi-lens 4.4.11 on
# 2026-11-11 without being itemised as config-ignored.
#
# Not in this list, with the measurement that keeps it out: the Python linter. Both `ruff-lint` and `ruff` were
# itemised `config-ignored` (PILENS_CFG_0005) by the installed pi-lens, so naming either would write a line the
# tool drops and leave the reader believing a runner is off when nothing turned it off. ruff is installed in
# this machine's pi-lens venv and runs; a machine without it would dispatch it, and the id to turn it off is
# still unnamed here - re-measure it against `effective_config` before adding a line.
#
# Deliberately absent: the security and project-wide passes (gitleaks, govulncheck, zizmor, trivy-config,
# jscpd, knip, madge, fallow) - those are asked for rather than dispatched per file type, and switching them
# off would cost the reader a capability on projects where he does want it.
MANIFEST=(
  "eslint|eslint"
  "oxlint|oxlint"
  "biome|biome"
  "biome-check-json|biome"
  "basedpyright|basedpyright"
  "mypy|mypy"
  "markdownlint|markdownlint"
  "yamllint|yamllint"
  "hadolint|hadolint"
  "golangci-lint|golangci-lint"
  "rust-clippy|cargo-clippy"
  "rubocop|rubocop"
)

# Language servers whose process pi-lens spawns from PATH. Only the two measured on this machine's log: `bash`
# announced itself with a spawn failure for every shell file, and `deno` is the second server chosen for a
# .mjs file. A server whose binary is present is never named here.
SERVERS=("bash|bash-language-server" "deno|deno")

disabled_runners=()

# The question pi-lens asks. PATH first, then the directories pi-lens fills for itself.
PI_LENS_HOME="${PI_LENS_HOME:-${HOME}/.pi-lens}"
have() {
  local name="$1" dir
  command -v "${name}" >/dev/null 2>&1 && return 0
  for dir in "${PI_LENS_HOME}/bin" "${PI_LENS_HOME}/pip-tools/bin" "${PI_LENS_HOME}/pip-user/bin" "${PI_LENS_HOME}/pipx/bin"; do
    [[ -x "${dir}/${name}" ]] && return 0
  done
  return 1
}

for entry in "${MANIFEST[@]}"; do
  have "${entry##*|}" || disabled_runners+=("${entry%%|*}")
done

disabled_servers=()
for entry in "${SERVERS[@]}"; do
  have "${entry##*|}" || disabled_servers+=("${entry%%|*}")
done

state="$(
  python3 - "${CONFIG}" "${FORCE}" "${VERB}" "${disabled_runners[@]:-}" -- "${disabled_servers[@]:-}" <<'PY'
import json, os, sys

path, force, verb = sys.argv[1], sys.argv[2] == "1", sys.argv[3]
rest = sys.argv[4:]
cut = rest.index("--")
runners = [a for a in rest[:cut] if a]
servers = [a for a in rest[cut + 1:] if a]
MARK = "_pibot"
NOTE = "generated by tools/agent-environment/lens-config.sh - change the generator, not this file"

def emit(doc):
    return json.dumps(doc, indent=2) + "\n"

existing = None
foreign = False
if os.path.exists(path):
    try:
        with open(path, encoding="utf-8") as handle:
            existing = json.load(handle)
    except (OSError, ValueError) as err:
        print(f"unreadable\t{path}\t{type(err).__name__}")
        sys.exit(0)
    if not isinstance(existing, dict):
        print("unreadable\tunwraps to a " + type(existing).__name__)
        sys.exit(0)
    foreign = MARK not in existing
    if foreign and not force:
        print("unowned\tthe file was not written by this generator")
        sys.exit(0)

# --force over a file that is not ours hands it over: from here the file is generated, not merged into what
# stood there, because a merge would keep a stranger's keys we cannot name a reason for.
doc = {} if (existing is None or foreign) else dict(existing)
doc.setdefault("$schema", "https://pi-lens.dev/schema/config.json")
doc[MARK] = NOTE
for key, subkey, value in (("dispatch", "disabledRunners", runners), ("lsp", "disabledServers", servers)):
    block = doc.get(key)
    if not isinstance(block, dict):
        block = {}
    block[subkey] = value
    doc[key] = block

wanted = emit(doc)
current = None
if existing is not None:
    with open(path, encoding="utf-8") as handle:
        current = handle.read()

if current == wanted:
    print("installed")
    sys.exit(0)
if verb == "check":
    print("differs")
    sys.exit(0)
if force or existing is None or MARK in existing:
    os.makedirs(os.path.dirname(os.path.abspath(path)), exist_ok=True)
    with open(path, "w", encoding="utf-8") as handle:
        handle.write(wanted)
    print(("replaced" if existing is not None else "installed"))
    sys.exit(0)
print("unowned\trefused")
PY
)"

word="${state%%$'\t'*}"
detail="${state#*$'\t'}"

case "${word}" in
  installed)
    printf '%-9s %s  (%d runner(s), %d language server(s) off for want of their binary)\n' \
      "installed" "${CONFIG}" "${#disabled_runners[@]}" "${#disabled_servers[@]}"
    ;;
  differs)
    printf '%-9s %s  (not what this machine would generate today: %d runner(s), %d language server(s) belong off)\n' \
      "differs" "${CONFIG}" "${#disabled_runners[@]}" "${#disabled_servers[@]}"
    if [[ "${VERB}" == "check" ]]; then exit 1; fi
    ;;
  replaced)
    printf '%-9s %s  (%d runner(s), %d language server(s) off for want of their binary)\n' \
      "replaced" "${CONFIG}" "${#disabled_runners[@]}" "${#disabled_servers[@]}"
    ;;
  unowned)
    printf '%-9s %s  (%s; --force says the file is yours to give)\n' \
      "${word}" "${CONFIG}" "${detail}"
    exit 1
    ;;
  unreadable)
    printf '%-9s %s  (%s)\n' "unreadable" "${CONFIG}" "${detail}"
    exit 1
    ;;
  *)
    echo "ERROR: the generator answered ${state}" >&2
    exit 1
    ;;
esac

if [[ "${VERB}" == "install" && "${#disabled_runners[@]}" -gt 0 ]]; then
  printf 'off: %s\n' "${disabled_runners[*]}"
  printf 'servers off: %s\n' "${disabled_servers[*]:-none}"
fi
