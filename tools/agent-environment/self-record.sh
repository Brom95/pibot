#!/usr/bin/env bash
# Where this machine keeps the pibot checkout, written where any session can find it.
#
# The review phase runs after work in *any* project, and the first thing it needs is the repository whose
# measurement scripts it is going to run: `node tools/measure/bash-census.mjs` answers nothing in a checkout of
# somebody else's product. Until this file existed the session had to guess the path or be told, and a guess
# written into a skill is a fact that stops being true on the second machine - which is the exact failure the
# environment layer was built to prevent.
#
# The record carries the commit as well as the path, because a session that measures the machine should know
# whether the code it is reading is the code the machine is running: a checkout a hundred commits behind its
# installed extensions produces numbers about a product that is not there.
#
#   bash tools/agent-environment/self-record.sh check|install
set -euo pipefail

REPO_DIR="${REPO_DIR:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
AGENT_DIR="${PI_CODING_AGENT_DIR:-${HOME}/.pi/agent}"
# NOT `${AGENT_DIR}/pibot.json`, and the reason is the kind that costs a machine its secrets: that path is this
# product's own configuration - `internal/config/config.go` reads the bot's token and the reader's user id out of
# it. The first run of this step reached the same path and was refused by the ownership rule ("unowned, somebody
# else wrote this file"), which is the only reason a file holding a Telegram token survived the evening this was
# written. A name collision with the product's own config is not a style problem, so the record lives in a
# directory of its own and a test below keeps it out of the config's path forever.
DEST="${AGENT_DIR}/pibot/install.json"
MARKER="pibot:tools/agent-environment"
VERB="${1:-check}"

want() {
  local commit
  commit="$(git -C "${REPO_DIR}" rev-parse --short HEAD 2>/dev/null || echo unknown)"
  printf '{\n  "repo": "%s",\n  "commit": "%s",\n  "recorded_by": "%s"\n}\n' "${REPO_DIR}" "${commit}" "${MARKER}"
}

state_of() {
  if [[ ! -f "${DEST}" ]]; then
    echo missing
  elif ! grep -q "${MARKER}" "${DEST}" 2>/dev/null; then
    echo unowned
  elif [[ "$(cat "${DEST}")" == "$(want)" ]]; then
    echo installed
  else
    echo differs
  fi
}

# The path a session reads this from, in the words a session looks for it in: not the absolute path of a
# repository, which is different on every machine, but the place the agent's own directory always is.
purpose="where the review phase finds the pibot checkout whose measurement scripts it runs (${DEST#"${HOME}/"})"

state="$(state_of)"

if [[ "${VERB}" == "check" ]]; then
  printf '%-9s %s  (%s)\n' "${state}" "${DEST#"${HOME}/"}" "${purpose}"
  case "${state}" in
    differs|unowned|missing) echo "checked: the record of where pibot lives is not what this checkout would write" >&2; exit 1 ;;
  esac
  exit 0
fi

case "${state}" in
  installed)
    printf '%-9s %s  (%s)\n' "installed" "${DEST#"${HOME}/"}" "${purpose}"
    ;;
  missing|differs)
    mkdir -p "$(dirname "${DEST}")"
    want >"${DEST}"
    printf '%-9s %s  <- %s  (%s)\n' "installed" "${DEST#"${HOME}/"}" "${REPO_DIR}" "$(sed -n 's/.*"commit": "\([^"]*\)".*/\1/p' "${DEST}")"
    ;;
  unowned)
    printf '%-9s %s  (%s; somebody else wrote this file and this installer will not overwrite it)\n' "unowned" "${DEST#"${HOME}/"}" "${purpose}"
    exit 1
    ;;
esac
