#!/usr/bin/env bash
# The three answers a missing `settings.json` is allowed to have - and the row this settles is 9.2 of
# `the-tool-surface-pays-for-itself`, which found that only two of them existed.
#
# pi owns this file. The repository reads it to reconcile the packages a session of this project is built on, and
# on a machine where pi has never run there is nothing to read: the rehearsal of 2026-11-11 printed
# `missing /tmp/.../settings.json (pi has not written its personal settings yet; run pi once)` and exited 1, which
# made a clean first deployment look like a broken one - while on a machine that has run pi, the same absence *is*
# a broken one, because pi wrote that file and it is gone. Two states, one word, one exit code, and the rehearsal
# could not tell them apart.
#
# The marker for "pi has been here" is the directory pi writes its transcripts into: it is pi's own doing, it is
# what the census of tool use reads, and it appears the first time pi runs in a home.
#
#   bash tools/agent-environment/test/pi-settings-state.sh
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
STEP="${REPO}/tools/agent-environment/pi-packages.sh"
source "$(dirname "${BASH_SOURCE[0]}")/fixture-machine.sh"
FAILED=0

fail() { printf 'FAIL: %s\n' "$*"; FAILED=$((FAILED + 1)); }

homes=()
answer() {   # <home> <agent> — runs the step and prints "rc|output"
  local home="$1" agent="$2" out rc
  set +e
  out="$(HOME="${home}" PATH="${home}/bin:/usr/bin:/bin" bash "${STEP}" check 2>&1)"
  rc=$?
  set -e
  printf '%s|%s' "${rc}" "${out}"
}

# 1. A machine pi has never run on: nothing to reconcile, and the first deployment is not a failure.
home_new="$(mktemp -d)"; homes+=("${home_new}")
fixture_go "${home_new}"
mkdir -p "${home_new}/bin"; printf '#!/bin/sh\nexit 0\n' >"${home_new}/bin/pi"; chmod +x "${home_new}/bin/pi"
mkdir -p "${home_new}/.pi/agent"
bundle="$(answer "${home_new}" "${home_new}/.pi/agent")"
[[ "${bundle%%|*}" == "0" ]] || fail "a machine pi has never run on failed the run: exit ${bundle%%|*}"
printf '%s' "${bundle}" | grep -q "deferred .*settings.json" \
  || fail "the first-run state was not named. The step said: ${bundle#*|}"

# 2. A machine pi HAS run on, whose settings file is gone: the same absence, now a defect.
home_run="$(mktemp -d)"; homes+=("${home_run}")
fixture_go "${home_run}"
mkdir -p "${home_run}/bin"; printf '#!/bin/sh\nexit 0\n' >"${home_run}/bin/pi"; chmod +x "${home_run}/bin/pi"
mkdir -p "${home_run}/.pi/agent/sessions/--home-${home_run#*/}--"
bundle="$(answer "${home_run}" "${home_run}/.pi/agent")"
[[ "${bundle%%|*}" != "0" ]] || fail "a machine that has run pi, missing its settings, exited 0 - the two states still wear one word"
printf '%s' "${bundle}" | grep -q "missing .*settings.json" \
  || fail "the second state was not named as missing. The step said: ${bundle#*|}"

# 3. Where the file exists, both machines agree - and agree on the packages, which is the answer the row exists
#    to protect. `fixture_pi_machine` writes the settings and the fetched packages exactly as pi leaves them.
for home in "${home_new}" "${home_run}"; do
  fixture_pi_machine "${home}" "${home}/.pi/agent"
done
first="$(answer "${home_new}" "${home_new}/.pi/agent")"
second="$(answer "${home_run}" "${home_run}/.pi/agent")"
[[ "${first%%|*}" == "0" && "${second%%|*}" == "0" ]] || fail "the same machine, differing only by a transcript directory, did not agree once pi's file was present: ${first%%|*} vs ${second%%|*}"
for home in "${home_new}" "${home_run}"; do
  bundle="$(answer "${home}" "${home}/.pi/agent")"
  printf '%s' "${bundle}" | grep -q "installed .*pi-lens" \
    || fail "with the settings present, the step did not confirm the packages it declares for ${home}: ${bundle#*|}"
done

if [[ ${FAILED} == 0 ]]; then
  echo "pi-settings-state: never-run is deferred and exits 0, a machine that ran is missing and exits non-zero, and the two agree the moment pi's file exists"
else
  echo "pi-settings-state: ${FAILED} failure(s)"
  exit 1
fi
