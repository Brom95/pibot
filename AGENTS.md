# pibot - agent rules

## Where a test belongs

A test goes with the code it guards and lives in the unit that holds that code. Decide this before writing it: can it
be installed into any pi installation without pibot?

- **Yes** - it is its own extension unit, named for what it does, and its tests are `.test.mjs` files beside it (bun).
  Such a unit names `pibot`, the bridge, its Go packages or its sockets nowhere in its code or its tests, not in a
  comment explaining the split either.
- **No** - it is part of the bridge, in `pibot-integration`, and its tests are Go tests in the bridge packages they
  guard (`go test ./internal/...`).
- Code stays with the bridge even when what it calls stands on its own. Raising the agent harness, reading a project's
  OpenSpec files and drawing the chat are bridge behaviour, so their tests are the bridge's Go tests, while the harness
  and the command line stand in their own roots. Never write an extension's test inside the bridge, and never write a
  bridge test inside an extension package. (decided by the reader on 2026-11-26; the example this sentence carried was
  the translation service until that service left the project on 2026-11-28)
- Merge tests that can be merged: one suite per unit's group of behaviour rather than one file per case, and a file
  holding one case joins the suite beside it. Do not write a guard whose subject is the shape of a work file rather
  than a behaviour the reader can feel. (decided by the reader on 2026-11-26)
- A measurement that is not a test - a count, a log line, a document - says what it is where it stands and quotes the
  number it measured.

The repository's JS suites ran 147 pass, 1 skip, 0 fail across 14 files on 2026-11-26 (`bun test`), after the
workbench and the translator moved to their own repositories with their own suites; the translator left the project on
2026-11-28.

## Where a work item lives

Accepted work lives in `openspec/changes/`. A queued item is a change with a proposal and no rows,
`openspec_read { action: "changes" }` lists it, and a change with rows is work in progress. The repository keeps no
work list in a file its tools do not read: BACKLOG.md was removed for that reason (decided by the reader on
2026-11-26: to create a backlog, propose).

## Where knowledge lives

- **What the project is and owes** - `openspec/`: the specs, the change that introduced a behaviour, the evidence
  under its rows. The layer rules live in the capability specs and nowhere else: `openspec/specs/layer-boundaries/spec.md`
  states what each package may import and why, what the composition root decides and hands down, and the order between
  stating an ending and closing a draft; `openspec/specs/run-interruption/spec.md` states the order a drain spends its
  window in; `openspec/specs/project-workspace-layout/spec.md` states how a unit reaches the agent home. The arrow
  table in `openspec/specs/layer-boundaries/spec.md` is the table `architecture_test.go` checks against. There is no
  architecture document.
- **How a run behaves** - `AGENTS.md` (this file, read as context) or the standing rules the workbench extension
  composes (`MACHINE_RULES_BLOCKS`). Nothing else is a source of agent behaviour, and a run may propose changes to
  either.
- Instruction text is written in plain English: call a tool a tool, an action an action, and a decision the reader's
  decision. `units/workbench/standing-voice.test.mjs` in the workbench fails when the old vocabulary returns.

## What stands in its own repository

The machine's units stand under one project root: `/media/brom/storage/Projects/personal/pibot_project` holds `pibot` (the bridge) and `pi-workbench` (the extension), each a repository of its own with its own OpenSpec root, its own tests and its own install path (pibot-project-holds-every-unit, 2026-11-26; `pi-translator` stood in that root until the reader ended it on 2026-11-28). A session started at that root is handed the two sub-projects by the run-start briefing; an OpenSpec tool works in the root its call names.

An extension that answers without the Go bridge lives in its own git repository and is a pi package the harness names:
install it with `pi install <path>`, and `pi list` shows it and `pi config` can narrow it. pibot ships the bridge and
the one extension tied to it. `pi list` named six packages on 2026-11-26: npm:pi-unsloth-webtools,
npm:@sting8k/pi-vcc, npm:pi-lens, packages/pibot-agent, and the separated repositories pi-workbench and pi-translator;
read the same way on 2026-11-28 the machine names five, the translator's package no longer among them.

## The OpenSpec workflow

Behaviour the reader can feel is written in `openspec/` before it is built: proposal, spec delta, tasks with a Verify
line, archive. Add rows and close them with `openspec_write` and `openspec_close`, not by editing `tasks.md`. A
test fails before the code that turns it green, and the evidence under a closed row quotes the failure it printed
first.

## How an extension reaches a machine

A unit reaches a pi installation the way the harness installs extensions: a package directory with a `package.json`
whose `pi` key names its entry points, declared by a `packages` entry in `$PI_CODING_AGENT_DIR/settings.json` written
by `pi install <path>`, which records a path and copies nothing. Installers write no extension copies and no loose
skill directories into the agent home any more; a skill travels inside the package that owns it (`pi.skills`), and a
retired copy is removed only after the installer has compared it with its source. The one file an installer still
writes there is the bridge's daemon launcher, because the systemd unit runs it (rows 2.2 and 2.3 of
each-extension-stands-in-its-own-repository, 2026-11-26).

The tools a run is told about are the tools of the units the harness declares: the surface counts and the run-start
message read the declared packages and the entry points their own manifests name, so a unit in its own repository is
counted with the unit that composes the message, and a package installed from npm belongs to its own extension even
when its manifest names an entry point.

## Where a reader message goes

A message the reader sends during work becomes one of three things before the run goes on: a row or a note in an open change, a rule written into a rules file the run names, or a new change proposal; the run's final message says which one it became and where it stands. This repository's rules file and the agent-home rules file are written with the same sentence, not a paraphrase of it.

- A task row that asks for a live or end-to-end run of the whole system is added to a checklist only on the reader's named word.
