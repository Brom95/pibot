# Proposal

## Why

The artifact door writes tasks.md whole, and a whole write replaces what is already there. Measured 2026-11-25 (recorded
in BACKLOG.md as a finding left by a-blocked-wake-up-names-the-process-it-could-not-read): a rewrite aimed at adding a
second heading dropped the three rows already closed, their entries in work.json went stale, and the rows had to be
written again with their Verify lines and their evidence inside the same change. Measured again 2026-11-26 while this
backlog move was in progress: the rewrite survived only because the rows were copied by hand into the new content.

## What Changes

- The door refuses a tasks rewrite that would drop a row already in the checklist, naming the rows it would lose, or
  merges the new heading into the file it holds - whichever of the two keeps the closed rows and their evidence.
- A rewrite that carries the rows whole is accepted, and the answer says the record was checked against the checklist.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `openspec-workflow-access`: the requirement about writing an artifact whole through the door gains the refusal that
  protects rows that already exist.

## Impact

- The workbench unit's openspec-core verb table and its row/artifact door; the openspec tests that write checklists.