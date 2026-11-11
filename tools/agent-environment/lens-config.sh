#!/usr/bin/env bash
# The machine's own pi-lens settings, generated from what this machine's pi-lens actually did.
#
# pi-lens is a third-party extension: MIT, its sources are not in this repository, so everything pibot does
# with it is a settings file. Two kinds of fact reach that file, and they belong in different places:
#
#   what this machine's pi-lens failed at   a runner that times out or cannot spawn costs the turn it was
#                                     called on, and the tool's own log says which one, and when
#   what THIS PROJECT's voice is      a report script that prints by design is not a leftover console.log -
#                                     that rule belongs to the repository and lives in the repository's own
#                                     .pi-lens.json
#
# Which is why a settings file under a project root that lists Python runners is wrong the moment the reader
# opens a Python project: the first kind of fact follows the machine, not the checkout.
#
# Why the log, and not "is the binary on the path". An earlier version of this file asked the shell whether a
# binary existed, and turned off eleven runners on the answer. That was wrong twice over, and a write of one
# deliberately broken file proved it: with that file in place, `frozen = 2` on a `const` and two other defects
# in the same file passed without a word, because the checker that reports them - biome - has no binary either,
# and pi-lens reaches it another way and it works. Turned back on, the same write raised three blockers again.
# So the only honest source for "this runner cannot do its work" is the tool saying so itself:
#
#   {"message":"Runner markdownlint failed: Error: Runner markdownlint timed out after 30000ms",...}
#
# One such line is worth thirty seconds of a turn, which is why one line is enough to act on. The setting lifts
# itself: the log is read over a window (PIBOT_LENS_WINDOW_DAYS, seven days by default), so a runner the reader
# fixed by installing its binary comes back when the old lines fall out of the window, without anyone editing
# a settings file.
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
    -h|--help) sed -n '2,34p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "ERROR: unknown argument: ${arg}" >&2; exit 2 ;;
  esac
done

PI_LENS_HOME="${PI_LENS_HOME:-${HOME}/.pi-lens}"
WINDOW_DAYS="${PIBOT_LENS_WINDOW_DAYS:-7}"

# Every id the installed pi-lens accepts in dispatch.disabledRunners: each one survived a probe of the
# installed pi-lens 4.4.11 on 2026-11-11 without being itemised `config-ignored` (PILENS_CFG_0005), or answered
# `disabled-by-config` in effective_config. The log decides which of them to turn off; this list decides which
# of them can be named at all, because an id pi-lens does not know is dropped, silently for the reader and
# expensively for the next reader who believes the line.
#
# Measured NOT accepted, and so never to be added here: ruff, ruff-lint, deno, prettier, shellcheck, fallow,
# pyright - each was itemised as dropped.
ACCEPTED=(
  eslint oxlint biome biome-check-json basedpyright mypy markdownlint yamllint hadolint
  golangci-lint rust-clippy rubocop zizmor gitleaks govulncheck trivy-config jscpd knip madge
)

# Language servers whose process pi-lens spawns from PATH, and the binary it spawns. Only the two this
# machine's log named with a spawn failure classified `tool-not-found` - `bash-language-server` nine times,
# `deno` beside it. The log also names yaml-language-server (10), vscode-json-language-server (8) and
# pyright-langserver (4), and no id is written for them here, because a server id that does not match what
# pi-lens calls its server would turn off a working thing; mapping those three is a measurement still owed.
#
# A server is asked of the path, not of the log, and the difference is real: pi-lens reaches a runner through
# package managers as well, but a server only spawns. gopls is the proof - fifteen `tool-not-found` lines while
# it sat in ~/go/bin, and the answer names the `go` server `selected` after it was put on the path.
SERVERS=("bash|bash-language-server" "deno|deno")

have() {
  local name="$1" dir
  command -v "${name}" >/dev/null 2>&1 && return 0
  for dir in "${PI_LENS_HOME}/bin" "${PI_LENS_HOME}/pip-tools/bin" "${PI_LENS_HOME}/pip-user/bin" "${PI_LENS_HOME}/pipx/bin"; do
    [[ -x "${dir}/${name}" ]] && return 0
  done
  return 1
}

disabled_servers=()
for entry in "${SERVERS[@]}"; do
  have "${entry##*|}" || disabled_servers+=("${entry%%|*}")
done

disabled_runners=()
while IFS= read -r id; do
  [[ -z "${id}" ]] && continue
  for accepted in "${ACCEPTED[@]}"; do
    [[ "${id}" == "${accepted}" ]] && disabled_runners+=("${id}") && break
  done
done < <(
  python3 - "${PI_LENS_HOME}" "${WINDOW_DAYS}" <<'PY'
import glob, json, os, re, sys
from datetime import datetime, timedelta, timezone

home, days = sys.argv[1], int(sys.argv[2])
cutoff = datetime.now(timezone.utc) - timedelta(days=days)
pattern = re.compile(r"Runner ([a-z][a-z0-9._-]*) (?:failed|timed out)")

files = sorted(glob.glob(os.path.join(home, "*.log"))) + sorted(glob.glob(os.path.join(home, "logs", "*.jsonl")))
newest = {}
for path in files:
    try:
        handle = open(path, encoding="utf-8", errors="replace")
    except OSError:
        continue
    with handle:
        for line in handle:
            if '"Runner ' not in line and "Runner " not in line:
                continue
            ts = None
            try:
                record = json.loads(line)
                message = record.get("message") or ""
                ts = record.get("ts")
            except ValueError:
                message = line
                found = re.search(r'"ts":"([^"]+)"', line)
                ts = found.group(1) if found else None
            match = pattern.search(str(message))
            if not match:
                continue
            try:
                when = datetime.fromisoformat(str(ts).replace("Z", "+00:00"))
            except (TypeError, ValueError):
                continue
            if when.tzinfo is None:
                when = when.replace(tzinfo=timezone.utc)
            if when < cutoff:
                continue
            runner = match.group(1)
            if runner not in newest or when > newest[runner]:
                newest[runner] = when

for runner in sorted(newest):
    print(runner)
PY
)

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
    printf '%-9s %s  (%d runner(s) the tool itself named as failed within %s day(s); %d language server(s) off for want of their binary)\n' \
      "installed" "${CONFIG}" "${#disabled_runners[@]}" "${WINDOW_DAYS}" "${#disabled_servers[@]}"
    ;;
  differs)
    printf '%-9s %s  (not what this machine would generate today: %d runner(s), %d language server(s) belong off)\n' \
      "differs" "${CONFIG}" "${#disabled_runners[@]}" "${#disabled_servers[@]}"
    if [[ "${VERB}" == "check" ]]; then exit 1; fi
    ;;
  replaced)
    printf '%-9s %s  (%d runner(s) the tool itself named as failed within %s day(s); %d language server(s) off for want of their binary)\n' \
      "replaced" "${CONFIG}" "${#disabled_runners[@]}" "${WINDOW_DAYS}" "${#disabled_servers[@]}"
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
  printf 'off, because pi-lens itself said so: %s\n' "${disabled_runners[*]}"
fi

if [[ "${VERB}" == "install" && "${#disabled_servers[@]}" -gt 0 ]]; then
  printf 'servers off, because their process is not on this machine: %s\n' "${disabled_servers[*]}"
fi
