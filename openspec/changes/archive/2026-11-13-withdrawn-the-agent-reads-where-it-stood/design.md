# Design

## 1. One call, because the failure is a cold start, not a shortage of data

A woken agent does not need more information; it needs the four facts it re-derives wrongly, in one page, in
the order that costs least. So the reading prints, in this order, and nothing else:

1. **The repository's own account** - the last commits (hash and subject) and whether the tree is dirty, from
   `git log` and `git status`. A reboot lands in the middle of an edit far more often than the log suggests.
2. **What is finished and by what proof** - every active change with its open-row count, counted from
   `openspec/changes/*/tasks.md`. The counts come from the files, with the same rule the settle guard counts by,
   so the two instruments can never disagree about how many rows are open.
3. **What became live and when** - the last row of `~/.pibot/journal/effectiveness.jsonl` (its id, effect and
   meaning) and the tail of the settle account. These are the two places that know about a deploy and about an
   ask, and a woken agent has no other way to learn either.
4. **The half only the harness can read** - the newest session's name and size, and the `vcc_recall` call to
   make next. The script never prints transcript text: it names the door.

## 2. Reuse the counting, do not re-invent it

`openRowsOf` already exists in `tools/agent-extensions/finish-guard-core.js` and is tested by five asserts over
a fixture with nested and ticked rows. The reading imports it rather than writing its own checkbox arithmetic:
a second implementation is a second truth, and the day they part, the guard and the reading disagree about how
much work is left. Measure scripts run from the checkout, so the import is across repository directories, not
across installed ones - which is the one place a cross-extension import is safe.

## 3. A missing file is a sentence, never a zero

An absent journal is not an empty one, and an absent `openspec/changes` is not "nothing open": the difference
between those two sentences is the difference between "the machine recorded nothing" and "the work is done". So
every part of the reading says which file it looked in and prints what it found there - or the words that it is
not there, and the exit stays 0: a cold start is not an error.

## 4. What the reading refuses to read

The harness's transcripts sit under `~/.pi/agent/sessions` and `bash-census` reads them for counts. This
reading prints a session's name and size only. The reason is the boundary the harness itself drew: the turns are
the model's own context and `vcc_recall` is the door with the right permissions, including compacted content.
A test holds the boundary with a marker string planted in a fixture transcript: if the marker reaches the output,
the requirement is not met.

## 5. The rule lives in the file the machine already reads

The new section goes into `tools/agent-rules/AGENTS.md`, which the installer copies to
`~/.pi/agent/AGENTS.md` - the copy is owned by the installer through the marker line the file carries, so the
source stays the only thing anyone edits and `install.sh --check` keeps the two from becoming four. The
section is short on purpose: a woken agent reads it once, and a rule he has to read twice is a rule that will
not survive the next cold start.
