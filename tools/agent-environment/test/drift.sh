#!/usr/bin/env bash
# The four words the environment layer is allowed to use, shown one at a time on a machine that is not this
# one: a fixture that was only ever installed, a hand-edited copy, a part taken away, a file the repository
# never wrote. The checker writes nothing and its exit says whether the machine matches the repository.
#
#   bash tools/agent-environment/test/drift.sh
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
ENV_SH="${REPO}/tools/agent-environment/agent-env.sh"
source "$(dirname "${BASH_SOURCE[0]}")/fixture-machine.sh"
FAILED=0

fail() { printf 'FAIL: %s\n' "$*"; FAILED=$((FAILED + 1)); }
home="$(mktemp -d)"
trap 'fixture_cleanup "${home}"' EXIT
agent="${home}/.pi/agent"

# A machine with the program the environment layer declares, so the only thing under test is the file.
mkdir -p "${home}/go/bin" "${home}/bin"
fixture_pi_machine "${home}" "${agent}"
printf '#!/bin/sh\necho "gopls version: fixture"\n' >"${home}/go/bin/gopls"
chmod +x "${home}/go/bin/gopls"
run() { HOME="${home}" PATH="${home}/bin:/usr/bin:/bin" bash "$@"; }
inst() { run "${ENV_SH}" install --agent-dir "${agent}" --repo-dir "${REPO}" 2>&1; }
chk() { run "${ENV_SH}" check --agent-dir "${agent}" --repo-dir "${REPO}" 2>&1; }

# 1. only ever installed: every line says installed, exit 0.
out="$(inst)" && rc=0 || rc=$?
[[ ${rc} -eq 0 ]] || fail "a fresh install should exit 0, got ${rc}: ${out}"
out="$(chk)" && rc=0 || rc=$?
if [[ ${rc} -ne 0 ]]; then fail "a machine that matches should exit 0: ${out}"; fi
if [[ $(grep -c '^installed' <<<"${out}") -lt 1 ]]; then fail "expected an installed line: ${out}"; fi
if grep -qE '^(differs|missing|unowned)' <<<"${out}"; then fail "a matching machine should report nothing else: ${out}"; fi
echo "1. only ever installed -> all installed, exit 0"

# 2. a hand-edited copy: differs, and the check does not exit 0.
printf '\n## A rule written on this machine only\n' >>"${agent}/AGENTS.md"
out="$(chk)" && rc=0 || rc=$?
if [[ ${rc} -eq 0 ]]; then fail "a hand-edited copy must not exit 0"; fi
if ! grep -qE '^differs .*AGENTS\.md' <<<"${out}"; then fail "the hand-edit should be named as differs: ${out}"; fi
echo "2. hand-edited copy -> differs, exit non-zero"

# 3. a part taken away: missing is the word, and a check does not call that a failure.
rm "${agent}/AGENTS.md"
out="$(chk)" && rc=0 || rc=$?
if [[ ${rc} -ne 0 ]]; then fail "a missing part is a step of install away, not a failure: ${out}"; fi
if ! grep -qE '^missing .*AGENTS\.md' <<<"${out}"; then fail "the absent file should be named as missing: ${out}"; fi
echo "3. part removed -> missing, exit 0"

# 4. a file the repository never wrote: unowned, non-zero, and untouched.
printf '# somebody else wrote this here\n' >"${agent}/AGENTS.md"
out="$(chk)" && rc=0 || rc=$?
if [[ ${rc} -eq 0 ]]; then fail "a foreign file must not exit 0"; fi
if ! grep -qE '^unowned .*AGENTS\.md' <<<"${out}"; then fail "the stranger should be named as unowned: ${out}"; fi
if ! grep -q 'somebody else wrote this' <<<"$(cat "${agent}/AGENTS.md")"; then fail "check must not rewrite a foreign file"; fi
out="$(inst)" && rc=0 || rc=$?
if [[ ${rc} -eq 0 ]]; then fail "install must refuse a foreign file without --force"; fi
if ! grep -q 'somebody else wrote this' "${agent}/AGENTS.md"; then fail "install overwrote a file it did not write"; fi
echo "4. foreign file -> unowned, refused, still there"

if [[ ${FAILED} -ne 0 ]]; then
  echo "drift: ${FAILED} check(s) failed"
  exit 1
fi
echo "drift: all four words answer on a fixture machine"
