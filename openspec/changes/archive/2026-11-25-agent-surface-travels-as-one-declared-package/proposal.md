# Proposal

## Why

The agent extensions this repository builds reach the machine as loose directories under the harness's
extension directory, where the harness loads them by directory discovery and none of its own package
commands - pi list, pi config, pi update - can see them. A surface the machine cannot name is a surface
the reader cannot inspect, disable, update, or account for: pi list on this machine names three npm
packages and none of the doors this session actually runs on.

## What Changes

- The installer writes the extensions it ships as one package: a package directory carrying a manifest
  that names each extension unit and each unit's own entry point.
- **BREAKING** the units stop being installed as <agent dir>/extensions/<unit>/index.ts. They move inside
  that package. The installer removes the unit directories it wrote in an earlier run and leaves a
  directory it did not write, naming it.
- The installer declares the package in the machine's own package settings through the harness's own
  install command, so pi list names it and pi config can switch its resources.
- The installer's check answers the declaration beside the per-file lines it already answers: the package
  is declared, or the check says it is not.

## Capabilities

### New Capabilities

None. The work belongs to the capability that already governs how this repository installs its own
agent-side files.

### Modified Capabilities

- `agent-tool-review`: the requirement that says how the installer treats an extension unit is rewritten
  for the layout where the units live inside one package; two requirements are added - one that the
  installed surface is declared where the harness keeps its packages, one that the installer's check
  answers that declaration.

## Impact

- tools/agent-extensions/install.sh (layout, the harness call, the retirement step, the check) and
  tools/agent-extensions/installer.test.mjs (the cases that hold them).
- Installed layout: a new package directory under the agent directory, the removal of
  extensions/workbench and extensions/pibot-integration, the install record beside the package, and one
  new entry in the machine's settings.json packages array.
- Unchanged: the extension sources themselves, the skills install (tools/agent-skills/install.sh stays
  machine-wide in this change), and the agent surface door's source map, which reads the record the
  installer leaves.
- Documents that name the installed layout: ARCHITECTURE.md and the installer's own usage text.
