# Artifacts are written through the tool

## Why

The agent writes a change's artifacts with ordinary file tools today. The row lands in `tasks.md`, and the
context found while exploring - which files the row touches, which trap waits inside it, which seam to use -
survives only in the conversation that found it. Every later session pays to rediscover it, and this project
has paid that price twice in one day: a work record was written after the fact from memory, and a row had to
be worked out again from the journal because nothing attached told the next process where the work stood.

The reader's word on 2026-11-16 names the rule directly: the author of a task is obliged to attach the
context it found at the explore step when the task is created, and artifacts should be written through
OpenSpec's own doors rather than by hand.

## What Changes

- A writing door is added for the four artifacts: `proposal.md`, a `specs/<capability>/spec.md` delta,
  `design.md`, and `tasks.md`. The CLI's own guidance for the artifact kind reaches the door, and the door
  writes the file.
- **Breaking:** a checklist row cannot be created without context. A call that adds a row and carries neither
  the files the row touches nor a note about it is refused, and the refusal names the row's Verify line and
  the argument that was not given. Nothing is written by a refused call.
- One call writes both halves of a row: the row into `tasks.md` and its context into the work record beside
  the checklist, under the row's number. A call that could write the row and not the record is refused whole.
- The written row joins the shape of the file it joins: the group, the number, the checkbox and the indent of
  the Verify continuation come from that file, not from a constant.
- A spec delta naming a capability that has no directory under `openspec/specs/` is refused, and the answer
  lists the capabilities that do exist.
- The doors name each other: the project door, the work door, and this writing door each carry in their own
  description the questions the others answer and the calls that ask them. This replaces the requirement that
  spoke of two doors.
- The artifact-writing skill stops telling the agent to write these files by hand and names the door instead.

## Capabilities

### New Capabilities

None. This change adds no capability and names no new directory: it extends the one the project already
holds, and the door that refuses a delta aimed at an invented capability is one of the requirements it adds.

### Modified Capabilities

- `openspec-workflow-access`: the checklist row is created with its context, one call writes the row and the
  record entry beside it, a written row takes the shape of the checklist it joins, an artifact is written whole
  through the door, and the three doors name each other's questions in their own descriptions. The requirement
  that spoke of two doors naming each other is removed.

## Impact

- `tools/agent-extensions/openspec-core.js` gains the writing actions and their tests in
  `tools/agent-extensions/openspec-core.test.js`.
- `tools/agent-extensions/workbench.ts` carries the door's description and its argument list, and the two
  existing doors are reworded to name the writing door.
- `tools/agent-skills/openspec-artifact-writing/SKILL.md` is rewritten to point at the door; the shape rules
  it teaches stay, and its hand-writing commands go.
- `tools/agent-rules/AGENTS.md` gains the sentence that a row is created with its context attached, so the
  rule is on disk and not in a conversation.
- Unchanged: the Go side (`internal/openspec/workstate.go`) reads the same record file, and no CLI or schema
  file is touched.
