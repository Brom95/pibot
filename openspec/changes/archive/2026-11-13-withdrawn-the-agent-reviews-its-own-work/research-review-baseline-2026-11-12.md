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

## What the instrument learned about itself, later the same day

The three predictions above were written at 09:26 MSK. Between then and 11:55 the instrument was used the way it
will be used from now on - to cut windows at recorded deploys and to compare them - and it turned out to be wrong
in four places. Each of the four was found by reading a real number out of a real transcript, not by a fixture, and
each is fixed with a test named for the failure:

1. **A tail of the journal is not a record.** `record-deploy` read the last 200 lines of `pibot.service`'s journal
   to find when the unit came up. This unit logs whole assistant messages, so two hundred lines cover about a
   minute, and a daemon that had restarted eight minutes earlier was "unknown". The tail is now bounded by the
   deploy's own start instant instead of by a line count (1 312 lines, measured, held the start).
2. **The read that found nothing was not empty, it was truncated.** `spawnSync` allows one megabyte of output by
   default; 1 312 journal lines are more than that, the read came back with no status and no stdout, and the row
   wrote "the instant is unknown" instead of "the read failed". A failed read is now written as a failed read.
3. **Prose was taken for a service.** The start line was matched by its words, `Started .*pibot`. The bridge logs
   assistant messages into the same journal, and one of them quoted a plan containing the words "Started
   pibot.service" - so the instant of a conversation, 2026-11-12T08:10:10Z, was about to be recorded as the instant
   a daemon started at 07:42:55Z. The line is now matched by who wrote it (`_COMM=systemd`) and by systemd's own
   wording, with the unit read out of the message: in a user journal the field `_SYSTEMD_UNIT` on that line says
   `user@1000.service`, which is the unit that logged it, not the unit it is about.
4. **A deploy's own restart arrived before the record of it.** The installer restarts the unit and only then writes
   the row, so the unit's instant is always a little earlier than the moment of writing - 73 ms on the deploy of
   `068ea39`. Measured against the moment of writing, that reads as "a process that predates this deploy", and the
   ladder said "the running daemon does not carry it" about the very restart that installed it. A deploy now passes
   the instant it began, and that is the floor both `rowsFor` and `record` check against.

One more, ordinary and telling: `bash-census | head -12` died with an EPIPE stack after printing its numbers, so
the reading ended as a crash report. `tools/measure/cli-io.mjs` now says what the shell has always said - a reader
who stops reading is a normal finish, a full disk is not.

The withdrawn rows are in the ladder with their reasons: E9 was a dry run that wrote a deploy that never happened
(the `--dry` flag parsed as a flag carrying a value), E10-E13 are the same deploy read by each stage of the fix, and
E14 plus E15 are that deploy read right: `068ea39` installed, and the unit came back at 2026-11-12T07:42:55.242Z
carrying it.

## Two denominators, and the number the row had wrong

The cut block printed before/after shares divided by the **direct** calls, and verdicts divided by **everything
asked** - the direct calls plus the calls made inside `codemode` scripts - without saying either. That is how row
6.6 came to quote "48,2% of everything asked" for a number that was a share of the direct calls; the same window,
read as everything asked, is 56%. Both denominators are kept because both are useful, and each is now named where
it is used. The E8 cut, read on both sides of itself, says:

    the same cut read on both sides of it - E8, live from 2026-11-12T06:34:15.351Z: 9771 direct calls before, 241 after
      shell as a share of everything asked: 56% -> 57% (+1 pp, worse)
      this installer's tools as a share: 11% -> 6% (-5 pp, worse)
      pibot's own extensions as a share: no change

against an after-window of one session resumed across the cut. That is not a verdict and the reading prints its own
caveat; it is what there was to print at 11:52 MSK on the day the deploys happened.

## The number the mechanism is meant to move

