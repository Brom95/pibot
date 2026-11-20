# Design

## Decisions

### 1. The record file is read; its lines are the destinations

`extensionDirs` reads each record file named by `deps.surfaceRecords()` and takes the unit directory from the
`installedPath` field of every line (`installedPath<TAB>sha256<TAB>sourcePath`, the shape `install.sh`,
`tools/agent-extensions/install.sh`, `agent-skills/install.sh` and `agent-env.sh` write). Rejected: change
`surfaceRecords()` to return destinations instead of record files — the surface door `agent_surface` answers per installed
file against those same records (map, counts, "source gone"), and moving the parsing into `surfaceRecords` would break the
answer that already works while moving the defect somewhere less visible.

### 2. Only a code destination is an extension unit

A line whose `installedPath` ends `.ts`, `.js` or `.mjs` names a unit directory. The same record convention holds the
skills and the rules file; a markdown destination must not sweep every tool under `~/.pi/agent` into this repository's
counts. The filter that exists today is kept — what changes is the value it is applied to.

### 3. The unit directory of this file always counts, record or no record

When a record file is missing or unreadable the reading still has the directory of the extension that composes it, so a
machine running the checkout without an install reports its own doors rather than zero. Rejected: fail the reading when
no record is readable — a run would be told nothing about a surface it is actually using.

### 4. Deduplicated by directory, not by file

The bridge unit is installed as four files in one directory; it is one unit and contributes one directory to the
classification. Counting files would make a unit's weight depend on how it was bundled.

### 5. One mode notice per process stays gated exactly as it is

`work.modeNoticed` gates `codemodeModeNotice`, and the notice is composed once. This change moves only which directories
count as this repository's; a second registration of the notice is out of scope and stays refused.

### 6. The guard test writes a record file, in the installer's own shape

The case writes a temp directory with a record file whose lines are TAB-separated destinations under two different
extension directories, and points `deps.surfaceRecords` at that file. Rejected: records invented as objects inside the
test — that is the shape that let row 6.1 of `bridge-doors-and-session-handoff` pass while the mechanism never fired. The
input shape is the subject of the test, not scenery around it.

### 7. The live figure comes from a process that begins after the fix

A running pi keeps the surface it started with. The change's live reading is therefore taken in a fresh process, and the
hand to ask for is the reader's own host restart. The session does not restart the bridge: that is reserved to the reader
by the installer and by `restart_own_host` alike.