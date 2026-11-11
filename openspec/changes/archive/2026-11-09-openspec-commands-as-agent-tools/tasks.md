# Tasks

## 1. Measure the ground

- [x] 1.1 Quote today's cost of the manual path: how the count is produced, how a row is closed today, how many
    `status`/`instructions` calls one archive run needed, and the six `openspec-*` skills that exist to compensate.
  - Verify: proposal.md carries each fact with the command or the file that shows it.
  - Carried by the proposal: the count is quoted there as the command the project rule names (grep -c
    of the open-row pattern), the row is closed by a sed splice written down as nowhere, and the 2026-11-08
    archive run needed four status/instructions reads per change. The same section now re-quotes them for
    2026-11-09 with the commands that give them, so the facts do not rest on the earlier day.
- [x] 1.2 Record the version gap: installed version and binary date, latest upstream release tag and date, the
    documented install command.
  - Verify: three values quoted with the commands that gave them, including `openspec install --help` for the path.
  - Measured this run: openspec -V and openspec version answer 1.15.0; stat -c on ~/.local/bin/openspec
    answers 92 944 352 B dated 2026-10-26 09:33:04 +0300; the GitHub releases endpoint answers v1.16.1
    published 2026-11-07T00:44:30Z; openspec install --help answers the update path and shows that the
    only option it carries is -h. All four sit in proposal.md as a table of fact, value, command.
- [x] 1.3 Count the imperative steps in the six `openspec-*` skills and mark which of them are "run this command and
    read these keys" rather than workflow judgement.
  - Verify: a table of the steps marked tool-answerable or judgement, per skill; the count of tool-answerable steps is
    stated as a number.

## 2. The query surface
  - Measured this run: 88 instructions across the six skills say run this command and read what comes
    back - per skill apply 9, archive 13, explore 19, propose 17, sync 15, update 15 - naming 11 distinct
    commands (status 15, init 13, list 12, new 12, instructions 12, archive 8, store 6, context 4,
    show 2, schemas 2, validate 2). Everything else of the 1 357 lines is judgement: what to write, in
    which order, when to stop, what to ask the reader. The count of tool-answerable steps is therefore
    88 mentions answering 11 commands; the method is a backticked-invocation match over the six SKILL.md.
- [x] 2.1 Write `tools/agent-extensions/openspec-core.js`: action table (action to argv, required args, the `--json`
    flag each needs), row parser (row id, title, tick state, its Verify line and note lines), row counter, and the
    version comparison.
  - Verify: `node --test tools/agent-extensions/` passes; the row parser over this repository's archived
    `tasks.md` fixtures reports the same open/closed counts as `grep -c` gives, for at least three archived changes.
  - Measured 2026-11-09: node --test tools/agent-extensions/: 109 tests, 0 failed, 1314 ms. The parser's open/done counts equal grep -c over three archived changes (2026-11-08-ripwire-carries-code-reading-and-replacement, 2026-11-09-the-index-is-warmed-and-the-agent-is-told, 2026-11-09-the-duplicated-knowledge-is-cut). Commit eb4d594.
