# Proposal

## Why

Measured 2026-11-26 on this machine: `pi list` answers four packages - npm:pi-unsloth-webtools, npm:@sting8k/pi-vcc,
npm:pi-lens and packages/pibot-agent - and the reader's word is that the translator is not among them and that
extensions should be installed normally. What this repository installs today is one package it writes itself:
tools/agent-extensions/install.sh copies two units into ~/.pi/agent/packages/pibot-agent/units/{workbench,
pibot-integration} and generates the manifest beside them; tools/agent-skills/install.sh copies four skill
directories into ~/.pi/agent/skills; and the translator is not in the harness's list at all - it is a systemd user
unit written by tools/translator/install.sh with its own record.
The workbench is the odd one out: its doors answer questions about OpenSpec, about the installed surface and about
the OpenSpec install, and none of them needs the bridge, yet they are installed from the bridge's checkout and
loaded into every session on this machine.
The reader's rules: the architecture word of 2026-11-25 (only the extension integrated with pibot may be tied to the
Go package) and the word of 2026-11-26 (extensions not directly related to pibot have their own git repositories,
and extensions are installed normally).

## What Changes

- **BREAKING for the install.** pibot's installer installs the bridge and the bridge's own extension unit. The
  workbench, the OpenSpec skills and the measures leave the checkout as a repository of their own.
- The workbench repository is a pi package with conventional directories, so `pi install <path or git:…>` declares
  it, `pi list` names it, and `pi config` can narrow it. No copy-installer writes it into the agent directory.
- The translator becomes its own repository and its own pi package: an extension door over the service it runs (ask
  the service for a translation, read what the service is doing), the systemd unit installer beside it, and the
  harness's own package command declaring it - which is what puts it in `pi list`. The bridge keeps its Go client of
  the service and its Go tests of the bridge's own behavior.
- Each separated repository is its own OpenSpec root, registered as a store on this machine, so the work of a unit is
  read where the unit lives.
- Tests travel with the code they guard and the mergeable ones merge on the way out: 26 test files stand in
  tools/agent-extensions today, 11 of them carrying four cases or fewer.
- `agent_surface` reads the units of the machine from the harness's declared packages instead of only from one
  installer's record, and the mode message counts the doors of every declared unit.

## Capabilities

### New Capabilities

None. The install shape is governed by `agent-tool-review`, which already holds the requirements about units,
declaration and the composed surface.

### Modified Capabilities

- `agent-tool-review`: «Every agent extension this repository ships is installed, checked and retired on its own» -
  the unit that answers without the bridge arrives from its own repository through the harness's package command.
- `agent-tool-review`: «The installed agent surface is declared where the harness keeps its packages» - every unit a
  session of this machine runs under is declared there, not only the one this repository writes.
- `agent-tool-review`: added - a unit that answers without the bridge lives in a repository of its own.

## Impact

- New repositories: `pi-workbench` (workbench.ts, openspec-core.js, unit-support-core.js, the OpenSpec and review
  skills, the measures and their tests) and `pi-translator` (the service installer, its unit file, its door, its test).
- pibot keeps: internal/, main.go, install.sh, tools/agent-environment, tools/daemon, and the bridge unit
  (pibot-integration.ts, user-ask-core.js, journal-core.js, unit-support-core.js) with the ask-the-master skill,
  which names the bridge's dialog and cannot be installed without it.
- tools/agent-extensions/install.sh and tools/agent-skills/install.sh retire for the units that leave; the bridge
  unit's install stays a copy step declared through the harness.
- This machine: two `pi install` calls, a settings.json that names each unit, and no unit standing in the harness's
  extension-discovery directory.