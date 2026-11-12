#!/usr/bin/env bash
# The environment layer's own path test: a program the machine built but never put on a path, a HOME that is
# not this machine's, and the two answers the installer owes - `installed` with the path it resolved, or
# `missing` with the capability that stops working. Nothing here touches this machine's real HOME.
#
#   bash tools/agent-environment/test/install-path.sh
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
ENV_SH="${REPO}/tools/agent-environment/agent-env.sh"
source "$(dirname "${BASH_SOURCE[0]}")/fixture-machine.sh"
FAILED=0

note() { printf '%s\n' "$*"; }
fail() { printf 'FAIL: %s\n' "$*"; FAILED=$((FAILED + 1)); }

# A machine that built gopls somewhere off every path, and a session that looks for it.
home_with="$(mktemp -d)"
home_without="$(mktemp -d)"
trap 'fixture_cleanup "${home_with}" "${home_without}"' EXIT
mkdir -p "${home_with}/go/bin" "${home_with}/bin"
fixture_pi_machine "${home_with}" "${home_with}/.pi/agent"
cat >"${home_with}/go/bin/gopls" <<'EOF'
#!/usr/bin/env sh
echo "gopls version: test-fixture (not a real gopls)"
EOF
chmod +x "${home_with}/go/bin/gopls"

out="$(HOME="${home_with}" PATH="${home_with}/bin:/usr/bin:/bin" bash "${ENV_SH}" install --agent-dir "${home_with}/.pi/agent" --repo-dir "${REPO}" 2>&1)" && rc=0 || rc=$?

if [[ ${rc} -ne 0 ]]; then fail "a machine that has the program should exit 0, got ${rc}: ${out}"; fi
if ! grep -q 'installed .*\.local/bin/gopls' <<<"${out}"; then fail "the gopls line should say installed: ${out}"; fi
if ! grep -q -- ' <- ' <<<"${out}"; then fail "the line should name the path it resolved: ${out}"; fi
if [[ ! -x "${home_with}/.local/bin/gopls" ]]; then fail "the program is not resolvable after install"; fi
if ! grep -q 'test-fixture' <<<"${out}"; then fail "the line should state the version it found: ${out}"; fi
note "with the program off the path -> installed, resolvable at ${home_with}/.local/bin/gopls"

# The same machine, one lookup away from not having built it at all - and a machine that cannot build it either,
# because a fixture that let the real build run would spend a minute and 377 MB of module cache to learn what one
# line of the report says (which is what it did on 2026-11-12 morning, and the trap could not remove the trees
# afterwards because Go makes its module cache read-only). `fixture_go` with FIXTURE_GO_FAILS is the honest
# stand-in for "this machine cannot produce it": the same exit the layer owes, without the download.
mkdir -p "${home_without}/bin"
fixture_pi_machine "${home_without}" "${home_without}/.pi/agent"
fixture_go "${home_without}"
out2="$(env -u GOPATH -u GOCACHE -u GOMODCACHE -u GOBIN -u GOFLAGS HOME="${home_without}" PATH="${home_without}/bin:/usr/bin:/bin" FIXTURE_GO_FAILS=1 bash "${ENV_SH}" install --agent-dir "${home_without}/.pi/agent" --repo-dir "${REPO}" 2>&1)" && rc2=0 || rc2=$?

if [[ ${rc2} -eq 0 ]]; then fail "a machine that can neither link nor build the program must not exit 0"; fi
if ! grep -q 'unreachable .*gopls' <<<"${out2}"; then fail "the gopls line should say unreachable with the reason: ${out2}"; fi
if ! grep -q 'language server' <<<"${out2}"; then fail "the line should name the capability that stops working: ${out2}"; fi
if [[ -e "${home_without}/.local/bin/gopls" ]]; then fail "nothing should have been written where no program is"; fi
note "without anything to link and no way to build -> unreachable, non-zero exit, the consequence named"

if [[ ${FAILED} -ne 0 ]]; then
  echo "install-path: ${FAILED} check(s) failed"
  exit 1
fi
echo "install-path: both answers are the answers the installer owes"
