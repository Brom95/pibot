# Design

Five decisions, each naming what it rejected.

## 1. Stores are found by reading the project's own children, not the machine's store registry

`openspec.ReadProject` reads files under the directory it is handed and nothing else (internal/openspec/workstate.go:134,
and its comment at line 109 on a directory with no OpenSpec root). The machine registry at
`/home/brom/.local/share/openspec/stores/registry.yaml` is outside every project and is the thing that still names
`pi-translator`, a root this checkout no longer holds (measured 2026-11-28). A status answer built on it would
describe work in a directory that is gone. Rejected: shelling out to `openspec status --store <id>` - this reader is
file-only by its own comment, and a CLI call would put the answer's figures behind a process the bridge cannot
test.

## 2. The search is one level below the project root

Only an immediate child that holds `openspec/changes` is taken as a store. That is the layout this project's rules
name (OpenSpec lives in the units, not above them) and the depth the CLI's own reading of this directory reports
(measured 2026-11-28: "sub-projects of ... holding an OpenSpec root (2)"). A deeper tree, if this project ever
grows one, extends the rule with a measurement rather than by recursion that could walk into a vendor directory.

## 3. A store names itself from its own file, and the directory names it when the file is absent

`.openspec-store/store.yaml` carries `version: 1` and `id: <name>` inside the store (measured 2026-11-28 in both
stores of this project). That id is the name the reader is told, because it is the name `--store` takes and the name
the workbench's tools take. The directory name is the fallback for a root that predates the file.

## 4. The order the answer reads in is named, not inherited

Stores come in the order their directory names sort; inside a store, changes keep the order their directories sort,
which is what `ReadProject` answers today. A check that reads an unordered collection is a defect in the check (the
machine's rule), and this answer is read by a test that compares text.

## 5. The store name rides on the change, and the answer says it

`manager.WorkChange` gains the store it belongs to, and `WorkAnswer` names it for the change it reports; when the
answer is "several changes and none of them names the work", each name carries its store, because two changes of
the same name in two stores are two pieces of work the reader cannot tell apart otherwise. The rendering sites are
`internal/ui/telegram/bot.go` (the status answer at line 3675 and 3994) and `wording.go`; the carry a reader's own
message gets is `WorkAnswer.CarryText` in internal/manager/chatwork.go, and it says the store for the same reason
the status line does - a run told "work the-bridge-... is open" without the store cannot name it to a tool.
