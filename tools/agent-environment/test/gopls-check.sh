#!/usr/bin/env bash
# Proof that the Go language server answers before the compiler is asked - the half no configuration report
# can carry. Two runs on purpose: a file of this module must come back silent, and a fixture with a deliberate
# type error must be named by the server itself.
#
# The fixture carries its own go.mod for a reason: the repository's `go build ./...` must not descend into a
# file that cannot compile, while gopls still loads it as the module it is.
#
#   bash tools/agent-environment/test/gopls-check.sh
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
FIXTURE_DIR="${REPO}/tools/agent-environment/test/testdata/gotypes"
FAILED=0

fail() { printf 'FAIL: %s\n' "$*"; FAILED=$((FAILED + 1)); }

command -v gopls >/dev/null 2>&1 || { echo "FAIL: gopls is not resolvable - row 2.3 brought it here"; exit 1; }

out="$(cd "${REPO}" && gopls check internal/config/config.go 2>&1)" || true
if [[ -n "${out}" ]]; then
  fail "a clean file of this module should come back silent, and it did not: ${out}"
else
  echo "clean file of this module -> silent, exit 0"
fi

out="$(cd "${FIXTURE_DIR}" && gopls check types.go 2>&1)" || true
if [[ "${out}" != *"cannot use"* || "${out}" != *"undefined: notAThingAnywhere"* ]]; then
  fail "the server should name both defects of the fixture, and it said: ${out}"
else
  echo "fixture with a deliberate defect -> the server names both defects"
  printf '%s\n' "${out}" | sed 's/^/  /'
fi

(cd "${REPO}" && go build ./... >/dev/null 2>&1) || fail "the repository must still build with the fixture in place"
echo "go build ./... with the fixture in place -> clean"

if [[ ${FAILED} -ne 0 ]]; then
  echo "gopls-check: ${FAILED} check(s) failed"
  exit 1
fi
echo "gopls-check: types are read before the compiler is asked"
