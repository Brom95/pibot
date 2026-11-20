# Proposal

## Why

The surface a run is told about its own doors is composed from a set of extension units, and today that set is decided by
one file path: `extensionDirs(deps, primary)` in `tools/agent-extensions/workbench.ts` keeps only the entries of
`deps.surfaceRecords()` whose path ends `.ts`, `.js` or `.mjs`. But `surfaceRecords()` does not return destinations — it
returns the three record *files* the installers leave beside what they wrote (`~/.pi/agent/extensions/.pibot-installed`,
`~/.pi/agent/skills/.pibot-installed`, `~/.pi/agent/.pibot-installed`). Not one of those paths is code, so the filter keeps
nothing and the added set is always empty.

The live reading, taken 2026-11-20 in a process started after both units were installed: `agent_surface {counts}` says
"this extension registered 9 doors from /home/brom/.pi/agent/extensions/workbench", while this repository's own measure
(`node tools/agent-measure/tool-surface.mjs`) says "12 doors drawn from 2 extension directories: workbench.ts,
pibot-integration.ts". `service_journal`, `restart_own_host` and `start_next_session` are installed, loaded and callable —
they are in none of the counts the machine reports.

The row that promised this behaviour (6.1 of `bridge-doors-and-session-handoff`) went green on a test whose fixture handed
`surfaceRecords` records already shaped as destinations. That fixture could not fail for the reason the code is wrong, so
the code path has never once worked correctly on this machine, and row 6.3's line `".pibot-installed: none"` was the defect
showing its face while it was recorded as "the units are not installed yet".

## What Changes

- The reading that decides which extension units of this repository count takes their directories from the **destinations
recorded inside** the installers' record files (`installedPath<TAB>sha256<TAB>sourcePath` lines), keeping only code
destinations. A record file is never itself a unit directory, and a record line pointing at a skills file or the rules file
is never an extension unit.
- The mode notice and `agent_surface {counts}` are answers of that one reading, so both move together. Exactly one mode
notice per process is unchanged: `work.modeNoticed` still gates it.
- The test that guards it is written against a real record file in a temp directory, not against records invented in the
test — the shape of the input is the thing that was wrong.
- No door is added, retired, renamed or re-worded. Nothing about the install layout changes: the installer already writes
the record lines this reading needs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-tool-review` — "One extension composes the surface a run is told about over the extensions that stand apart" gains
where the set of standing-apart units comes from: the destinations the installers recorded, not the paths of the record
files.

## Impact

- `tools/agent-extensions/workbench.ts` — `extensionDirs` and the reading it feeds (`surfaceReading`).
- `tools/agent-extensions/mode-notice-catalog.test.mjs` — the case that writes a real record file and refuses a door left
uncounted.
- `tools/agent-measure/tool-surface.mjs` — the installed-directory line stops printing `none` on a machine that has the
units installed.
- A fresh pi process is what shows the live count; that is the reader's host restart, never an act of the session that
made the change.