# The chat's status names the open work in every store of its project

> Queued 2026-11-28 on the reader's list of standing ideas: "Работа в рамках openspec даже в другом store должна
> выставлять статус в pibot". Explored the same day; no row is written yet.

## Why

A run works in whichever store its business belongs to - the bridge's own store and the workbench store are separate
OpenSpec roots. The reader's status question answers from one root only, so work planned and worked in the workbench
is invisible in the chat: the status says the project holds no open change while two stores of that project hold
changes.

## What the explore read

- `internal/openspec/workstate.go` line 134, `ReadProject(dir)`: it reads `<dir>/openspec/changes` and nothing else,
  returning no changes when that directory does not exist (line 138 - "No planning directory at all is an answer").
  Its own comment (line 109) names a directory with no OpenSpec root as answering with no changes.
- `internal/app/app.go` line 196, `workReader.OpenWork(projectDir)`: the single call site, and it hands the reader one
  project directory. So the status answer, the footer line and the first-run briefing all inherit the one-root read.
- The project root itself holds no OpenSpec: measured 2026-11-28 with `openspec_project` action=stores, which reports
  "sub-projects of /media/brom/storage/Projects/personal/pibot_project holding an OpenSpec root (2): pi-workbench,
  pibot". The project's own rules file states the same: OpenSpec lives in the units, not above them.
- The same measurement lists a third registered store, `pi-translator`, rooted at
  `/media/brom/storage/Projects/personal/pibot_project/pi-translator` - a directory the checkout no longer holds, since
  the translator left the project on 2026-11-28. A status that walks stores has to say something about a registered
  store whose root is gone rather than read it as empty work.
- Upstream fact, read 2026-11-28 from https://openspec.dev/docs/stores (beta upstream): `--store <id>` reaches a
  registered store from any directory, and the store's name is committed inside it in `.openspec-store/store.yaml`.
  The bridge could reach stores through the CLI rather than by reading one directory.
- Measured on this machine the same day: each store carries that file inside itself -
  `/media/brom/storage/Projects/personal/pibot_project/pibot/.openspec-store/store.yaml` holds `version: 1` and
  `id: pibot`, and `pi-workbench/.openspec-store/store.yaml` the same shape with its own id. The machine's own
  registry stands at `/home/brom/.local/share/openspec/stores/registry.yaml`, outside every project, and it is the
  one that still names `pi-translator`: a reading of the registry would describe a root the checkout does not hold,
  while a reading of the project's own children can only name stores the project really holds.

## What Changes

- The status answer names the open work of every OpenSpec store the project holds: each store by name, with its
  active change, its closed and open rows and the row the work stands on - and a store with nothing open says so.
- The chat's footer status line and the briefing a first run hears carry the same multi-store reading, so the same
  figures do not mean one thing in one place and another in the next.
- A registered store whose root the checkout no longer holds is named as such in the answer, and nothing is invented
  about its work.
- **BREAKING** for the shape of the status answer: it is no longer one project's list of changes but a list grouped
  by store.

## Capabilities

- **Modified Capabilities**: `change-work-continuity` - the requirement "The figures of the work are read where they
  live", copied whole before it was edited, its reading extended to the stores a project holds in the directories
  under it. And `telegram-bridge` - the requirement "Show a compact status line", copied whole with a scenario added
  for the store the change stands in; its prose is unchanged. Each requirement a delta touches is copied whole before
  it is edited.
- **New Capabilities**: none. The store inventory of a project is not a behaviour of its own here: it is the same
  reading the figures already come from.
- Not in this change: the briefing a first run hears. That text is composed by the agent tools of the workbench, which
  already name every root a session stands above; the bridge's own half is the status answer, the status line and the
  row carried in front of a reader's message.

## Impact

- `internal/openspec/workstate.go` gains a multi-root read; `internal/app/app.go` decides which stores belong to a
  project; the telegram status rendering and its tests in `internal/ui/telegram/` carry the grouped answer.
- Go tests in the packages they guard (`internal/openspec/`, `internal/app/`, `internal/ui/telegram/`).
- The running bridge binary has to be rebuilt and restarted for the chat to show the grouped status - the reader's
  command, not an agent run's.
