# Spec Delta

## ADDED Requirements

### Requirement: A row ticked by hand meets the closer first

The system SHALL notice a tool call that closes a row's box in an active change's `tasks.md` without carrying
evidence, and for that row's first attempt SHALL NOT let it run: the answer names the row, quotes the Verify line
that row itself carries, and gives the `openspec_row_close` call that closes the same row with its evidence
written under it. The same row's second attempt in the same process SHALL run, with one journal line saying the
tick went through and its evidence is missing.

#### Scenario: a box flipped by an edit

- **WHEN** an edit pair turns `- [ ] 2.1 <title>` into `- [x] 2.1 <title>` inside
  `openspec/changes/<change>/tasks.md`
- **THEN** nothing is written, and the answer carries `openspec_row_close` with that `change` and that `row`,
  together with the Verify text this row asks for

#### Scenario: the same row closed by a whole-file write

- **WHEN** a write of that `tasks.md` holds a row closed that the file on disk still holds open
- **THEN** the write is refused on the same terms and names each row it came to tick

#### Scenario: the prose of the same file

- **WHEN** an edit rewords a row, or its Verify line, leaving the box as it was
- **THEN** the edit runs and no refusal is written

#### Scenario: an artifact body

- **WHEN** a write puts a `proposal.md`, a `design.md` or a spec delta into a change directory
- **THEN** the write runs: the surface has no verb that writes an artifact body, so it claims none

#### Scenario: a checkbox outside the changes tree

- **WHEN** a call ticks a `- [ ]` box in a file that is not a `tasks.md` under `openspec/changes/`
- **THEN** the call runs, untouched, and nothing is journaled about it

#### Scenario: the same tick a second time

- **WHEN** an attempt closes the same row again in the same process, by the same or another tool
- **THEN** it runs, and the journal carries one line naming the row and saying the evidence is still missing

### Requirement: The census counts the calls that own a tool of ours

The system SHALL report, when the census is asked with `--surface`, the tool calls made outside the shell whose
target is the OpenSpec tree: each shape with its count and the tool that answers the same question, the total
stated against the direct calls of the window it read. Where no verb of ours owns the call, that row SHALL say
so in those words rather than name no owner.

#### Scenario: the four shapes in one window

- **WHEN** the census is asked with `--surface` over a transcript holding a shell run of the CLI, a `read` of a
  `tasks.md`, an `edit` flipping a box and a `write` of a `proposal.md`
- **THEN** each is printed with its count and its owner, the last of them owned by no tool of ours in those
  words, and the total is stated against that window's direct calls

#### Scenario: an ordinary file read

- **WHEN** the same window reads a source file outside that tree
- **THEN** no row is printed for it, because a file outside the tree is not a finding about this surface

#### Scenario: the cut of a recorded change

- **WHEN** `--surface` is asked together with an effect cut
- **THEN** the rows ticked by hand are printed on both sides of the moment that cut names, each against its own
  window's calls, and a window holding no call at all says it is not a reading yet
