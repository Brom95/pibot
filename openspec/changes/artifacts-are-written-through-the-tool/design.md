# Design

## Context

The OpenSpec surface in this project has two doors: `openspec_query` asks the project's own questions, and
`openspec_work` answers where one change's work stands. Everything that reaches disk - an artifact, a checklist
row - goes there through the agent's file tools, and the context a row was created with is attached afterwards,
if at all. The constraint that shapes this design is the reader's word of 2026-11-16: whoever creates a task row
is obliged to attach the context found while exploring it, in the same act that creates the row.

## Goals / Non-Goals

Goals: one writing door that refuses an unguarded write; a checklist row and its context written as one act; a
written row that takes the shape of the checklist it joins; three doors whose descriptions name each other's
questions and the call to ask elsewhere.

Non-Goals: the door does not compose prose - the argument stays with the author and the CLI's guidance; no
archive-time gate over the checklist; no second implementation of the CLI's surface, which the project's own
spec already forbids.

## Decisions

### Decision 1. The obligation lives where the row is created

The refusal happens in the call that adds a row, not at the boundary where the change closes. The reader's word
on 2026-11-16 chose this, and the reason is the shape of the loss: context found while exploring is worth most at
the moment it is cheap to write, and a gate at archive time asks for it after the author has moved on, when the
only thing left to attach is a sentence written from memory. Rejected: an archive-time gate over the whole
checklist - it would catch the rows that were never written at all only once they had already cost a session, and
this change's own record (`openspec_work` action `ready`) already reports rows with no attached context, so a
second such answer would be a restatement rather than a refusal at the door where the omission happens.

### Decision 2. One call writes both halves, or neither

A row and its context are one act. A call that writes `tasks.md` and leaves the record to a later call is the
same failure with an extra step in it: the next session reads the checklist first, and a checklist row whose
record entry has not been written yet is indistinguishable from a row whose author simply forgot. So the row is
appended and the record entry written in the same handling, and a record write that fails rolls the row back by
writing the previous bytes of the checklist. Rejected: two calls with a validation that compares them afterwards
- validation names the gap, it does not close it, and the gap is exactly what this requirement removes.

### Decision 3. The file being written into decides the shape

`openspec-core.js` already parses a checklist: it counts rows, finds a row by reference, reads a row's Verify tail
and its indent (`parseTasks`, `findRow`, `verifyTail`, `indentOf`). The writing door takes its numbering, its
checkbox and its Verify indent from that parse, so a written row reads like the rows around it and the reader's
`/status` counts the same rows after the write as before. Rejected: the packaged template's shape (`tasks.md` in
the schema package) as the writing shape - it holds no Verify line at all, and a repository whose rows carry a
criterion would find every written row out of place.

### Decision 4. A third door, and the older two name it

The project door answers the project's OpenSpec questions, the work door answers where one change's work stands,
and this new door writes. The existing requirement named exactly two doors and made them name each other; with a
third writer the pair-requirement is left behind, so this change removes it and adds one that covers three doors.
The naming text is generated in `openspec-core.js` from one table of question-to-door, so a question cannot be
written at two doors and the sentence an agent reads is the sentence the tests can check without loading pi. Kept
intact: the rule that no question is offered at a door that cannot answer it, which is what keeps a session from
calling a read door with a write.

### Decision 5. Artifacts other than the checklist are written whole

`proposal.md`, `design.md` and a `specs/<capability>/spec.md` delta are written from the content the call
carries. The door does not compose that prose - the shape is the CLI's guidance and the skill's teaching, and a
door that wrote requirements would put the project's argument in the machine's mouth. What the door does enforce
is the address: a delta under a capability that has no directory under `openspec/specs/` is refused, because an
invented capability is a spec file that will never be written, and this project has been burned by exactly that
when a delta named a directory that did not exist and the archive synced nothing.

### Decision 6. The skill teaches, the door obliges

`openspec-artifact-writing/SKILL.md` keeps the shape rules and loses its hand-writing commands; the machine's
rules file states the obligation once. A prose-only obligation was the state before this change: the skill said
what a good row looks like, and nothing refused a row that did not carry it, which is what the reader named as
the reason the record kept being written after the fact.

## Risks / Trade-offs

- A refusal at the row-creation call can be stepped around by editing the checklist by hand → the row-tick guard
  on `tool_call` refuses a hand tick that carries no evidence and names `openspec_row_close`; a second identical
  attempt is allowed and written to the journal without evidence, so the way through stays open but leaves a trace.
- The mutual naming makes three descriptions some 1,900 characters longer → the cost is printed by the budget
  test and the budget raised on that number, and the text is generated from one table so the length is bounded by
  the questions, not by how many doors exist.
- Refusing a delta whose capability directory is missing can hide a genuine new capability → the refusal names
  every capability the project holds and says no directory was created; naming a capability is the archive's and
  the reader's decision, not the door's.

## Migration Plan

Nothing is deployed beyond the extension the installer already copies: the previous change's archive left the
specs holding two doors, and this change's delta moves them to three. The skill and the machine's rules file are
updated by the same installer copy step, and `install.sh --check` answers `same` for both afterwards. A rollback
is the previous copy of the extension - the checklist, the record beside it and the artifacts are plain files
either way, and no state file is involved.

## Open Questions

- Whether the writing door should also refuse an artifact whose headings omit the sections the CLI's instructions
  name for that kind. Today the match is measured per change rather than enforced by the door, because the
  section list comes from the CLI and moves with its version; the first change written through the door settles
  whether that measurement ever disagrees.
