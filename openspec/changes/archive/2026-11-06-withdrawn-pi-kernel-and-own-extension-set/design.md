# Design

## Context, measured before deciding

- The daemon starts each chat's agent as `pi --mode rpc` with a configurable executable: `internal/agent/pi/client.go:73-93` (`piCommand`, `exec.CommandContext`, `Setpgid` process group), `internal/config/config.go:212` (`PI_CLI_PATH`, default `/home/brom/.local/bin/pi`), and `config.go:63-65` refuses a recorded path that cannot be run and names the default it used instead.
- That executable is the person's managed install: `~/.pi/agent/install/managed-install.json` (`kind: pi-managed-install`, `layout: releases-v1`, entrypoint symlink `/home/brom/.local/bin/pi`) at version `1.5.0` (`install/current-version`). The daemon's agent therefore runs the person's kernel, with the person's settings, package list, sessions and state: `stateFile = /home/brom/.pi/agent/pibot-state.json`, `tempDir = /home/brom/.pi/agent/tmp/pibot`.
- The capabilities the agent uses come from packages in the person's home: `~/.pi/agent/settings.json` lists seven - `pi-blackhole`, `pi-background-tasks@latest`, `pi-unsloth-webtools`, `pi-codemode-toggle`, `@juicesharp/rpiv-ask-user-question`, `pi-goal-x`, `@piotr-oles/pi-yagni`. The goal one was removed by the Master on 2026-11-04; the agent command inventory measured 50 cached commands before that removal and 34 after it.
- Two of those packages decide things this project cannot fix: `pi-background-tasks/src/extension.ts:720-722` runs `setInterval(updateUi, 1000)` and clears its widget every second (`:516`) - the terminal-chrome flood row 13.7 had to tame - and `@juicesharp/rpiv-ask-user-question` owns the question tool the Telegram dialog bridge answers.
- pi gives the isolation and the extension mechanisms this needs, measured in its own docs: `PI_CODING_AGENT_DIR` overrides the whole configuration home (docs/environment-variables.md:81), npm packages install under that home so the override isolates them too, `PI_CODING_AGENT_SESSION_DIR` / `sessionDir` choose the session location (docs/sessions.md:60), `pi install ./local-package` declares a local source loaded from its path (docs/packages.md, source table), extensions load through jiti with no build step (docs/extensions.md:211), `codemode.mode` and `defaultTools` are settings (docs/settings.md:42-46), and the built-in codemode and tool-search extensions are named entries that settings can hold or drop (docs/settings.md:164).

## Decision 1: the isolation is a pi home the project owns, not a project-scoped package list

`install.sh` provisions a home for pibot's agent kernel - settings, package directory, sessions, state - and the daemon spawns its child with that home in the environment (`PI_CODING_AGENT_DIR`, plus the session directory and the temporary directory). The alternative considered was keeping the person's pi and declaring the project's extensions in `.pi/settings.json`: cheaper, but it shares the configuration home, the npm directory and the state with the person, and it makes project trust a runtime dependency of the daemon. Rejected for the reason the Master gave: the machine may hold a person's pi at another version with another plugin set, and pibot must be the one that owns its own.

Layout the Master set on 2026-11-04: `~/.pibot/` holds two directories - `~/.pibot/pi` for everything the agent kernel owns (its settings, its package directory, its sessions, its credentials) and `~/.pibot/bot` for everything the application owns (state, run records, temporary files). A fresh install creates its own files there; the migration from today copies the existing pi configuration and the daemon's state into it, and names what was copied and from where.

Consequence: the daemon's own state stops living in the person's home. `stateFile`, `tempDir` and the run records resolve under `~/.pibot/bot`, and the migration names the location it moved out of.

## Decision 2: pibot provisions and pins the kernel it runs

The deployment installs the agent kernel into pibot's own prefix with a version pinned in the repository, and the configuration points `piCliPath` at that executable. The person's `~/.local/bin/pi` stays where it is and is never used by the daemon. The existing guard stays: a recorded path that cannot be run is refused in the log and the deployment default is used.

Rejected: running the person's binary with pibot's home. It would isolate the configuration but leave the version out of the project's control, and the Master's own wording - a system pi "отличную от встроенного в pibot версию" - presumes pibot carries one.

## Decision 3: the project's extensions live in the repository and are installed into pibot's home

A `pi-extensions/` directory holds the project's pi extensions as TypeScript modules, loaded through jiti with no compilation step. Each one is declared as a local source installed into pibot's home, so it is part of the deployed instance rather than a runtime flag, and the deployed package list is the record of what the daemon may load. The kept external package is installed into the same home by the same deployment, so "only pi-blackhole from outside" is a fact about pibot's home rather than about the person's settings.

## Decision 4: the question tool becomes the project's own extension

