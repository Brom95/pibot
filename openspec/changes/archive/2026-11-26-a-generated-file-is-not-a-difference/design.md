# Design

## Context

See proposal.md - Why. The parts the decision has to fit:

- Each installer keeps a record of `installedPath<TAB>sha256<TAB>sourcePath` (install.sh:300 comment,
  `record_put` at install.sh:320 writes exactly those three fields). The digest column is the digest of the
  *installed* bytes at the moment the installer left them there (`record_put "${dst}" "$(sha_of "${dst}")"`).
- `surfaceMapAnswer` (workbench.ts:2277) splits each record line into three columns and hands
  `surfaceEntryStatus` the installed path and the source path; the status vocabulary is `same`, `differs`,
  `not installed`, `not installed (no source in this checkout)`, `source gone`.
- The installer's own `--check` walk already treats `@generated` specially - it compares the manifest against the
  manifest the same run built (install.sh:240) - which is why the installer says "8 same" while the map says
  "differs 1" for the same file on the same minute of the same machine.

## Goals / Non-Goals

**Goals:**

- Carry the installer's own knowledge - this file I generate - into the record, where the door can read it.
- Answer a generated line with a status a session can act on, and keep the difference count about real
  differences.
- Stay a read: no installer run, no write, no new path invented.

**Non-Goals:**

- Re-running the generator to compare bytes. That would make a read door able to write.
- Changing what the installer's `--check` prints; it already keeps the manifest honest against the manifest.
- Marking the other installers' lines: skills and the rules file are copies of checkout files, not generated
  destinations, and their records stay three-field.

## Decisions

1. **A fourth field on the record line marks a generated destination** - `installedPath<TAB>sha256<TAB>
   sourcePath<TAB>generated`, written by `record_put` when the installer is told the destination is its own
   output. Rejected: leaving the record as it is and having the door infer a generator from the source path
   ending in `install.sh` - that is a guess about a filename, and it would misread a shipped file legitimately
   called `install.sh`. Rejected: keeping a copy of the generated manifest in the checkout to compare against -
   it would be a second manifest free to disagree with the one the installer writes.
2. **The comparison is against the digest the record already carries** for that line, not against any file.
   The digest is of the bytes the installer left, so `generated` means "still the bytes this installer wrote" and
   `generated, edited after install` means "someone touched it since". The door hashes what it reads and
   compares digests; it never compares a JSON file against a shell script again.
3. **The source column stays the installer path.** It is the honest "where did this come from" answer for a
   generated file - which installer owns it - and the marker is what stops the door from treating it as a
   file to diff against.
4. **An unmarked line keeps today's comparison and is named as unmarked.** Records written before this change
   carry no fourth field; refusing them or silently reclassifying them would either break the answer or lie
   about it. The map says the record carries no marker, and the installer's next run rewrites the line.

## Risks / Trade-offs

- A generated file edited after install could read as clean -> it cannot: any edit changes the bytes, and the
  digest in the record is of the bytes the installer wrote.
- Records on machines that never re-run the installer keep the old shape -> answered by the marker-absent
  status rather than by a guess, and the installer's own re-run closes it.
- The answer grows one status word and one count -> the door's description and the count line carry it; the
  measured character bound of the door text is re-taken by `tool-surface-budget.test.mjs`.

## Open Questions

- Whether the `installed` action should also carry the generated count in its own line (it reads the
  installer's `--check`, which already agrees with the manifest) - left for the next surface review.