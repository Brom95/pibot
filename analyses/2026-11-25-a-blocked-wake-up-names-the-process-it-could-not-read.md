# Session analysis — 2026-11-25, change `a-blocked-wake-up-names-the-process-it-could-not-read`

The change closed 4 of 4 rows and was archived as
`2026-11-25-a-blocked-wake-up-names-the-process-it-could-not-read`; the spec sync modified 1 requirement of
`agent-host-restart`. Commits `4e1b3ae` (code and tests) and `0fae83e` (the backlog record). The archive was
driven on the reader's word «выбери следующий по приоритету открытый change и работай над ним» — no separate
named word was asked for the archive step itself.

## Friction, quoted from the run

### 1. A failure the reader was told about could not be read

Journal, 17:35:18: «the harness raised for /media/.../pibot answered no usable read of itself, twice; attempt
1 - probe asked at +0s and answered in 15.001s: ... context deadline exceeded» — and nothing about the process
it asked. The same machine, measured minutes later with the opt-in probe test, answers the first usable state
read of a fresh raise at +450ms (no session), +1.214s (a directory holding the largest session record here),
+1.009s (this repository). The bound was never the suspect; what was missing was the state of the process.
After the change the same failure says, per attempt, «the process had exited», «the process was alive and the
channel answered with nothing», or «the process was alive and the channel produced 3 lines, none of them the
reply asked for», and names «started as pi --mode rpc ... in the working directory».

### 2. Rewriting the checklist erased closed rows

Adding a second `##` group with `openspec_write { action: "artifact", kind: "tasks" }` replaced the file and
dropped rows 1.1–1.3 that had been closed minutes earlier; their entries in `work.json` were reported as
naming no row, and the rows had to be written again with their Verify lines and evidence. Cost: one repair
pass inside the same change, and an advisory the automated check kept raising afterwards.

### 3. Three parallel row writes produced 1.3, 1.1, 1.2

`openspec_write { action: "row" }` called in one `Promise.allSettled` numbered the rows against the same
snapshot, so the checklist order no longer matched the order of the work. In practice: write rows one after
another.

### 4. Two rows guarded behaviour that was already in the tree

Row 1.2 (the report carries the diagnosis) and row 1.3 (the failure names the command) had nothing to
implement — the pass-through and the composed command already existed. Their red was taken by mutation:
`err.Error()` became `err.Error()[:40]` and the manager test printed «the blocked wake-up report drops ...
started as pi --mode rpc»; `startedLine`'s command became an empty string and the pi test printed «the failure
names no command it started». Both files were restored and re-run green. By hand that is three edit calls and
two test runs per row.

### 5. Two readings of this repository keep answering nothing

Greps over Go sources were refused or returned empty (`type Client struct`, the `get_state` call sites) while
`read_symbol` and `ast_grep_outline` answered them in one call each — and `bash` returned an empty result for
`openspec validate ... --strict` twice, where `openspec_work action=ready` ran the same strict check and quoted
its verdict. Measured in this run: 3 refused or empty greps against 4 symbol reads.

### 6. The finished-work check reads the wrong archive

The live check takes `readdir | sort | tail -1` as «the newest archived change». Today the archive holds
`2026-11-25-a-blocked-wake-up-...`, `2026-11-25-agent-surface-...` and `2026-11-25-the-agent-surface-door-...`,
and the sort names the third: the change closed that day was not the one read. The archive date prefix is the
fact the check needs, not the whole directory name.

## Stock of what this session reached for

- `openspec_write` / `openspec_row_close` / `openspec_work` / `openspec_change` — **kept**, the whole pipeline
  ran through them. **Widened (needed)**: refuse a `kind: "tasks"` rewrite that drops rows, or merge the new
  heading into the existing file; number rows serially. Checked by: the next change that gains a group mid-work
  loses no closed row, and `openspec_work action=state` reports no stale entry.
- `read_symbol`, `ast_grep_outline`, `read_enclosing` — **kept, promoted** over `bash grep` for Go: they
  answered every question the greps refused. The tools need no change; the habit does.
- `service_journal` — **kept**; **widened (needed)** in its `since` grammar: `7 days` was refused with «Failed
  to parse timestamp», a date worked. One call shape (`7d`, `24h`) is what was missing. Checked by: a relative
  window answers in one call the next time the journal is asked.
- skill `openspec-artifact-writing` — **reworked today**: the recognized shape of the `Capabilities` section (a
  heading per kind, capability names in backticks) and the rule to write every `##` group before the first row,
  both measured 2026-11-25 (the archive flagged the bold-label form twice; the checklist lost three rows).
- skill `openspec-pipeline` — **widened today**: the same checklist hazard named in the apply step.
- skill `review-agent-tools` — **kept** as the shape of this analysis.
- skill `ask-the-master` — **not used, correctly**: the reader delegated the choice of the next item, so no
  question was owed. Nothing to change.
- rule 5 (red before green) — **kept, and it produced the finding**: two of four rows had no code to write, and
  the rule is what forced the mutation runs instead of a note saying «the code already does this».

## What to add, and how its help will be checked

1. **A guard-mutation call** in the workbench extension: one call that applies a named replacement to a named
   file, runs a named test, prints the failure the test produced, restores the file and states that the file is
   byte-identical to what it was. Its arguments — file, text to replace, replacement, test command — are what
   let it travel to any repository. It replaces the three edit calls and two test runs each guarded row costs
   today. Checked by: the next change that guards behaviour already in the tree closes a row whose evidence is
   the mutation failure this call printed, with the restore verified by the call rather than by memory.
2. **A checklist-safe task write** in the openspec door: `kind: "tasks"` refuses when the content would drop a
   row that exists, naming the rows it would drop. Checked by: a change that adds a group after closing rows
   either gets that refusal or keeps every row, and the state report shows no stale entry.
3. **Archive selection by date prefix** in the finished-work check. Checked by: with today's three archives in
   place, the check names `2026-11-25-a-blocked-wake-up-...` when it is the change being read.

## What this analysis proposes not to do

- It does not widen the probe bound. A fresh harness answers at ~1s on this machine; a wider bound would bury
  the three shapes the diagnosis now separates.
- It does not add a third probe attempt. Until a live failure reports which shape happened, a retry policy is a
  guess about a process nobody has watched.
- It does not name a new capability: the change modified one requirement of `agent-host-restart`, and the
  findings above are tool work, not new behaviour of the bridge.
