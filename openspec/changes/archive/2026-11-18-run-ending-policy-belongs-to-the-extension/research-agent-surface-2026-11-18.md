# Session analysis 2026-11-18: where the calls went once they moved inside a script

Read from the run's own record, not from memory, as `review-agent-tools` asks. Measured over the session that
worked `run-ending-policy-belongs-to-the-extension` (archived as
`2026-11-18-run-ending-policy-belongs-to-the-extension`): the record is
`~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/2026-11-18T03-44-20-615Z_01a1ecc1-6886-700f-a8b2-322f31de4b56.jsonl`,
2 460 450 bytes. Two readings produced the numbers below and both are re-runnable:

```bash
f=$(ls -t ~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/*.jsonl | head -1)
node tools/measure/session-scan.mjs "$f" 60
node --test tools/agent-extensions/tool-surface-budget.test.mjs
```

The nested-layer count comes from the reading script kept beside this note (its command is quoted at the
end); it imports the classifiers `session-scan.mjs` already exports, so it measures with the machine's own
rules rather than with new ones.

## What the run printed

- `session-scan.mjs`: **239 tool calls in the session — 234 `codemode`, 5 `tool_search`**, and in its own
  reach pair it prints **0 door calls and 0 shell readings of planning files**, both session-wide and in the
  window.
- Reading the same record one layer down: **238 `codemode` scripts making 460 calls inside them** —
  `bash` 318, `edit` 79, `read` 14, `openspec_work` 11, `openspec_row_close` 9, `read_symbol` 7,
  `write` 7, `service_journal` 4, `agent_surface` 3, `openspec_write` 2, `openspec_change` 2,
  `symbol_search` 1, `restart_own_host` 1, and 2 failed probes of the sandbox's own globals.
- Script deaths: **14** — 6 with an edit anchor that was not in the file, 5 syntax deaths in the script text,
  2 calling a sandbox member that does not exist, 1 other.
- The verification shapes the run repeated, counted over script text: `go test` **120**, `gofmt -l` **48**,
  `git status --porcelain` **35**, `md5sum` **18** (the mutation-restore check), `go vet` 13, `go build` 13,
  `git add … && git commit` 19, `git diff --quiet` 6. **34 scripts carried both a format check and a test
  run**; 48 scripts carried a format check at all.
- The planning pair, measured with the scan's own classes over script text (a ceiling: script text can name a
  path without reading it): **1** shell read of a planning file, **1** read of a document under the planning
  tree that no planning door answers, **0** runs of the planning CLI. Against that, **24 planning-door calls**.
  So the doors did their job — this is not a finding, it is the counter-case.
- Refusals by contract, read one by one after a crude string count printed five: **2** are real
  (`openspec_change`: archive needs confirm; `openspec_write`: a row needs its title). The other three are
  the tools' own quoted text or this session's prose — the classifier defect the previous analysis named
  (2026-11-18, `2026-11-18-counters-name-what-they-count/research-session-analysis-2026-11-18.md`) reproduced
  here on the nested layer.
- Tool surface the machine pays for every request: **30 593 characters over 7 declared doors (~7 648 tokens)**
  against the 34 000 bound kept in the repository; **4 deferred doors carry 6 839 characters** more and are not
  charged until a session reaches for one. All five budget tests pass.

## What the session already used, and what should happen to it

- **`codemode`** — kept as it is. It is not where the friction is; the friction is that nothing on this machine
  counts what happens inside it.
- **The OpenSpec doors** (`openspec_write`, `openspec_row_close`, `openspec_work`, `openspec_change`) — kept,
  and used instead of the shell: 24 door calls against 1 shell read of a planning file. Their refusals
  behaved as the checklist asks: each named the missing argument and what supplies it (a row's title, the
  `confirm` equal to the change name). One widening is proposed below (finding 3).
- **`agent_surface`** — kept unchanged. Its map answered which checkout the installed copies came from and
  named the one installed file that had fallen behind the source; that was exactly the file `install.sh` then
  updated, and its record of digests is what let this session say in one line that no hand edit would be lost.
- **`service_journal`** — kept, with its print reworked (finding 4).
- **`restart_own_host`** — kept unchanged. Its answer armed the restart without ending anything, named the
  marker file and the cooldown window, and stated in its own text what the agent owes the reader before the
  turn ends. That is a boundary kept in the tool's text, and it worked.
- **The editor's blockers** (the hook that reports compile and LSP problems after an edit) — kept unchanged:
  it caught `undefined: math` and `"math" imported and not used` between two edits, which is the cheapest
  place on this machine to catch them.
- **`pi-lens-*` skills and `lens_diagnostics`** — not reached this session, and nothing suggests they should
  have been: the same ground was covered by the edit hook above, and by the package test run that followed every
  edit batch.
- **The rules the run worked under** — the red-first rule held for code (a test that failed for the reason the
  row names) and, for the two rows that cannot be tested, as a before/after reading: five patterns counted 0 in
  three documents against a worktree of `290d774`, and the live count printed 0 entries / 10 completed runs
  before the extension was installed. The quoting rule cost 5 script deaths in this session; the number is
  recorded below, and the rule itself needs nothing.

