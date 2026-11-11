# Proposal

> WITHDRAWN 2026-11-06. This direction is cancelled, not implemented: pi stays the kernel and stays external, which it already was; what is cancelled is the second half - a checkout of pi inside this repository and an extension set carried under our own name. The reader ruled it the
> same day (Master: "не надо goal и вообще не надо плагинов, удали их все и отмени связанные с ними changes";
> "тащить pi прям в проект тоже больше не нужды, можем работать с глобальным"). The direction now lives in
> pibot-wraps-the-global-pi; the one extension the reader asked for lives in user-ask-asks-the-reader. Its task rows below are left exactly as they were written - open, unticked, not to be
> implemented. The change is kept in the archive because the measurements inside it cannot be redone.

## Why

pibot runs on a pi that belongs to the machine and to the person, not to the project. Measured on this machine: the daemon starts each chat's agent as `pi --mode rpc` (`internal/agent/pi/client.go:73-93`) with `piCliPath = /home/brom/.local/bin/pi` (`internal/config/config.go:212`), and every agent capability the bridge leans on comes from packages installed in the person's own pi home (`~/.pi/agent/settings.json` → `packages`): the question tool from `npm:@juicesharp/rpiv-ask-user-question`, background tasks and the fan-out tools from `npm:pi-background-tasks`, web tools from `npm:pi-unsloth-webtools`, YAGNI discipline from `npm:@piotr-oles/pi-yagni`, codemode switching from `npm:pi-codemode-toggle`. The project therefore cannot say which version of a capability its daemon runs, cannot fix a defect inside a capability it depends on (the terminal-chrome flood of row 13.7 was a cadence inside a package this repository does not own), and cannot deploy onto a machine whose person carries a different package set. The Master decided on 2026-11-04 that pi is the kernel pibot builds on, and that the capabilities must belong to pibot.

## What Changes

- pi becomes the kernel: the core may build on pi's own capabilities (the extension API, registered tools, the RPC extension-UI sub-protocol, packages), and other agent adapters stay allowed as adapters rather than as a constraint the core must design around. **BREAKING** for the replaceability rows 14.x of `layered-module-architecture`, whose requirement ("the core may hold neither Telegram nor pi as a load-bearing assumption") the Master re-scoped by decision: pi is the kernel, the others are adapters. That change is unarchived, so its rows are amended by a task in this change rather than by a main-spec delta.
- New: a pi instance the deployment provisions for pibot alone - its own configuration home, its own package directory, its own sessions and state, its own pinned pi version - so a machine can hold the person's pi and pibot's pi at the same time, at different versions, each with its own extension set.
- New: pibot's own extension set, written in this repository and installed into pibot's pi home:
  - an `ask-user` extension: the question tool whose answers the Telegram dialog bridge already carries, replacing `npm:@juicesharp/rpiv-ask-user-question`;
  - a `background-tasks` extension: the project's own task capability, replacing `npm:pi-background-tasks`, including the fan-out tools that package supplies today;
  - an `openspec` extension: the project's OpenSpec pipeline exposed as agent tools, in the manner ripwire is exposed today.
- **BREAKING** removals from the package list the daemon loads: `npm:pi-codemode-toggle` (its job is covered by the settings that are already in force - `codemode.mode: "only"` and `defaultTools` carrying `+tool_search` - which this change verifies instead), `npm:@juicesharp/rpiv-ask-user-question`, `npm:@piotr-oles/pi-yagni` (its ladder moves into this project's own rules), and `npm:pi-background-tasks` once the project's own extension reaches parity.
- New: the project's own pipeline gate - an extension that refuses a code or configuration edit while no pipeline change covers it, states the refusal with the target and the step that opens it, and never gates the pipeline's own work. Simple agent tasks that change no substance stay ungated.
- New: pibot's own data layout - `~/.pibot/pi` for everything the agent kernel owns (settings, packages, sessions, credentials) and `~/.pibot/bot` for everything the application owns (state, run records, temporary files). Today's migration copies what already exists into it; a fresh install creates its own files instead.
- External packages: `npm:pi-blackhole` is the only one the project intends to keep. `npm:pi-unsloth-webtools` stays until pibot's own web tools exist, because the project rule "internet research before implementation" cannot be met without them; the Master asked that this change plan their removal too.

## Capabilities

### New Capabilities
- `pi-kernel`: what the core is allowed to assume about the agent kernel it builds on, and what an adapter for a different agent must still provide.
- `pibot-owned-pi-instance`: the deployment of a pi instance owned by pibot - its directories, its version, its state, and its coexistence with a pi the machine's person owns.
- `pibot-owned-extensions`: the extension set pibot ships and loads, the tool each one owns, and the rule for what may come from outside.

### Modified Capabilities
- `agent-working-rules`: a new normative rule - work that changes this project's code, configuration or observable behaviour runs only through the pipeline, the refusal of a gated edit is stated with its target and the step that opens it, the pipeline's own work is never gated, and the gate is the project's own extension rather than a package that only suggests discipline in a prompt. The existing batching requirement is untouched.
- No main-spec change for the replaceability collision: the requirement this decision re-scopes lives in the unarchived delta `openspec/changes/layered-module-architecture/specs/layer-boundaries/spec.md` and in rows 14.1-14.7 of that change's tasks, and this change amends those rows and records the decision where it was made.

## Impact

- Deployment: `install.sh` grows the pi-home provisioning step and the extension install; the unit's environment carries the pi home and the pinned CLI path.
- Config and adapter: `internal/config/config.go` (`piCliPath`, new pi-home and package-directory fields, state and temp paths that stop living in the person's pi home), `internal/agent/pi/client.go` (the spawn environment that isolates the child), `internal/pi/manager.go` (the show-request handling our own extensions exercise).
- New source: a `pi-extensions/` directory in this repository holding the project's pi extensions, with its own tests and its own build check.
- Live machine state: the package list in `~/.pi/agent/settings.json` on this machine loses entries; the daemon's command inventory changes with them (measured today: 50 cached agent commands with the goal package, 34 without it).
- Known cost the Master accepted: until the project's own extensions reach parity, removing `npm:pi-background-tasks` takes away the `bg_*` and `fusion_*` tools the current work runs long migrations through, and removing `npm:pi-unsloth-webtools` would take away `web_search` and `web_fetch`. Sequencing is part of this change, not an accident of it.
