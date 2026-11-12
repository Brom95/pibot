# What the machine said about itself on 2026-11-12

Every number here comes from one instrument - `tools/measure/bash-census.mjs` with `--ledger` - reading the
transcripts this machine wrote by itself (`~/.pi/agent/sessions/**`). Nothing was staged, and no window was
chosen after looking at its result: the two windows below are the seven days the change covers and the one
session that built the instrument. Rows 2.4 and 5.1 of this change are the same reading.

## The two readings, as the ledger keeps them

`var/measurement/readings.jsonl`, rows written 2026-11-12T04:45Z:

| | the week to today | last night's session |
| --- | --- | --- |
| window covered | 2026-11-10T03:39:36.781Z .. 2026-11-12T04:33Z | 2026-11-11T19:01:19.348Z .. 2026-11-12T04:33Z |
| outer calls asked | 3 209 | 334 |
| shell, direct + from `codemode` | 1 862 (**58%**) | 187 (**56%**) |
| pibot's own extensions | 251 (**8%**) | 11 (**3%**) |
| what the installer brings | 28 (1%) | 2 (1%) |
| declared passes | **0** | **0** |
| whole-file reads through the shell, of direct bash | 21% | **12%** |
| searches for a name through the shell, of direct bash | 29% | **17%** |

The delta the instrument printed between them, in its own words:

    shell as a share of everything asked: 58% -> 56% (-2 pp, better)
    this installer's tools as a share: 9% -> 4% (-5 pp, worse)
    pibot's own extensions as a share: 8% -> 3% (-5 pp, worse)
    read-a-file as a share of direct bash: 21% -> 12% (-9 pp, better)
    search-symbol-or-literal as a share of direct bash: 29% -> 17% (-12 pp, better)
    the callers declared 0 pass(es) then and 0 now

Both words in that block are true and both are kept. The two rows the routing table exists to move moved by
roughly a third of their share. The share of the tools this installer puts in front of a session went **down**,
and the reading of it is not complicated: last night's session is the one that wrote this instrument, and it spent
its calls in `git`, `go test`, `node --test` and `install.sh` - the shell's own rows by the table's own column -
while touching `openspec_*` eleven times and `symbol_search` twice out of 334 asks. A change that reported only
the better half of this pair would be reporting the half that flatters it.

## The empty column is the finding

Zero declared passes in 2 196 shell calls. Before this change there was no line a caller could write, so the
column could only be zero; from 2026-11-12T08:00Z, when the reloaded process picked up the guard that offers the
line, a pass that is not declared is a pass the caller chose not to explain. The inventory of what this user is
short of - the thing this change exists to build - starts empty and fills up only if callers write.

The unrouted remainder is the other half of the same inventory: 146 segments in the short window and 1 045 in the
week fall to no row of the table at all. The report prints each one quoted, with the command head that made it
unreachable, and those lines are a queue of missing rows, tools or skills ranked by how often the shell meets them.

## Three predictions for the next reading

Written as the phase requires: a metric, the number it holds now, the number it must reach, the window. They await
the reader's word; none of them has been applied to anything beyond the instrument and the guard already installed.

1. **Searches for a name through the shell**: 17% of direct bash now, target **below 12%**, measured in the window
   from 2026-11-12T08:00Z to 2026-11-19T08:00Z. The mechanism behind the claim is the refusal at that row plus the
   substitution the row already buys; if it fails, the row's ceiling is raised from 6 and the substitution is
   widened, and that widening is what gets reverted if the next reading calls it worse.
2. **pibot's own extensions as a share**: 3% now, target **8% or more** in the same window. The mechanism is the
   table plus `repo_read`/`openspec_*` already being installed. If the number does not move, the honest conclusion
   is that the tools are not closer to the question than the shell is, and the revert is the tools' own scope, not
   the reader's habit.
3. **The shell as a share of everything asked**: 56% now, target **50% or less**. If this fails while 1 and 2
   succeed, the shell's remaining share is genuinely the shell's own rows - builds, tests, `git`, journals - and
   the target was the wrong target, which is a result worth writing down rather than chasing.