## Findings, in the shape the next project could also meet

**1. The unit of the session instrument moved inside a wrapper, and its numbers kept their old names.**
`session-scan.mjs` counts what the transcript shows as a `toolCall`. When every call is made from inside one
scripting tool — the mode this machine runs now — the per-tool histogram, the "doors called versus planning
files read by shell" pair and the wasted-move classes all describe the wrapper: for this run they printed 0
doors and 0 shell readings while the run called 24 planning doors and ran 318 shell commands. The module already
reads script text for one class (nested harness sessions, its `nestedRuns`, which quotes the reason from
2026-11-17), so the rework is narrow: apply the same reading to the doors and to the shell classes, using the
helpers the module already exports (`stringLiteralsOf`, `segmentsOutsideQuotes`, `SHELL_FOR_A_TOOL`), print
the two layers side by side, and keep the floor/ceiling labels honest — a script that names a path in prose is
not a read. How it is checked: a fixture in `session-scan.test.mjs` with a script that contains
`tools.openspec_row_close(` and a `tools.bash` command reading `tasks.md`; the door must count 1 and the
planning-shell class must count 1, and a script that only quotes the path must count 0.

**2. A tree check the size of a sentence is being typed by hand, 120 times a session.** The repeated act is:
edit something, then ask "is the tree formatted, does it build, do the tests run, is the tree clean". The
numbers: `go test` 120, `gofmt -l` 48, `git status --porcelain` 35, `go vet` 13, `go build` 13, and 34
scripts that carried a format check and a test run in the same call. The shape that travels is one call taking
three arguments: the **paths** (`./...` or a list of packages), the **depth** (format only, plus vet/build,
plus tests, with a run-count knob), and whether to include the **tree-cleanliness** check that today is a
separate `git status --porcelain`. Where it would live: this repository's workbench extension, since the
checklist asks that a tool the repository adds to a session lives there. What it must not do is become a
standing measurement apparatus: it answers one question — what does the checker say about these paths now — and
writes nothing. The check that it earned its keep: re-run the nested count after a session that used it and
compare the number of scripts carrying `gofmt -l` beside a test run (34 here) against the calls the door took.

**3. A note attached to a task row carried a fact about the tree that the row itself contradicted.** The row
note said the package had no package note; the row's own file list named that very file; `ls -l` answered
1 059 bytes, 17 lines. The repeated act: a row is written with notes that summarise an earlier turn from
memory, and the tree moved or was never looked at. The cheap guard is in the writing door, not in the agent's
habits: when a row carries a `files` list, the door knows those paths, so it can refuse a note that denies the
existence of a path the same row names, and name the check that would settle it. Measured here: 1 sighting in
one session, out of 2 row writes and 9 row closes — small, and the fix is a sentence plus a comparison in a
tool that already holds the file list.

**4. A log counter printed a window that had no width and a count whose name promised the wrong thing.** Two
calls to `service_journal` answered "window: since 40 minutes ago, t=… 05:55:18 .. t=… 05:55:18 (1 lines
read)" — the printed range collapses because it is built from the matched lines, and "lines read" is really
"lines the filter kept". This is the counter-class defect the previous analysis named three times in one
session, seen here in a tool of this machine. The fix is in the answer's text: name the span actually scanned
separately from the span of the matches, print both counts (lines read, lines matching, lines dropped as quoted
payload), and never print a floor as a total. The unit that lets it travel is the same one the tool already
takes: the pattern, the window, and the source (which log, which filter).

**5. A script death wastes a batch, and the instrument counts it as one line.** 14 script deaths in this
session, and of those 5 were syntax in the script text — the hazard the machine's own rules already name (text
meant for another program folded into a script; here a Go raw string whose backticks ended a JavaScript
template literal), and 6 were edit anchors read from memory instead of from the file. Under a wrapper the
waste is wider than one call: the calls that death would have made never appear anywhere. The narrow rework is
again in the instrument: classify script deaths by cause (syntax in the script, sandbox member not present,
edit anchor not found, partial apply) with one fixture each in `session-scan.test.mjs`, so the next run can
say whether the quoting habit is shrinking instead of printing "tool reported an error" fourteen times under
one label.

## What this note does not claim

No claim here rests on a session other than this run: 239 visible calls, 460 nested, 14 script deaths,
24 planning-door calls against 1 planning-file shell read are all from the one record named at the top. The
nested counts come from script text, so the shell-shape counts are a ceiling, not a count of commands that ran
— that is the label the numbers carry here, and it is why the rework in finding 1 has to do the extraction
properly rather than let this one stand as the measurement.

The nested-layer reading is kept beside this note as a hand tool, so the numbers can be re-run without being
written again:

```bash
node openspec/changes/archive/2026-11-18-run-ending-policy-belongs-to-the-extension/research-agent-surface-2026-11-18.mjs "$f"
```

It imports the classifiers `session-scan.mjs` exports, so the classes are the machine's own. The counts it
prints over script text are a ceiling, and the note labels them as one. It writes no file and needs no install
step.

(Re-run the same reading over the record a later session leaves: on 2026-11-18, after this note was first
written, it printed 241 scripts rather than 238 — the extra scripts belong to the analysis itself.)
