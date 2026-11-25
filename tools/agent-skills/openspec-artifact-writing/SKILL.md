---
name: openspec-artifact-writing
description: Write the artifacts of one OpenSpec change in the shape a repository validates - a proposal with Why/What Changes/Capabilities/Impact, a spec delta whose MODIFIED requirements are copied whole, a design of numbered decisions, and task rows whose Verify line says what fails when the requirement does not hold. Use when opening a change, writing or editing proposal.md, tasks.md, design.md or a specs/ delta, or when a change is about to be archived.
---

# Writing the artifacts of one OpenSpec change

Artifacts are not prose for this run. An archived delta becomes the repository's main spec; a task
row is what the next session, possibly a different agent, finishes from. Written in a private shape,
an artifact cannot be validated, cannot be diffed against the spec it rewrites, and cannot be picked
up cold - so it costs the next change, not this one.

Before writing anything, copy the shape from the newest finished change and read what is already there:

```bash
ls -1 openspec/changes/archive | tail -3
cat openspec/changes/archive/<newest>/proposal.md
cat openspec/changes/archive/<newest>/specs/<capability>/spec.md
grep -nE "^#{2,3} " openspec/specs/<capability>/spec.md | head -20   # what the delta must copy
```

## The four files and their shape

| File | Shape |
| --- | --- |
| proposal.md | Why / What Changes / Capabilities / Impact, in that order |
| design.md | numbered decisions - why this and not that, and what was rejected |
| specs/<capability>/spec.md | ADDED Requirements, MODIFIED Requirements, REMOVED Requirements |
| tasks.md | numbered groups of rows; each row ends in the measurement that closes it |
| work.json (beside tasks.md) | the record of the work: the change's `goal` state with its reason, per row the `files` it touches and the `notes` about what it needs, and any `block` with its reason and whose hands it is in |

`Capabilities` names only directories that exist under `openspec/specs/`. A capability invented
here is a spec file that will never be written.

The section is read by shape, not by wording. Write a heading per kind - `### New Capabilities` (with `None.`
and the sentence naming the capability the work belongs to) and `### Modified Capabilities` with one bullet per
capability, its name in backticks and what changes in it. The archive matches the delta it applies against
those names. Measured 2026-11-25, twice in one day: a proposal that carried `**Modified Capabilities**:` with
the name in the sentence, under a bold label and no heading, left the archive answering «spec deltas this change
holds that no capability line in its proposal names» - and the named capability was in the text both times.

## The door writes the artifact, and the row with it

The artifacts of a change go to disk through `openspec_write`, not through the file tools of the session that
thought of them:

- `openspec_write { action: "artifact", change: "<change>", kind: "proposal", content: ... }` - and the same for
  `kind: "design"`, `kind: "tasks"`, and `kind: "specs"` with `capability: "<a capability the project already has>"`.
  The content is the whole file, sections included; the door writes the address the layout names and nothing
  else.
- `kind: "tasks"` writes the whole checklist, so a rewrite replaces the rows that are already there. Write every
  `##` group of the change before the first row. Measured 2026-11-25: adding a second group to a change whose
  three rows were already closed dropped those three rows, their entries in `work.json` went stale, and the rows
  had to be written again with their Verify lines and their evidence inside the same change. If the file must be
  rewritten after rows exist, copy the existing rows - their criteria and their measured notes - into the new
  content, and read `openspec_work action=state` afterwards to confirm no entry names a row the checklist lacks.
- `openspec_write { action: "row", change: "<change>", title: ..., verify: ..., files: [...], notes: [...] }` -
  the checklist row and the context it was created with arrive as one act, under the number the checklist gave
  the row. A call carrying neither `files` nor `notes` is refused, and the refusal quotes the row's own Verify
  line.

Ask the shape first: `openspec_query { action: "instructions", args: { kind: "proposal | specs | design | tasks | apply" }, change: ... }`
answers what the CLI's own guidance requires of that kind, and the written file is expected to keep those
sections. A row closes with `openspec_row_close { change, row, evidence }`, never by writing the tick.

A checklist row and a record entry answer different questions, and putting one in the other's place is
what makes both unreadable. The row carries the work, its number, its criterion, and the evidence under a
closed row. The record carries what the work is waiting on - a row that cannot go on until something else
moves, the files it touches, the sentences that tell whoever picks it next where it got to, and the state
of the goal. `openspec_work` (actions `note`, `block`, `unblock`, `goal`) is the only thing that writes the
record once the row exists, and the row itself enters the checklist through `openspec_write` with its first
context attached - that is what keeps a row from arriving with nothing on it. The record is read by the hand that
offers the next task, by the reader's status line and by the next session, and prose in the row's own text is read
by none of them.

