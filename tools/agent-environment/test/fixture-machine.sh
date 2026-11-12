#!/usr/bin/env bash
# The parts of a fixture machine the environment layer's own steps look for, so a test of one step does not
# fail on another step's honest report. Sourced, not run.
#
#   source tools/agent-environment/test/fixture-machine.sh
#   fixture_pi_machine "${home}" "${home}/.pi/agent"
#
# What it writes is what install.sh leaves behind on a machine that already ran: a `pi` on the path the fixture
# uses, and a pi that has already declared and fetched the packages a session of this repository is built on.

fixture_pi_machine() {
  local home="$1" agent="$2"
  local packages=("pi-lens" "@sting8k/pi-vcc" "pi-unsloth-webtools")

  mkdir -p "${home}/bin" "${agent}"
  printf '#!/bin/sh\nexit 0\n' >"${home}/bin/pi"
  chmod +x "${home}/bin/pi"

  printf '{\n  "packages": ["npm:pi-lens", "npm:@sting8k/pi-vcc", "npm:pi-unsloth-webtools"]\n}\n' >"${agent}/settings.json"
  for name in "${packages[@]}"; do
    mkdir -p "${agent}/npm/node_modules/${name}"
    printf '{"name": "%s", "version": "fixture", "pi": {"extensions": ["./i.js"]}}\n' "${name}" \
      >"${agent}/npm/node_modules/${name}/package.json"
  done
}

# A Go toolchain for a fixture machine, and no more.
#
# The environment layer declares one build part - the Go language server, produced by `go install` on a machine
# that lacks it - and a fixture that lets that run for real spends a minute and 377 MB of module cache to learn
# what a shell verb did. Measured on 2026-11-12, the morning the build verb landed: the drift fixture and the
# install-path fixture each pulled `golang.org/x/tools` and its `honnef.co/go/tools` dependency into their own
# temporary GOPATH, and the traps then failed to remove the trees, because Go makes its module cache read-only
# and `rm -rf` does not argue with that.
#
# So a fixture that is testing the layer gets a `go` that does the part's contract and nothing else: it honours
# GOBIN, produces an executable that answers `version` the way the language server does, and records the arguments
# it was called with so a test can hold the build to the pin the repository declares.
fixture_go() {
  local home="$1"
  mkdir -p "${home}/bin"
  cat >"${home}/bin/go" <<'GOGO'
#!/usr/bin/env sh
# The two shapes the environment layer asks of a toolchain: a version to report, and an install to perform.
if [ "$1" = "env" ]; then echo "${HOME}/go"; exit 0; fi
if [ "$1" = "install" ]; then
  printf '%s\n' "$*" >> "${FIXTURE_GO_LOG:-${HOME}/go-install.log}"
  name=$(printf '%s' "${2%%@*}" | sed 's|.*/||')
  if [ -n "${FIXTURE_GO_FAILS:-}" ]; then
    printf 'go: %s: module lookup disabled\n' "$2" >&2
    exit 1
  fi
  dest="${GOBIN:-${HOME}/go/bin}/${name}"
  mkdir -p "${GOBIN:-${HOME}/go/bin}"
  printf '#!/bin/sh\nif [ "$1" = "version" ]; then echo "%s (fixture toolchain)"; else echo fixture; fi\n' "$2" >"${dest}"
  chmod 755 "${dest}"
  exit 0
fi
exit 0
GOGO
  chmod +x "${home}/bin/go"
}

# A temporary home whose traps can actually remove it, whatever Go left behind.
fixture_cleanup() {
  local d
  for d in "$@"; do
    [[ -n "${d}" ]] || continue
    chmod -R u+w "${d}" 2>/dev/null || true
    rm -rf "${d}" 2>/dev/null || true
  done
}
