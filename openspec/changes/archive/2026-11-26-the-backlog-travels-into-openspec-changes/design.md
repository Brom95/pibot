# Design

## 1. The backlog is the set of active changes, not a file

OpenSpec already has the state a backlog needs: a change in `openspec/changes/` is work that is claimed but not
worked, its proposal carries the why, and `openspec_query action=changes` lists it with its row counts. A markdown
file beside that adds a second answer to the same question and no check reads it.

Rejected: keeping BACKLOG.md as a pointer into the changes. A pointer still has to be maintained by hand, and the
drift measured here - a closed item still listed as waiting, a script named as standing that left the tree - is
exactly what a pointer reproduces.

## 2. A proposal without rows is a legal state, and it gets a name

A backlog item states the problem and the capability it will touch, and carries no rows until somebody picks it up.
Forcing rows now would write work nobody intends to work - the opposite of the reader's rule about tests that exist
to be closable. So the state is named rather than faked: BACKLOG in the change-list answer, and the same word in the
check over the repository's work files.

## 3. The work-file check becomes a measure with a test

The check the standing rules ask for (a change with every row closed reads as finished work; a missing checklist
fails naming its directory) lives in `scripts/openspec-work-check.sh`, a file no commit has ever carried and no test
covers. Moving it to `tools/agent-measure/openspec-work-check.mjs` with `openspec-work-check.test.mjs` beside it makes
the rule's own guard runnable: the fixture holds a change with all rows closed, a change with rows open, a change
with a proposal and no rows, and a directory with no checklist at all.

Rejected: committing the shell script as it stands. It cannot be pointed at a fixture tree without a `--root` it
does not have, and a check nobody can exercise is the failure mode the standing rule of 2026-11-18 was written against.

## 4. Two homes for knowledge, and nothing else

What the project is and what it owes goes in `openspec/` (proposal, spec, delta, evidence). How a run behaves goes
in `AGENTS.md` (the project's rules a run reads as context) or in the standing machine rules the workbench composes
(the rules that travel with any session on this machine). Anything else - a backlog file, a feature-discussion file,
an architecture document restating the layer specs - is a third place where the same rule is kept true by hand.

That is why the architecture document opens as its own item rather than being deleted here: its package-arrow tables
are guarded by `architecture_test.go`, and moving a guard's subject into the specs is a change with its own red test,
not a side effect of clearing a file.

## 5. What dies with the file, and what does not

Numbers an archived change already quotes stay in that change - the per-checkpoint narration table is quoted in
`2026-11-25-withdrawn-a-run-stops-narrating-a-turn-it-never-had/tasks.md` with its script and its window. The backlog's
sentence that the scan is re-runnable dies with the file, because the script it names is gone and the reader's standing
word is that this repository does nothing about the narration. Reviving an instrument nobody runs to keep one sentence
true is the kind of test this repository is trying to stop writing.