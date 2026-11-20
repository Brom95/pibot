# Session analysis — 2026-11-20, changes `guards-declare-instead-of-refusing` (archived) and `a-hand-off-successor-opens-its-own-session-record`

Two changes were worked in one conversation. `guards-declare-instead-of-refusing` closed 4 of 4 rows (`34e7039`,
`fea1800`, `db57393`, `2ad8f0b`) and was archived as `2026-11-20-guards-declare-instead-of-refusing` (`b4ffc64`),
one requirement MODIFIED and one ADDED. `a-hand-off-successor-opens-its-own-session-record` closed 3 of its first
three rows (`5e45232`, `50349da`, `532f539`) and holds one open row (1.4, the live reading after the daemon is
restarted). Extension suite 374 of 374, `tsc` exit 0; Go tree 12 packages ok, 0 FAIL, `go build` and `go vet` clean.

Every figure below is counted out of this conversation's own record (9 485 114 bytes when read) or printed by a run
this session made. Nothing here is recalled.

## Where the calls went

- 1024 script completions, 130 script errors (12.7 percent), 22 of them `SyntaxError`, 6 of them the
  `Unexpected identifier` shape;
- 86 lines reading «send the same command again and it runs» and 58 lines naming `ast_grep_search` as the answer to
  a shell search over source;
- 11 `Validation failed for tool` answers - arguments the shape of the door did not make obvious;
- 16 `git worktree add` and 9 `worktree remove` - the reproductions that made every closed row of both changes red
  first;
- 106 `journalctl` calls and 307 lines naming `session_handoff` - reading the bridge's own journal to answer
  "which record is the successor working in".

## Friction, quoted from the record

### 1. A fix to the agent's own tools is worth nothing to the session that made it until it is installed

The guards change is closed and archived, and this session kept meeting the refusal it fixes: the grep guard
refused twice more in the run, each time costing a resend, because the copies under `~/.pi/agent/extensions` were
the pre-change build. The refusal text is the old one; the fix sat in git.

The shape that transfers: an agent-side change has no effect at the moment its tests pass - it has an effect when
the running session loads the new copy. A row whose files are agent-side that does not say how the live session
will read the new behaviour leaves the verification to whoever happens to notice.

Remedy, and where it sits so other projects reach it: in the pipeline skill (`openspec-pipeline`) - a row touching
the agent's own surface carries in its Verify line the line the live journal or the live tool answer must print, not
only a test name; in `review-agent-tools` - a tool-surface change is not measured until a session after the install
meets it. Measure it by counting refusals in a session record: 58 redirections and 86 resends in this one; the
target is a comparable session under 10.

### 2. Text meant for another file, folded into a one-line script, is the error that repeats

22 SyntaxErrors, 6 of them `Unexpected identifier`, and the single `unterminated template literal` all have the
same cause: prose with an apostrophe or a quote, written inline as a JS string. The runs that did not die wrote the
same text as an array of lines joined by a newline, and every one of those reached its door.

Remedy: the line-array shape is the writing shape - put it in the machine rules next to the existing quoting rule,
with the failing example and the working one. Measure: SyntaxErrors per session, 22 today; a session that writes
files only through the line-array shape should print none.

### 3. Red-first reproduction is done by hand every time

Sixteen `git worktree add` runs: each row's red was produced by assembling a worktree at the start commit, copying
the row's test files into it, running `go test -run <name>`, reading the failure, and removing the worktree. That is
the rule doing its job - and it is sixten separate shell spells, one of which is where a typo costs a row.

Remedy: one script with arguments that name what travels - commit, package, test name, the files to copy - printing
the failure text and the sentence to paste into the evidence, and removing the worktree itself. In any Go checkout
on any machine the arguments are the same four. Measure: hand-assembled worktrees per session (16 today, target
zero) and rows closed on a quoted reproduced failure (7 of 7 in these two changes today - the number to hold).

### 4. A claim about another program was measured by a probe written on the spot

The Go suite for the hand-off holds mock harnesses by design - the file says "None of that is knowable through a
real pi, and none of it should need one". The claim that mattered, that the harness really opens a new record, was
answered only by a throwaway program written during this session. It is gitignored, and a gitignored probe is a
measurement the next review cannot re-run.

Remedy: promote it - a probe with arguments (a scratch project directory, the parent record) that raises the real
process the way the daemon raises one, asks its state, the new-session command, the state again, and exits 0 only
when the two records differ. It belongs beside the machine check (`agent-env.sh check`, `install.sh`), because it is
the half of the install that says the harness on this machine answers the verb the daemon will call. Measure: the
two `sessionFile` lines it prints, and the exit code - re-run after every harness upgrade.

### 5. Reading "which record is the successor working in" costs 106 journal reads

Answering one question - did the successor get its own record - took 106 `journalctl` calls over this conversation,
each one a hand-written grep over a journal that already contains the answer in a named line. The previous analysis
proposed exactly this wrapper and it is still not built.

Remedy: one reading that answers it for any conversation and any window - the unit name, the pattern, the window -
printing the ask line, the successor line, the two records, and the process start of the daemon that carried the act
out. It is not this project's log: the arguments are what let it travel. Measure: this session's 106 calls against
two calls for the same answer in a later session.

## What this run reached for, and what should become of it

- `openspec_query`, `openspec_write`, `openspec_row_close`, `openspec_change`, `openspec_work`: kept unchanged. The
  row 1.4 added here shows the row door doing what it is for - 3 files and 1 note attached at the moment the row
  was born, and the briefing of the next session carrying it.
- `openspec_row_close`: kept. Its evidence now quotes the failure a reproduction printed against a named commit;
  that is the standard it should hold.
- The workbench guards (`sourceSearchGuard`, `shellPointer`, `rowTickGuard`): reworked by the archived change - a
  redirect now travels with the result instead of stopping the call; a requirement the same call must carry stays a
  refusal, said every time. `rowTickGuard` deliberately stays a refusal and does not offer a repeat.
- `openspec-pipeline` and `openspec-artifact-writing` skills: widen - add the agent-side Verify rule from friction 1
  and the line-array writing shape from friction 2.
- `review-agent-tools`: widen - a claim about another program is measured against that program, with the measurement
  left in a place the next review can re-run (friction 4).
- Machine rule 5 (red before green): kept, unchanged - it is the one rule this session ran to the letter on every
  row. What changes is the cost of obeying it (friction 3).
- Machine rule 6 (a script is passed as written): kept, and friction 2 is its remaining gap - the rule names
  backticks and here-documents, not the apostrophe inside a single-quoted string, which is what 22 errors were.
- The habit of asking a door with guessed arguments (11 refusals): narrowed - when a door refuses an argument it
  should answer with the accepted values and the nearest door for the intent, as `openspec_work` already did for
  `action`.

## What waits

1. Row 1.4 of `a-hand-off-successor-opens-its-own-session-record`: the restarted bridge carries out one live
   hand-off and the journal names two different records. Its evidence is a quotation, not a test.
2. On the reader's word: the archive of that change.
3. The four remedies the reader agrees to: the red-first reproduction script, the live harness probe in the machine
   check, the journal reading as one call, and the two skill widenings.
