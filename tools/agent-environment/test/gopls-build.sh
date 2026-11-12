#!/usr/bin/env bash
# The build verb of the environment layer: a declared program the machine does not have is produced from the
# version the repository pins, and a machine that cannot build it hears that instead of a silent `missing`.
#
# This exists because the part used to be a `link`, and a link needs something already built. On the machine that
# built gopls by hand the declaration was satisfied forever; on a second machine it could never be satisfied at
# all - the rehearsal of 2026-11-11 stopped at `missing .local/bin/gopls ... nothing was built by this machine to
# link` and the exit was 1. A test of that used to be the rehearsal. Now the contract is here, with a toolchain
# that does the part's job and nothing else (`fixture_go`), because the real `go install` of the real language
# server costs a minute and 377 MB of module cache per fixture run - which is what it did the morning the verb
# landed, in two fixtures that were only trying to read a shell verb.
#
#   bash tools/agent-environment/test/gopls-build.sh
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
ENV_SH="${REPO}/tools/agent-environment/agent-env.sh"
source "$(dirname "${BASH_SOURCE[0]}")/fixture-machine.sh"
FAILED=0

fail() { printf 'FAIL: %s\n' "$*"; FAILED=$((FAILED + 1)); }

PIN="golang.org/x/tools/gopls@v0.24.0"

# A machine with pi and its packages, and no Go language server anywhere it would be found.
home="$(mktemp -d)"
trap 'fixture_cleanup "${home}"' EXIT
agent="${home}/.pi/agent"
fixture_pi_machine "${home}" "${agent}"
fixture_go "${home}"
mkdir -p "${home}/.local/bin"

# The scratch of these two homes must be their own. Overriding HOME alone is not enough: a real `go` inherits
# GOPATH, GOCACHE and GOBIN from the environment, and on this machine those point at a warm module cache and a
# warm build cache - which let a fixture that meant to test "this machine cannot build it" quietly build the real
# language server in seconds and report success. The scrub is the test.
run_env() {   # <home> [VAR=value ...] — the layer's step, in a home that owns everything Go writes
  local home="$1"; shift
  env -u GOPATH -u GOCACHE -u GOMODCACHE -u GOBIN -u GOFLAGS HOME="${home}" PATH="${home}/bin:/usr/bin:/bin" "$@"
}

out="$(run_env "${home}" FIXTURE_GO_LOG="${home}/go-install.log" bash "${ENV_SH}" install --repo-dir "${REPO}" --agent-dir "${agent}" 2>&1)" || true
printf '%s\n' "${out}" | grep -q "^installed .*gopls.*<- ${PIN}" \
  || fail "the language server was not reported installed on a machine that lacks it: $(printf '%s\n' "${out}" | grep gopls || echo 'no gopls line at all')"
grep -qx "install ${PIN}" "${home}/go-install.log" \
  || fail "the toolchain was not asked for the pinned version the repository declares. Called with: $(tr '\n' ' ' <"${home}/go-install.log")"
[[ -x "${home}/.local/bin/gopls" ]] || fail "the build did not put an executable where the declaration says it belongs"

# And the same question on a machine that cannot build it - no network, no module, whatever the reason the toolchain
# gives: the answer is a named reason and a non-zero exit, not the quiet `missing` the rehearsal kept producing.
home2="$(mktemp -d)"
trap 'fixture_cleanup "${home2}" "${home}"' EXIT
agent2="${home2}/.pi/agent"
fixture_pi_machine "${home2}" "${agent2}"
fixture_go "${home2}"

set +e
out2="$(run_env "${home2}" FIXTURE_GO_FAILS=1 FIXTURE_GO_LOG="${home2}/go-install.log" bash "${ENV_SH}" install --repo-dir "${REPO}" --agent-dir "${agent2}" 2>&1)"
rc2=$?
set -e
printf '%s\n' "${out2}" | grep -q "^unreachable .*gopls" \
  || fail "a machine that could not build the language server was not told so plainly: $(printf '%s\n' "${out2}" | grep -i gopls || echo 'no gopls line')"
[[ ${rc2} -ne 0 ]] || fail "a declared part that could not be produced did not fail the run (exit ${rc2})"

if [[ ${FAILED} == 0 ]]; then
  echo "gopls-build: the build verb produces the pinned language server, and says what stops it when it cannot"
else
  echo "gopls-build: ${FAILED} failure(s)"
  exit 1
fi
