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