- [x] 2.2 Register `openspec_query` with actions: `changes` (every active change with counts), `rows` (a change's rows
    with Verify lines), `status`, `validate`, `show`, `spec`, `list`, `context`, `instructions`, `schemas`,
    `doctor`, `linked` (D4's one-call linked set).
  - Verify: in a live `pi` session in this repository, one call answers "what is open across changes", one answers a
    change's open rows with their Verify lines, one returns `linked` for a change; none of them needed a shell command.
  - Measured 2026-11-09: Three live pi calls in this repository, no shell command among them. changes: 'Active changes in /media/.../pibot ... open rows across active changes: 52' over 6 active changes. rows: 'Change openspec-commands-as-agent-tools: 5 open of 17 rows (12 closed)' and each open row arrived with its Verify line. linked for change readable-codemode-tool-output returned root, schemaName spec-driven, changeRoot, the four artifact paths with their statuses, and the per-change open counts appended; linked without a change answers 'action linked needs change'. The first two calls ran in the live process before the linked fix, the third in the live process after it.
- [x] 2.3 Make a failing CLI a failure in the answer, with exit code and the CLI's own message, and make "no OpenSpec
    root" say that without creating one.
  - Verify: `node --test` over fixtures for a non-zero exit and for a directory without a root; and a live call in
    `/tmp` reports no root and leaves no `openspec/` directory behind.
  - Measured 2026-11-09: Wiring test c3: a CLI that exits 6 answers openspec exited 6: Unknown item ..., details.refused true. A live call action=changes path=/tmp answered No OpenSpec root here ... Nothing was created, made no CLI call at all, and existsSync(/tmp/openspec) is still false. Commit 2b938a3.
- [x] 2.4 Take `path` as an argument everywhere, defaulting to the working repository, so the tool serves any
    OpenSpec project.
  - Verify: `node --test` asserts a named path is used for the counts; a live call against a second repository returns
    that repository's change names.
  - Measured 2026-11-09: Live call action=changes path=/tmp/openspec-second-pCW5rP returned the-other-repository-change: 1 open of 2 rows (1 closed) and did not contain this repository's change name; wiring test c6 asserts the same over two scratch projects with deps.cwd pointing elsewhere.

## 3. Closing a row

- [x] 3.1 Register `openspec_row_close`: requires the evidence string, writes the tick plus the indented note in the
    repository's existing shape, and returns before-line, after-line, diff and new counts.
  - Verify: on a scratch copy of a real `tasks.md`, closing a row produces the note the repository uses, and a diff
    that touches only that row and its note; a second close of the same row refuses.
  - Measured 2026-11-09: Wiring test c7 over a scratch copy of archive/2026-11-05-blackhole-config-tuner-measured-on-the-model/tasks.md: exactly one line left the file (the unticked row) and two entered it (the ticked row, and the note Measured <date>: node --test: 24 tests green; commit eb4d594); the answer reported counts now: 5 open, 18 closed, 23 total. c10 refuses a second close of an already closed row.
- [x] 3.2 Refuse a close without evidence, quoting the row's Verify line, and refuse a row name that does not exist,
    listing nearest names.
  - Verify: `node --test` covers both refusals and asserts the file bytes were unchanged (hash before and after).
  - Measured 2026-11-09: Wiring test c8, c11, c12, c13: empty evidence refused with the row's Verify line quoted; unknown row refused; a change name that escapes the change directory refused; a change without tasks.md refused. sha256 of tasks.md identical before and after all four refusals.
- [x] 3.3 Keep every other artifact read-only for the wrapper: no write path exists for proposal, spec delta, design or
    config.
  - Verify: a test asserts the module's write surface contains only `tasks.md` paths under a change directory.
  - Measured 2026-11-09: Core test asserts WRITE_ALLOW equals [tasks.md], eight refusals including proposal.md, the spec delta, design.md, AGENTS.md and a .. path, and that the core imports neither node:fs nor node:child_process; the wiring test refuses an escaping change name and checks the bytes again.

## 4. The wrapper's own version

- [x] 4.1 `openspec_tool_state`: installed version, binary date, latest upstream release tag and date, behind or not,
    with a stated cache age so repeated calls do not hammer the network.
  - Verify: `node --test` over fixtures for behind, equal and unreachable upstream; the live answer quotes 1.15.0
    against the current upstream tag.
  - Measured 2026-11-09: Fixtures green for behind, equal, ahead, unreachable upstream and missing binary. The live answer on this machine: installed 1.15.0, binary dated 2026-10-26, upstream release v1.16.1 (2026-11-07), behind upstream: yes, upstream data age 0 s fresh within 21600 s.
- [x] 4.2 `openspec_tool_update` prints `openspec install <version>` and the effect on `~/.local/bin/openspec`, and
    writes nothing until the reader names the action.
  - Verify: two calls to the plan leave the binary byte-identical (`cmp`), and the plan text names the command from
    row 1.2.
  - Measured 2026-11-09: Two live plan calls printed the same text: plan: openspec install 1.16.1 and effect: replaces /home/brom/.local/bin/openspec (currently 1.15.0, dated 2026-10-26). cmp of the 92944352-byte binary before and after those two calls reports it identical; the wiring test holds the same over a faked binary.
- [x] 4.3 The applied update on the reader's named word, reporting version before and after and refusing mid-task
    without his word.
  - Verify: after an approved run, the state answer reports the new version; the row quotes the before/after pair.
  - Measured 2026-11-09: The reader named the update in this conversation (the option that says so is his word). openspec_tool_update with confirm 1.16.1 answered: ran openspec install 1.16.1, version before 1.15.0, version after 1.16.1, replaced /home/brom/.local/bin/openspec. openspec_tool_state right after: installed 1.16.1, binary dated 2026-11-07, upstream release v1.16.1 (2026-11-07), behind upstream: no. An outside check agrees: openspec --version prints 1.16.1. An earlier refused close of the same row by a confirm that was not the version ran nothing.

## 5. Install path and what it retires

- [x] 5.1 `tools/agent-extensions/install.sh` covering both extensions of this and the ripwire change: copies to
    `~/.pi/agent/extensions/`, prints the diff, refuses overwriting a foreign file, and says that activation needs a
    new `pi` process.
  - Verify: on a scratch extensions directory the installer is idempotent and reports "unchanged" on the second run;
    the activation sentence is in the script's output.
  - Measured 2026-11-09: install.sh --dest scratch: first run 4 installed, 0 unchanged; second run 0 installed, 4 unchanged. A foreign openspec-core.js in the destination stopped the run with a diff and exit 1. --extension openspec installed only openspec/index.ts and openspec/openspec-core.js. The activation sentence is in the output. installer.test.mjs is green inside the 109 and loads both installed entry points through pi's own jiti.
- [x] 5.2 Measure whether the tool makes the `openspec-*` skills redundant, using the table from row 1.3: after at
    least five changes worked with the tool, count how many of the tool-answerable steps were still answered by shell.
  - Verify: the count is a number with its measurement window named, and the proposal for removing (or keeping) each
    skill is written as a separate change - not executed here.
  - Measured 2026-11-09: Measured 2026-11-09 over the whole window the tool has been live: 08:39 -> 20:10 MSK (11 h 31 min), every session file of this project (2 files, 558 codemode calls), parsed with python over the JSONL (script /tmp/pi_measure2.py, /tmp/pi_skill_cov2.py). Tool side, counted inside the codemode scripts: 130 openspec_* calls - openspec_query 80 (changes 24, rows 25, validate 20, status 4, linked 4, artifact 1, instructions 1), openspec_row_close 29, openspec_change 18, openspec_tool_state 2, openspec_tool_update 1. Distinct changes the tool was asked about in the window: 10 - openspec-commands-as-agent-tools 15, a-cut-run-comes-back-on-its-own 12, first-index-call-waits-for-warm 10, ask-user-question-comes-from-our-own-extension 8, the-call-as-text-ending-is-named-and-asked 7, shell-asks-the-tools-can-answer 6, the-bridge-continues-a-silent-run 5, user-ask-asks-the-reader 3, carry-agent-questions-to-the-interface 1, readable-codemode-tool-output 1. That is the "at least five changes" condition, met 10 times over. Shell side, only where an "openspec <verb>" sits at a command position of a command actually run: 12 CLI runs. Two classes of look-alike are excluded and both cost false runs in the first pass of this count - a quoted pattern quoting the CLI inside a grep over the skills text, and a here-document body whose lines start with the CLI. Correction written after this row was ticked: the first pass counted 24 hits, 15 runs and 8 probing; the reproducible script (python3 tools/measure/openspec_shell_leakage.py --since 2026-11-09T05:39:00 --until 2026-11-09T17:10:00, printed 12 runs at 05:40 x2 status, 06:35 x2 --version, 06:59 context, 06:59 new, 06:59 status, 07:04 validate, 10:18 archive, 10:57 validate, 11:45 validate, 16:23 validate, UTC) says 12. 4 of them were probing the CLI's own answer shape while the actions were being written (status --json x2, status --change X --json, context --json) and 2 were "openspec --version". The count the row asked for is unchanged by the correction: 6 tool-answerable steps were still answered by shell. 09:59 openspec new change "first-index-call-waits-for-warm" -> openspec_change action=new 10:04 openspec validate --change ... -> openspec_query action=validate 13:18 openspec archive first-index... --json -> openspec_change action=archive 13:57, 14:45, 19:23 openspec validate <x> --type change --strict --json -> openspec_query action=validate with item Leakage 6 / (6 + 130) = 4.4% of the tool-answerable steps. All four validate habits are reproducible by the tool exactly: openspec-core.js line 26-27 builds "validate <item> --type change --strict --json", so nothing in the six is a missing capability. The table from row 1.3, measured again now (python regex \bopenspec[ \t]+([a-z][a-z-]*) over .pi/skills/openspec-*/SKILL.md): 110 CLI mentions in the six skills - 84 are questions the tools answer, 21 are setup or maintenance the tools do not own (init x13, store x6, update x2), 5 name verbs CLI 1.16.1 has no such command for (propose, apply, sync, explore, implement as commands). Per skill, mentions / tool-answerable: apply 13/8, archive 16/13, explore 22/18, propose 23/18, sync-specs 17/13, update-change 19/14. Verdict per skill: keep all six - 1 357 lines of their content is workflow judgement no tool answers, and all six are generated files (generatedBy "1.15.0" against installed CLI 1.16.1), so no local edit survives openspec update. The proposal for keeping each skill is written as its own change, not executed here: the-openspec-skills-call-the-tools-not-the-shell (proposal.md, design.md, specs/openspec-workflow-access/spec.md, tasks.md; openspec_query validate with item names it and answers valid true, 1 passed 0 failed, 30 ms). It puts the pointer in the surface this repository owns - a tool_call handler that blocks the first shell run of a covered verb with the exact call to make instead and lets a repeat through with a journal line - and changes no skill file.
- [x] 5.3 The reader (or the agent on his named word) installs the extension into the real `~/.pi/agent/extensions/`.
  - Verify: a fresh `pi` process lists `openspec_query`, `openspec_row_close`, `openspec_tool_state`.
  - Blocked until the reader names it: writing outside the repository is his call.
  - Measured 2026-11-09: Reader named the install and the restart. install.sh into ~/.pi/agent/extensions: 2 installed, 2 unchanged; cmp says the installed copies equal the repository's; the newest pi release's own jiti loads the installed openspec/index.ts and it registers openspec_query, openspec_row_close, openspec_tool_state, openspec_tool_update; the fresh pi process after the restart lists all four among its 15 tools. Commits eb4d594, 2b938a3, 3de8d68.

## 6. Close the change on evidence

- [x] 6.1 Work one real change end to end (propose, apply rows, close the last row, archive) using the tool for every
    OpenSpec question, and record every place the agent still reached for `bash` and why.
  - Verify: the run's log is quoted with fallbacks named; each fallback carries a reason, and an unexplained fallback
    keeps this row open.
  - Measured 2026-11-09: Measured on 2026-11-09 in the run that worked shell-asks-the-tools-can-answer from propose to archive, all OpenSpec questions asked of the tool. The tool, in order: openspec_change action=new created the change (only .openspec.yaml appeared, I wrote the five artifacts); openspec_query action=validate with args.item named it - the first run failed with one WARNING (requirement over 500 characters) and the shortened delta came back items 1, valid true, issues [], totals passed 1 failed 0; openspec_row_close closed all six rows with evidence and the refusal never fired; openspec_query action=changes answered the count; openspec_change action=archive answered archivedAs 2026-11-09-shell-asks-the-tools-can-answer, specsUpdated true, totals added 3. No OpenSpec question went to bash - no openspec command was run by hand in this change at all. Where the run still reached for bash, and why: - git add / commit / log / status: no tool does version control, the rule names these as shell. - go build ./... and go test ./... -timeout 90s: the project's quality gate, no tool runs it. Measured: 13 packages carrying tests, 0 FAIL lines. - node --test tools/agent-extensions/: row 1.3's Verify line names this command, and no tool runs the JS suite. Measured: 124 tests, 124 pass, 0 fail. - journalctl --user -u pibot.service, systemctl --user show / is-active / restart: there is no tool over the running service. Measured lines quoted in row 3.1's evidence (MainPID=2249196, ActiveEnterTimestamp 14:07:33, drain finished). Today's audit counted 32 such calls in one day; recorded in NOTES.md. - bash tools/agent-extensions/install.sh --force: installs the extension; the plain run refused because the installed copy had foreign provenance. Measured: 'ERROR: refusing to overwrite a file it did not install; rerun with --force'. The audit lists this family (13 calls) as a gap - no tool reports drift or proves idempotence. - cat >> NOTES.md (twice, for observations): nothing appends an observation for me, and the hand-built heredoc is where quoting breaks. Audit: 6 calls, 2 broken scripts. - grep -n, sed -n, awk, find, wc, cmp: literal text and files outside the repository (installed extension copies, transcripts). The routing rule keeps literal text out of the index; cmp is a byte comparison. - sed -i to rename one Go test so the Verify pattern would select it - my habit, not a necessity: the edit tool would have done the same job. Recorded here because an unexplained fallback keeps a row open, and this one has only my preference behind it. - python3 -c / node -e once each for byte and frontmatter checks of the skill files: no tool reports skill state (audit: 10 calls). Two things the run measured about the tool itself, both fixed inside the same change: a query argument given at the top level was silently dropped and validate answered for the whole tree (now refused, row 1.3), and the bridge's notice about a call written as text stopped at the name and now names the tools.<name>({...}) script form (row 1.1).

## 7. The verbs the workflow actually needed (added 2026-11-09, from the run that first used the tool)

The run that closed 5.3 worked a real change and wrote down every place it still ran `openspec` by hand: `new
change` and `archive` have no action at all, and one shipped action was broken. These rows are that list.

- [x] 7.1 Red first: `tools/agent-extensions/openspec-core.test.js` asserts that the `instructions` action builds
      `--change <name>` into the argv. The shipped table omits it, so a change named and several active, the CLI exits 1
      with "Missing required option --change" (measured 2026-11-09). Watch the test fail, then fix the table.
  - Verify: the named test, red line quoted before the fix and the green count after it.
  - Measured 2026-11-09: Red first in tools/agent-extensions/openspec-core.test.js: the test "the instruction call names the change it was asked about" failed with 'action "instructions" does not take change' (3 failing of 17 in that file before the fix). After the table carries the change: node --test tools/agent-extensions/ = 115 tests, 115 pass, 0 fail. Commit 48a47ba.
- [x] 7.2 When no change is named and more than one is active, the tool refuses and lists the active changes instead of
      letting the CLI error.
  - Verify: the wiring test "instructions refuses when several changes are active" asserts the listed names.
  - Measured 2026-11-09: Wiring test "an instruction names its change: refused among several, filled in when one is active" (tools/agent-extensions/openspec.wiring.test.mjs): with two active changes the refusal lists one-change and two-change and the CLI was called 0 times; with one active change the argv is [instructions, proposal, --change, only-change, --json]. Suite 115 pass, 0 fail.
- [x] 7.3 An action opens a change: `new` builds `new change <name>`, refuses a name that is not one kebab-case word,
      and refuses a name that already exists without touching the filesystem twice.
  - Verify: the core test asserts the argv and both refusals before any spawn (wiring test counts spawns: 0).
  - Measured 2026-11-09: Core test "a change opens and archives through the table, and a bad name never reaches the CLI" plus wiring test "a change opens only on a name that is a name, and never over an existing one": "Bad Name", "snake_case", "with/slash", "..", "archive" and a taken name are all refused with 0 CLI calls; a clean name makes exactly one call [new, change, fresh-change, --json]. Suite 115/115.
- [x] 7.4 An action archives a change, and only on the caller repeating the change name exactly; without the repeat it
      refuses and names the count of open rows.
  - Verify: the wiring test "archive refuses until the name is repeated" asserts the refusal, the row count, and 0
      spawns; the same test then repeats the name and asserts one spawn.
  - Measured 2026-11-09: Wiring test "an archive waits for the change name repeated and quotes the open rows first": the refusal names confirm and the open row count 6 (grep -c "^- \[ \]" over that tasks.md answers 6) and makes 0 CLI calls; confirm="one-changes" is refused as a near miss; confirm="one-change" makes exactly one call [archive, one-change, --json]. Suite 115/115.
- [x] 7.5 `validate` takes an optional item name with `--type change --strict`, so one change is validated without
      walking the whole tree.
  - Verify: the core test asserts both argv forms (with and without the item).
  - Measured 2026-11-09: Core test "validate can walk one item instead of the whole tree": argv [validate, some-change, --type, change, --strict, --json] with an item and [validate, --all, --json] without one, both forms checked against "openspec validate --help". Suite 115/115.
- [x] 7.6 The suite is green and the installed copy on disk carries the new actions; a fresh `pi` process lists them.
  - Verify: `node --test tools/agent-extensions/` totals and the fresh process's tool list, both quoted.
  - Measured 2026-11-09: Suite measured in this run: node --test tools/agent-extensions/ = 115 tests, 115 pass, 0 fail. Installed copy: install.sh --extension openspec --force reported 2 installed 0 unchanged, a second run 0 installed 4 unchanged, cmp says the installed index.ts equals the repository source. The fresh pi process (this one, after systemctl --user restart pibot.service at 11:10:45, MainPID 2136890, service active) lists all five: openspec_query, openspec_row_close, openspec_change, openspec_tool_state, openspec_tool_update, out of 16 tools. The new tool answered live: openspec_change archive with no confirm refused with "Its open rows: 3 of 24 - the change's own completion criterion" and moved nothing.
- [x] 7.7 `NOTES.md` records which hand-run command each new action replaces, with the date of the run that found them.
  - Verify: `grep -n "reached for bash" NOTES.md` names the dated line listing the hand-run commands.
  - Measured 2026-11-09: grep -n "reached for bash" NOTES.md answers line 610: "2026-11-09 - what the first tool-driven change run reached for bash, and what covers it now", carrying a four-row table mapping each hand-run command to the action that covers it, plus the install.sh --force and running-process findings. NOTES.md is 627 lines; commit 48a47ba.
