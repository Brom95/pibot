# pibot - agent rules

## Where a test belongs

A test goes with the code the test guards, and it lives inside the unit that holds that code. Which unit that is,
asked before the first line is written: can this be installed into any pi installation without pibot?

- **Yes** - it is its own extension unit, named for what it does, and its tests are `.test.mjs` files beside it (bun).
  Such a unit names `pibot`, the bridge, its Go packages or its sockets in neither code nor test - not in a comment
  about why the split exists either.
- **No** - it is a door of the bridge, and it lives in `pibot-integration`. Its tests are Go tests in the bridge
  packages it guards (`go test ./internal/...`).
- Bridge-side code stays bridge-side even when the thing it calls stands on its own: reading the translator's
  settings, calling the translation service, drawing a translated chat is the bridge's behavior, so its tests are the
  bridge's Go tests, while the service keeps its own suite. No extension test is written in the bridge for a unit that
  is not part of `pibot-integration`, and no bridge test is written inside an extension package.
  (the reader's word, 2026-11-26)
- Tests that can be merged are merged: one suite per unit's group of behaviour rather than one file per case, and a
  file that carries one case joins the suite beside it. A guard whose subject is the shape of a work file rather than
  a behaviour the reader can feel is not written at all. (the reader's word, 2026-11-26)
- A measurement that is not a test - a count, a log line, a document - says so where it stands and quotes the number
  it measured.

Measured 2026-11-26 (`bun test --timeout 30000` over the JS suites): 491 pass, 1 skip, 0 fail across 35 files. 26 of
those files sit in `tools/agent-extensions/` and 11 of them carry four cases or fewer - merging them into the suite of
the unit they guard is a row of `each-extension-stands-in-its-own-repository`.

## Where a work item lives

Work the project has accepted lives in `openspec/changes/`. A queued item is a change carrying a proposal and no rows;
`openspec_query { action: "changes" }` is the backlog, and a change with rows is work in progress. The repository
keeps no work list in a file its tools do not read - BACKLOG.md went away for that reason (the reader's word,
2026-11-26: to create a backlog, propose).

## Where knowledge lives

- **What the project is and owes** - `openspec/`: the specs, the change that opened a behaviour, the evidence under its
  rows. `ARCHITECTURE.md` is the exception still standing: its layer rules duplicate `openspec/specs/layer-boundaries`,
  and folding it is `the-architecture-document-folds-into-the-specs`.
- **How a run behaves** - `AGENTS.md` (this file, read as context) or the standing machine rules the workbench
  composes (`MACHINE_RULES_BLOCKS`). Nothing else is a source of agent behaviour, and a run may propose changes to
  either.

## What stands in its own repository

An extension that answers without the Go bridge lives in its own git repository and is a pi package the harness names:
it is installed with the harness's own package command, so `pi list` shows it and `pi config` can narrow it. pibot
ships the bridge and the one extension tied to it. Measured 2026-11-26: `pi list` names four packages
(npm:pi-unsloth-webtools, npm:@sting8k/pi-vcc, npm:pi-lens, packages/pibot-agent); the workbench and the skills are
written into the machine by this repository's copy-installers and the translator is not in the harness's list at all.
That is `each-extension-stands-in-its-own-repository`.

## The OpenSpec workflow

Behaviour the reader can feel is written in `openspec/` before it is built: proposal, spec delta, tasks with a
Verify line, archive. Rows are added and closed with `openspec_write` / `openspec_row_close`, not by editing
`tasks.md`. A test goes red before the code that turns it green, and the evidence under a closed row quotes the
failure it printed first.
## How an extension reaches a machine

A unit reaches a pi installation the way the harness installs extensions: a package directory with a `package.json`
whose `pi` key names its entry points, declared by a `packages` entry in `$PI_CODING_AGENT_DIR/settings.json` written
with `pi install <path>` — which records a path and copies nothing. Installers write no extension copies and no loose
skill directories into the agent home any more; a skill travels inside the package that owns it (`pi.skills`), and a
retired copy is removed only after the installer has compared it with its source. The one file an installer still
writes there is the bridge's daemon launcher, because the systemd unit runs it (rows 2.2 and 2.3 of
each-extension-stands-in-its-own-repository, 2026-11-26).

The surface a run is told about is the set of units the harness declares: the surface counts and the mode notice read
the declared packages and the entry points their own manifests name, so a unit standing in its own repository is
counted beside the unit that composes the message, and an `npm:` package stays another extension's even when its
manifest names an entry point.

