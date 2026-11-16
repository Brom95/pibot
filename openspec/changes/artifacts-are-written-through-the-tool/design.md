# Design

## 1. The obligation lives where the row is created

The refusal happens in the call that adds a row, not at the boundary where the change closes. The reader's word
on 2026-11-16 chose this, and the reason is the shape of the loss: context found while exploring is worth most at
the moment it is cheap to write, and a gate at archive time asks for it after the author has moved on, when the
only thing left to attach is a sentence written from memory. Rejected: an archive-time gate over the whole
checklist - it would catch the rows that were never written at all only once they had already cost a session, and
this change's own record (`openspec_work` action `ready`) already reports rows with no attached context, so a
second such answer would be a restatement rather than a refusal at the door where the omission happens.

## 2. One call writes both halves, or neither

A row and its context are one act. A call that writes `tasks.md` and leaves the record to a later call is the
same failure with an extra step in it: the next session reads the checklist first, and a checklist row whose
record entry has not been written yet is indistinguishable from a row whose author simply forgot. So the row is
appended and the record entry written in the same handling, and a record write that fails rolls the row back by
writing the previous bytes of the checklist. Rejected: two calls with a validation that compares them afterwards
- validation names the gap, it does not close it, and the gap is exactly what this requirement removes.

## 3. The file being written into decides the shape

`openspec-core.js` already parses a checklist: it counts rows, finds a row by reference, reads a row's Verify tail
and its indent (`parseTasks`, `findRow`, `verifyTail`, `indentOf`). The writing door takes its numbering, its
checkbox and its Verify indent from that parse, so a written row reads like the rows around it and the reader's
`/status` counts the same rows after the write as before. Rejected: the packaged template's shape (`tasks.md` in
the schema package) as the writing shape - it holds no Verify line at all, and a repository whose rows carry a
criterion would find every written row out of place.

## 4. A third door, and the older two name it

The project door answers the project's OpenSpec questions, the work door answers where one change's work stands,
and this new door writes. The existing requirement named exactly two doors and made them name each other; with a
third writer the pair-requirement is left behind, so this change removes it and adds one that covers three doors.
Kept intact: the rule that no question is offered at a door that cannot answer it, which is what keeps a session
from calling a read door with a write.

## 5. Artifacts other than the checklist are written whole

`proposal.md`, `design.md` and a `specs/<capability>/spec.md` delta are written from the content the call
carries. The door does not compose that prose - the shape is the CLI's guidance and the skill's teaching, and a
door that wrote requirements would put the project's argument in the machine's mouth. What the door does enforce
is the address: a delta under a capability that has no directory under `openspec/specs/` is refused, because an
invented capability is a spec file that will never be written, and this project has been burned by exactly that
when a delta named a directory that did not exist and the archive synced nothing.

## 6. The skill teaches, the door obliges

`openspec-artifact-writing/SKILL.md` keeps the shape rules and loses its hand-writing commands; the machine's
rules file states the obligation once. A prose-only obligation was the state before this change: the skill said
what a good row looks like, and nothing refused a row that did not carry it, which is what the reader named as
the reason the record kept being written after the fact.