Share of bash answers nothing by itself, because a session spent building, running suites and reading the machine's
state is shell-heavy by the table's own column. So the reachable part is now named separately, from the table
rather than from a list of row names kept beside the counting: `parseGuidanceTable` returns `routable`, the rows
whose answer cell carries a backticked name - the convention this machine's rules record in words. For the day
read as a whole:

| the shell's calls | in rows a tool answers | in rows the shell keeps on purpose | in a row nobody decided |
| --- | --- | --- | --- |
| 766 | 667 (87%) | 99 (13%) | 79 |

That is the ceiling of what the guard could in principle reach. It is not a promise: the guard substitutes only the
searches whose needle is identifier-shaped, and the measured reason is in `route-guard-core.js` - `ripwire
<where> --grep=<name>` answered in 0,76 s and 1 935 B where the shell took 12,75 s and 395 B, and added
`tier="string"`, which is the fact that saves the next read. For a phrase the same answer is five times the bytes
to say what three lines said, so the phrase stays with the shell, which is also what the table's own column says.
Widening the substitution to make the share move would trade a better answer for a bigger one, and the number would
go up while the work got worse.

## What was not done, and why the row stays open

Row 6.2 asks for the delta between sessions **born** after the table and sessions born before it. The instrument
for that exists (`--born-since`, `--born-before`, and the birthday is the stamp on the transcript's first line),
and the population does not: in the windows read today, one session was made after any recorded cut and the rest
resumed across it. A delta computed on one session is the "opinion about habits" the row's Verify line forbids, so
6.2 is left open deliberately, with the instrument named as ready and the population named as what is missing. It
closes the morning after a day of ordinary chats, and its number will be `bash-census --born-since=<E15 instant>`.

## The phase produced edits, not a report (12:40 MSK)

The reader's word on the first version of this document was that a review is worth its edits, not its prose. Four
surfaces changed after that word, each with the number it was chosen from, each installed by the same deploy that
wrote its own moment into the ladder - E18 (next session starts on it) and E19 (the daemon came back at
2026-11-12T09:36:54.725Z carrying it). `install.sh --check` after the deploy: `checked: everything declared is
installed or absent`.

**1. The guard stopped advising calls the table gives to the shell.** The census names the shapes of what the
shell's searches looked for across a day: 334 patterns of code words, 325 prose or phrases, 97 one identifier, 3
unread. The row that names `symbol_search` keeps phrases, phrases in another language, log lines and git diffs in
its own last column, so the 328 prose calls - 43% of the day's searches - were carrying a sentence recommending a
tool the row does not name for that question. `decide` now asks `searchQuestion` (one place, shared with the
substitution so the advice and the answer cannot drift) and lets a non-substitutable shape through in silence,
spending none of the row's ceiling. Live check, in the order it happened, after the deploy:

    grep -rn "живёт с момента старта" openspec/.../tasks.md | head -2      → ran, no sentence
    grep -rn "лестница" openspec/ | head -3                                → ran, no sentence
    grep -rn substituteFor tools/agent-extensions/route-guard.ts           → refused: "refusal 1 of 6" at that row

The third line is the control: the guard is loaded, the row still steers a call that looks for a name, and the
difference between the three lines is the shape of what was being looked for.

**2. `tools/measure/repo-hygiene.test.mjs`** - two rules with tonight's failures attached: every script under
`tools/` must parse on its own, and every `*.test.*` must name its runner. The first run of the rule caught five
core test files that `require` the runner in CommonJS, so the predicate was widened to accept both idioms - the
check disagreed with reality once, and the disagreement was about reality's two ways of doing the same thing.

**3. `AGENTS.md`, the `build-or-test` row:** waiting on the machine is also a run expected to outlive a minute.
Tonight two runs died because a foreground `sleep` was waiting across the restart of the very unit that hosts the
session. Cost of the row's new clause: about ten tokens every session; the two lost runs cost a reboot, a
re-reading of the ladder, and a re-orientation.

**4. `self-review` 1.2.0.** The phase ends in applied edits. Permission to change pibot's own surfaces is standing;
the reader's word stays required for pi's own processes, archives, a revert of something he asked for, and anything
touching money, another repository, or the machine beyond this user. A number that has not moved across three
reviews is fixed in the mechanism, not in the text again. And a cause may not be named before three ways of the
instrument lying are ruled out: a log tail bounded by lines, a `spawnSync` read left at its default megabyte, a
match made against prose instead of a machine field - all three lied on this machine on this date, and the ladder
still shows the withdrawn rows they wrote (E9-E13).

### The readings these predictions will be judged by, cut at E19

1. **Sentences the guard attaches at the search row**, per 100 direct bash calls: 35 now (17 annotations against 49
   direct shell calls in the 40-minute window read at 08:22) → target **below 12**, in the window cut at E19. The
   prose population is known (328 of 759 searches), so a target that ignores it would be a wish.
2. **Records that stop with the answer unwritten**, over the sessions a review reads: 1 of 4 now → target **0** in
   the same window. The mechanism behind the claim is the `bg_run` clause, so if it fails the clause is the thing to
   revert.
3. **Reviews ending without a commit**: 1 (the one this section answers) → target **0** from now, counted per
   review, not per window: a review that changed nothing is a review that measured for nothing, and that fact
   belongs in the ladder as a row, not in a paragraph.
4. **Context before it is compressed** in the heaviest session: 242 thousand tokens, 8 compressions, 216 million
   tokens asked for. Not touched by this deploy and named here as the next subject: the guard now answers prose
   calls silently, which removes bytes; the fat that remains is the session's own history, and the honest next
   question is what a session keeps that it will never read again.

## 5. The review's own arithmetic moved into an instrument (13:00 MSK)

The review needed one number about the guard - how many sentences it attached since the change went live - and asked
the journal by hand. `journalctl --user -u pibot.service --since 2026-11-12T09:47:04` returned **7 039** lines for
what was meant to be a one-minute window; the same instant written `--since 2026-11-12T09:47:04Z` returned **79**.
A bare instant is read in the machine's zone, here MSK, and the difference between the two numbers is one missing
`Z`. Any number the review had drawn from that reading would have been a count of a three-hour window wearing the
labels of a one-minute one.

So the counting is no longer the review's job. `tools/measure/guard-journal.mjs` reads the unit's journal over the
**same** window the census is already using, written only in the instant form that cannot be misread, with a read
buffer big enough for this unit's tail, and a failed read reported as a failed read. `bash-census --guard` (or
`--guard=<unit>`) prints it inside the reading, with the rate per 100 calls the shell was asked to answer, because
the absolute count moves with the traffic and only the rate says whether a change did anything. Asked without a
window, it refuses to count: a whole chatty unit's journal is not a denominator of anything.

Two things the instrument learned from the live journal while being written, both now fixtures:

- The guard's sentences do not arrive as the extension wrote them. The bridge runs pi as a child and forwards its
  stderr through its own logger, so a real line is
  `2026-11-12 12:46:18 pibot: pi stderr pid=1064216: route-guard: will annotate one read-a-file call`. A matcher
  anchored at `route-guard:` at the start of the entry reported a window full of activity as a window in which the
  guard said nothing.
- Two kinds of line quote those words without speaking them: the bridge's echo of a chat message (`emit run_block`,
  which is the line that fooled the deploy recorder earlier today), and the bridge's summary of a child that ended
  (`... ended; its error stream tail follows: route-guard: ...`), which recites sentences already counted when they
  were spoken. Both are skipped, and a measured slice of the real journal is in the test: 6 process starts, 25
  sentences attached, 2 refused over the window read at 13:00.

This is the fourth time today that a hand-made measurement was the wrong shape, and each time the fix was the same:
the arithmetic goes into a tool with a test, and the review reads what the tool prints. 366 tests across `tools/`.
