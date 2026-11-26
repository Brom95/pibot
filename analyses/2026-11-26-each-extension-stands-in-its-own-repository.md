# Session analysis - each-extension-stands-in-its-own-repository (2026-11-26)

The change closed 7 of 7 rows and archived as `2026-11-26-each-extension-stands-in-its-own-repository`
(openspec: 1 requirement added, 2 modified). Repositories touched: pibot, pi-workbench, pi-translator.

## What the change achieved, with the figures that prove it

| Row | Result | Measurement quoted in its evidence |
|---|---|---|
| 1.1-1.2 | pi-workbench and pi-translator stand in their own repositories, with their own suites and installers | 17 pass / 0 fail across 3 files in the new translator repository; its service active and /health answering ok |
| 1.3 | both separated repositories are OpenSpec stores | `openspec_query { action: "stores" }` answers pi-workbench and pi-translator |
| 2.2 | extensions are installed with the harness's own command | `pi list` before: 4 packages, neither new name among them; after: 6 packages, both named |
| 2.3 | the last copy-installer is gone; a skill travels inside the package that owns it | 11 pass / 1 skip / 12 fail red first, then green; the loose skill directory emptied only after `cmp` said same for each |
| 3.1 | the surface a run is told about is counted over every declared unit | mode notice: 13/1/12 plus 17 foreign before, 14/2/12 plus 16 foreign after |

## What the session used, and what to do with each

- **Keep - `openspec_query` / `openspec_write` / `openspec_row_close` / `openspec_work`.** Every row of this
  change was added and closed through them, and their answers are what a fresh run reads instead of
  rediscovering state. Checked by: the record at `openspec/changes/<change>/work.json` naming files and notes
  for every row this session added.
- **Keep and widen - the worktree reproduction of a red test.** Row 3.1's failure was reproduced by checking
  out the commit the change started from and copying only the new test into it, which is what let the evidence
  quote a printed failure rather than a remembered one. Widen it: this is the right move whenever the code is
  already in the tree, and it is cheap (one `git worktree add`, one `cp`, one test run). Checked by: the
  evidence naming the commit, the worktree path and what the run printed.
- **Rework - `openspec_write` for a new capability.** The archive of the sibling change
  (`standing-rules-in-plain-english`) was refused because the proposal named a capability and the change held
  no delta, and `openspec_write` refuses to write a delta for a capability the project does not hold yet:
  `the project holds no capability named "agent-instruction-voice"`. The delta had to be written as a plain
  file, which is the one artifact write this project tells a run not to do. Rework the argument so `capability`
  means "the capability this change introduces" when the change's proposal names it. Checked by: a row that
  writes a new-capability delta through the tool and archives without touching a file by hand.
- **Rework - measures that read a directory instead of a declaration.** `measure/skill-structure-scan.mjs`
  measured the loose skill directory and reported `skills measured: 0` after row 2.3 emptied it: a clean
  machine and nothing installed in it. It now reads the skills the machine declares and prints
  `skills measured: 4, parts missing: 0`. The general shape: a measure aimed at where files used to be copied
  goes blind the day the copy goes away. Checked by: the measure's own default covering declared packages.
- **Narrow - the mode-message length bound.** The guard held 2900 characters and the composition needed 3048
  once it counted every declared unit. The bound moved to 3100 with the measured figure named in the assertion.
  Narrow it to what it can actually protect: it is a ratchet against growth, not a promise of compactness, and
  it should say which measured figure it sits above.
- **Retire - counting a repository's surface from one installer's record.** Row 3.1 removed the last use of it:
  a unit installed with `pi install` leaves no record of ours, so the reading counted only the unit that
  composes the message and called the rest somebody else's. What replaced it is the declared package list plus
  the entry points each manifest names. Checked by: `units/workbench/surface-declared-units.test.mjs`, whose
  fixture declares three packages and asserts an `npm:` package's doors are not swept in.
- **Keep - the live probe of a fresh pi process.** `pi --print` in a scratch directory (no OpenSpec root, so no
  work loop) printed the mode notice with the real counts, which is the only way the surface change could be
  proven rather than asserted. Keep it as the check of any change to what a run is told at its start.

## Friction worth naming for the next change of this shape

1. Moving a unit out of a repository moves its measures with it. Two measures here reported a healthy machine
   by reading the place the files used to be, not the place they now are.
2. A change that separates a repository changes what a *count* means: the surface counts, the package list and
   the skill measure all had to switch from installed-copy readings to declared readings.
3. Two guards quoted exact wording (`registered 3 doors`, rule-head strings). When wording moves, the honest
   move is to restore or restate the wording they read, not to loosen the guard - three times in this change
   that was the difference between a guard and a formality.

## What waits on the reader

- `the-workbench-unit-stands-in-its-own-package` (pi-workbench store): 2 of 5 closed, rows 1.1, 1.2 and 1.5 open.
- `agent-env.sh` prints its usage text in Russian, against the rule that documentation and code are written in
  English - a row if the reader wants one.