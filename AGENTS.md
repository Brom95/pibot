# pibot - agent rules

## Where a test belongs

A test goes with the code the test guards. Which unit that code lives in is decided by one question, asked
before the first line is written: can this be installed into any pi installation without pibot?

- **Yes** - it is its own extension unit under `tools/agent-extensions/`, named for what it does, and its tests
  are `.test.mjs` files beside it (bun). Such a unit names `pibot`, the bridge, its Go packages or its sockets
  in neither code nor test - not in a comment about why the split exists either.
- **No** - it is a door of the bridge, and it lives in the `pibot-integration` unit. Its tests are Go tests in
  the bridge packages it guards (`go test ./internal/...`).
- Bridge-side code stays bridge-side even when the thing it calls stands on its own: reading the translator's
  settings, calling the translation service, drawing a translated chat is the bridge's behavior, so its tests
  are the bridge's Go tests, while the service keeps its own suite (`tools/translator/installer.test.mjs`).
  No extension test is written in the bridge for a unit that is not part of `pibot-integration`.
  (The reader's word, 2026-11-26.)

Measured 2026-11-26, `agent_surface { action: "source-units" }`: `source extension units (7)` - `ask-user`,
`effective-config`, `journald-reader`, `openspec-tool`, `session-tools`, `telegram-user-ask`, `vcc-recall` -
while the installed copies are two packages, `workbench` (471 KB) and `pibot-integration` (27 KB). The seven
units are not each installable on their own, so the standing shape is: keep the umbrella, split the doors that
answer without the bridge into units of their own, and move the rest into `pibot-integration`. That split is a
change of its own (BACKLOG.md).

## The OpenSpec workflow

Behaviour the reader can feel is written in `openspec/` before it is built: proposal, spec delta, tasks with a
Verify line, archive. Rows are added and closed with `openspec_write` / `openspec_row_close`, not by editing
`tasks.md`. A test goes red before the code that turns it green, and the evidence under a closed row quotes the
failure it printed first.
