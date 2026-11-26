# Proposal

## Why

The surface map is what a session in any project reads to carry a fix back to the checkout, and one of its eight
lines is wrong forever. Quoted live from `agent_surface action=map` on 2026-11-26, minutes after an install that
printed "8 same, 0 differ" in its own check: "extension files: 8 lines, same 7, differs 1" and
"differs: /home/brom/.pi/agent/packages/pibot-agent/package.json <-
/media/brom/storage/Projects/personal/pibot/tools/agent-extensions/install.sh". The record line behind it carries
three fields - the installed path, a digest, and the installer's own shell script as the source - so the door
compares a JSON manifest against a shell script and calls the gap a difference. The installer knows the file is
its own: `@generated=package.json` stands in its entry list (install.sh:225) and its walks honour that marker
(install.sh:424, install.sh:447), comparing the manifest against the manifest the same run just built. The record
keeps no trace of the marker, so the knowledge dies at the installer's door.

The drift is written down twice already: the backlog's `Findings left by the change
the-agent-surface-door-reads-the-machine` (2026-11-25) calls it "a permanent phantom drift ... 8 lines, same 7,
differs 1, and nothing a session can act on", and "what waits on the reader's word" names it again.

## What Changes

- The installers' record names a destination the installer generates as generated: a fourth field on that line,
  beside the digest it already carries.
- The map answers such a line as `generated` when the installed bytes match the digest the installer recorded, and
  as `generated, edited after install` when they no longer match. Such a line stops being counted as a difference,
  and the count line names the new state.
- A record line carrying no marker - written by an installer older than this change - keeps the comparison it has
  today, and the answer says the record carries no marker, so the installer's next run is what makes it honest.
- The door's description names the new state. The door stays a read: it reads records and bytes and runs no
  installer of its own.

## Capabilities

### New Capabilities

None. The work belongs to `agent-tool-review`, which already governs the installed-surface map and its statuses.

### Modified Capabilities

- `agent-tool-review`: a requirement is added - a destination the installer generates is named as generated and
  checked against the digest the installer recorded, not against a file in the checkout.

## Impact

- `tools/agent-extensions/install.sh` - `record_put` grows an optional fourth field; the walk that writes the
  generated manifest marks its line.
- `tools/agent-extensions/workbench.ts` - `surfaceMapAnswer` (the entries it reads, the counts it prints),
  `surfaceEntryStatus`, and the `agent_surface` description that lists the statuses a session can meet.
- `tools/agent-extensions/surface-provenance.test.mjs` and `tools/agent-extensions/installer.test.mjs` - the cases
  that go red against the three-field record and the `differs` answer.
- `BACKLOG.md` - item 3 of "what waits on the reader's word" recorded closed.