## Name what changes, not the mechanism

A requirement, a task row and a new identifier are named by what changes and by the effect the
reader can see - **a refused message names the block that refused it**, **a draft-only block never
enters a delivered message**, **a working marker keeps its place until the next block**. A name that
carries no verb the project already says out loud cannot be asked for later, and cannot be found by
grep when the thing misbehaves.

The same applies to the code the change writes: name what the thing **is** and what it **does**
(`Compose`, `CarriesSomething`, `sendRichContent`), never how it works inside, and never a borrowed
word from another ecosystem (`render`, `run`, `payload`, `slot`) where the project already has its
own word for the thing. When an old name and a new one sit side by side in one file, the difference
between them goes into the names - that difference survives the next refactor, a comment does not.

To hear the project's own words, list the requirements already written down and the names already in
the code, and choose from them:

```bash
grep -rhoE "^### Requirement: .*" openspec/specs/ | sort -u | head -40
grep -rEh "^func [A-Z][A-Za-z]+\(" internal/ | sort -u | head -40
```

## The Verify line has to be able to fail

The order is fixed: the test is written first, run, and read failing for the reason the line expects - a missing
symbol, a figure that did not move, an answer that stayed silent - and only then is the implementation written
that turns it green. The note under a closed row names that first failure beside the number that closed the row.
A row whose test was written after its code has no red to name, and its note is the sound of a row closed on a
test that only agrees with what the code already does. Where the row's measurement is not a test - a count read
from a file, a line the machine already printed, a document - the Verify line says so and the note quotes the
number instead.

A fixture that has to go red names the document or record it was copied from - a transcript with its call numbers,
a report, a journal line, a diff - in the Verify line or in the row's notes, because a fixture written from memory
agrees with whatever the un-fixed code already does. Measured 2026-11-18 in the session analysis of the change
`counters-name-what-they-count`: 2 of the 3 first fixtures for the prose tell-detector passed vacuously against the
un-fixed instrument, and only the phrase copied out of a report failed for the reason the row named; where the red
was taken against an older commit rather than a document, the note names that commit and the command that re-takes
the run against it.

A Verify line names the thing that **fails** when the requirement does not hold:

> Verify: an offer the transport refuses is retried, and the journal records the kind it refused.

That line is a red test first and green after. "The payload keeps its shape" says only where to
look, so the first implementation that looks right passes it and the requirement is left unguarded.
A row with no red test behind it is not closed, whatever its note claims. A closed row keeps the
number the Verify line asked for: the test named with its result, the commit, the command and the
count it printed.

## MODIFIED means copied

Write the **whole** requirement - heading, body and every `#### Scenario:` - in the file's own style, with the new
sentence inside, and carry it into the change through the writing door
(`openspec_write { action: "artifact", kind: "specs", change: ..., capability: ..., content: ... }`): a delta aimed
at a capability the project has no directory for is refused there, naming the capabilities it does hold. A MODIFIED requirement that drops a heading or a scenario fails
validation, and the dropped scenario is a requirement that quietly disappears at archive time:

```markdown
## MODIFIED Requirements
### Requirement: <the existing heading, unchanged>
<the existing body, with the new sentence inside>

#### Scenario: <every existing scenario heading, unchanged>
- **WHEN** ...
- **THEN** ...

## ADDED Requirements
### Requirement: <what changes, by its effect on the reader>
<one sentence for a reader who does not read the code>

#### Scenario: <the thing an implementation must get wrong to fail this>
- **WHEN** ...
- **THEN** ...
```

## When the change is finished

Close every row with the measurement it asked for, then validate before archiving, because archiving
writes the delta into the main spec and syncs what will be read as truth:

```bash
openspec validate <change>          # or: the tool that answers for the CLI in this harness
grep -nE "^- \[ \]" openspec/changes/<change>/tasks.md   # nothing should print
```

Archiving is the reader's word, not a judgement call - it moves files and rewrites the specs.

## If a rule here is unclear

Do not guess from this file alone. Read a real artifact that already went through the cycle:
`ls -1 openspec/changes/archive | tail -3` and read its `proposal.md` and `specs/` delta. If the
repository has its own glossary or its own pipeline skill, that one wins over the wording here.


## Where this skill ends

It ends when the change's artifacts pass the validator and its task rows carry Verify lines - that is the
point where the pipeline's own rules and the reader's word take over. An artifact no change asked for is
outside this skill: name it as work to open, do not draft it. If the validator passes but a row's Verify line
says nothing a check can run, the skill has not ended - the row is what it was written for.
