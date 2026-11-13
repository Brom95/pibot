# Proposal

## Why

A row's Verify line is the completion criterion, and the tool that hands it to the agent cuts it off. The
parser in `tools/agent-extensions/openspec-core.js` takes the Verify from one physical line only (line 196:
`row.verify = next.trim()...`), so a criterion that wraps over two or three lines arrives with its tail
missing. Measured in the session of 2026-11-13: 6 of 28 wasted calls were a shell read of a `tasks.md` - an
agent going to `sed` and `grep` because the criterion it had been given ended mid-sentence ("...says which
field of"), and the file it was told not to read was the only place holding the rest.

This is the one defect in the tool surface that produces a wrong close rather than a slow one: an agent that
cannot read the whole criterion closes the row on the part it read.

## What Changes

- A Verify line is read whole: the label line plus the indented lines that continue its sentence, joined with
  single spaces, is one Verify.
- The rows answer and the linked answer print it whole, so the criterion an agent quotes in its report is the
  criterion the file holds.
- The closer's refusal to tick without evidence quotes the Verify line whole, as it does today - and now
  quotes the sentence, not its first clause.
- A note that is not part of the criterion (the "Measured" line a closed row carries, the next row) is not
  swallowed into the Verify.

## Capabilities

- `openspec-workflow-access`: the criterion reaches the agent in full.

## Impact

- `tools/agent-extensions/openspec-core.js`: the Verify branch of `parseTasks`.
- `tools/agent-extensions/openspec-core.test.js` and `workbench.wiring.test.mjs`: the parser and the two
  renderings.
- No CLI change, no change to any `tasks.md` in this repository: the files already wrap their Verify lines,
  and this change only reads what is there.