An `ask-user` extension registers the tool an agent uses to ask, and the daemon's dialog bridge keeps carrying the answer as it does today: one dialog per question, controls resolved by position, the answer the centre stored rather than the label displayed, the reader's own refusal control, and the closing-ask machinery of rows 12.6-12.13 untouched. The third-party package leaves the installed set once the extension carries the same observable behaviour, proven by tests that mirror the bridge's existing contract tests rather than by the extension existing.

## Decision 5: background work is rebuilt only after its real inventory is measured

`pi-background-tasks` does not only provide task tools: it also provides the fan-out tools (`fusion_reason`, `fusion_investigate`, `fusion_research`, `fusion_validate`, `bg_delegate`, `bg_result`, `bg_run`, `bg_status`, `bg_logs`, `bg_kill`) this work currently runs long migrations through. The design requires an inventory measured from the daemon's own journal - which of those tools the project actually uses and at what rate - before the replacement is scoped, and forbids removing the package until the project's own extension passes tests mirroring each used capability. The gap is carried as an open row rather than closed by a removal.

## Decision 6: OpenSpec reaches the agent as registered tools

An `openspec` extension registers the pipeline's read side - a change, its artifacts, its status, its instructions, its validation - as tools the agent can call, with deferred exposure and a small set of direct verbs, which is how ripwire is configured today in `~/.pi/agent/mcp.json`. The write side (creating a change, archiving, syncing specs) is exposed through the same extension rather than left to a shell the agent has to guess at, because the Master's requirement is that the pipeline carries the work: «extension openspec должен почти заставлять выполнять агента всю работу в рамках openspec пайплайна».

## Decision 9: the pipeline gate blocks, and names what it blocked

The enforcement is a tool-call guard in the project's own extension: pi states that a `tool_call` handler can block a call and return `{ block: true, reason }` (docs/extensions.md:971-1002), which is exactly the shape this rule needs. A modification of project code, of the application's configuration, or of its observable behaviour is refused while no change in the pipeline covers it, and the reason names the target and the pipeline step that opens it. Work that changes no substance - reading, measuring, answering, reporting - stays ungated, because a gate that fires on measurement would push the agent to invent changes for nothing, which this project already forbids. The gate never gates the pipeline's own verbs, and it never requires an open change before the first change exists.

## Decision 7: removing the codemode toggle is verified by settings, not by a substitute

The toggle is dropped and its effect is carried by the kernel's own settings, which the deployment writes into pibot's home: `codemode.mode = "only"`, `defaultTools` carrying `+codemode` and `+tool_search`, and the built-in extensions `builtin:codemode` and `builtin:tool-search` left loaded. Verification is a check of the settings the deployment writes plus a live check of the tool inventory the daemon's agent reports, recorded with the measured inventory.

## Decision 8: credentials move into pibot's home, and a fresh install creates its own

The Master resolved this on 2026-11-04: the migration copies the existing configuration into `~/.pibot/pi`, and a deployment from now on creates its own files there instead of borrowing. What the design keeps from the earlier wording: the running daemon reads only `~/.pibot/pi`, never `~/.pi/agent/auth.json`, so a copy that drifted is a named defect rather than a silent inheritance, and a daemon that starts with no credentials says so in its own log instead of falling back to the person's file. The copy step is a one-time migration row, recorded with the file names it moved and the permissions it set (`auth.json` is mode 0600 today, and the copy keeps that).

## Sequencing

1. Inventory: what the agent actually uses from the outside packages, measured from the daemon's journal and tool inventory.
2. Isolation and provisioning: pibot's pi home, its own pinned kernel, the daemon's state moved in, coexistence proven.
3. Settings the removals depend on: codemode only, tool search, the package list pibot owns - verified against the live inventory.
4. Own `ask-user` extension, proven against the bridge's existing contract, then the third-party question tool leaves.
5. Own background-tasks extension, scoped by the inventory, proven per capability, then `pi-background-tasks` leaves.
6. Own openspec extension.
7. Web capability as a dated exception, with the row that ends it recorded now.
8. The 14.x rows of `layered-module-architecture` re-scoped by the Master's decision, and `AGENTS.md` updated to the routine the new deployment needs.

## Risks

- Parity gaps: while an own extension is incomplete, removing its outside counterpart would take capabilities the current work depends on. The spec rule that forbids removal before parity is what makes this survivable; the risk is the temptation to skip it.
- Two homes on one machine: credentials, model selection and provider configuration must be provisioned twice, and a stale model choice in pibot's home is a defect the daemon should name rather than inherit.
- Extensions as TypeScript inside a systemd child: jiti loads them without a build, but a broken extension now blocks a capability the daemon depends on, so the deployment needs a load check that names what failed instead of starting a daemon whose agent is quietly narrower.
- A migration of this size runs through the daemon it changes: every step that changes the daemon's own agent needs the drain and restart routine AGENTS.md already states, and the inventory step must be done before the daemon's environment changes rather than after.
