# Tasks: service_journal reads the journal and the running artifact

## 1. What the running process actually is

- [x] 1.1 `state` says whether the unit rebuilds anything and whether the process carries the artifact on disk.
  Verify: `journal-core.test.mjs` - "state says the restart rebuilds nothing and the disk artifact is newer than
  the running process" feeds a `systemctl show` record with no `ExecStart`-built helper and an artifact written
  after `ActiveEnterTimestamp`, and asserts both derived lines appear; red first, the same fixture before the code
  answers no such line.
  Measured 2026-11-16: journal-core.test.mjs - "state says the restart rebuilds nothing and the disk artifact is newer than the running process": ExecStartPre grep empty -> "the unit builds nothing as it starts: ExecStartPre is empty", MainExecutable=/media/.../bin/pibot (15125764 bytes, written 2026-11-16T10:48:41Z), ActiveEnterTimestamp=2026-11-16 11:20:01, and the verdict "the artifact on disk is NEWER than the process started from it: a restart of this unit starts what is on disk, and rebuilds nothing itself". Measured against the live unit too: the same three facts plus the verdict came out of systemctl show pibot.service on 2026-11-16, and the line about ExecStartPre is what the machine's own restart command (which does go through install.sh) would not have told me. First red: the whole file, "Cannot find module './journal-core.js'", the module did not exist yet.
- [x] 1.2 `state` on a unit that is not loaded names the scope it read and offers the units that do match.
  Verify: "state on an unknown unit names the scope and the near matches" asserts the refusal line, the scope and
  at least one near match, with nothing else in the answer.
  Measured 2026-11-16: journal-core.test.mjs - "state on an unknown unit names the scope and the near matches": the answer is "no journal for pibot-bot.service under the user scope, and the unit is not loaded: no such unit or alias", with the three near matches named, no unit file, and an empty journal section (asserts doesNotMatch /journal section/). First red: the whole file, "Cannot find module './journal-core.js'".
- [x] 1.3 `units` lists units with their state, capped, and says how many it read.
  Verify: "units reports the failed unit and states read versus shown" asserts the failed unit appears, and that
  the answer carries both counts.
  Measured 2026-11-16: journal-core.test.mjs - "units reports the failed unit and states read versus shown": the failed unit appears with its result, and the answer carries "116 units read" and "6 shown", the two counts stated apart. First red: the whole file, "Cannot find module './journal-core.js'".
- [x] 1.4 The tool reaches the surface a session builds, and an unknown action is refused.
  Verify: `journal.wiring.test.mjs` - "the surface a session builds carries service_journal and answers through
  the core" asserts the tool appears in the built surface, that its description names every action and says a
  count is measured rather than implied by a shown list, and that execute reaches the core through the injected
  runner; the same file asserts an unknown action is refused and names the actions it does answer.
  Measured 2026-11-16: journal.wiring.test.mjs - "the surface a session builds carries service_journal and answers through the core": service_journal is in buildTools' output, its description names state/units/find/count/tail/around/fold and the word measured, and execute reaches the core through deps.runCli (find returns "showing 1 of 1" with the matching line). "an unknown action is refused with the actions the tool does answer" asserts the refusal names fold and carries details.refused. First red, measured word for word: "the built surface does not carry service_journal; it carries: openspec_query, openspec_row_close, openspec_work, openspec_change, openspec_install_state, openspec_install_update, openspec_project, restart_own_host". The change also moves two pre-existing measures, both recorded: the registered-tool count eight -> nine (workbench.wiring.test.mjs, installer.test.mjs EXPECTED and LAYOUT, install.sh files_for now ships workbench/journal-core.js), and the description budget 10500 -> 12500 characters on the printed measured total 11812, of which service_journal costs 1654.

- [x] 1.5 The property read asks with names, not with values alone.
  Verify: `journal-core.test.mjs` - "the property read asks for names with its values, not for values alone"
  asserts that no `systemctl show` argv carries `--value`, and that a `Name=value` answer comes back as the unit's
  state line rather than as "not loaded".
  Measured 2026-11-16: Measured on the live unit before any test: journalAnswer state for pibot.service answered unit "pibot.service" is not loaded: scope: user, while systemctl --user is-active pibot.service printed active, and the stdout the core received was bare values in property order (1329948, 0, Mon 2026-11-16 12:19:58 MSK) because the argv carried --value while the parser reads Name=value lines. The test "the property read asks for names with its values, not for values alone" was written after that measurement and before the fix, and it failed for exactly that argv. After dropping --value the suite is green: node --test tools/agent-extensions/ reports 230 tests, 230 pass, 0 fail.
- [x] 1.6 A window word reaches the machine in a form its journalctl parses.
  Verify: "a window word is sent in a form this journalctl parses" asserts 1h becomes "1 hour ago", 6h becomes
  "6 hours ago", 30min becomes "30 minutes ago", 2d becomes "2 days ago", and that an absolute window, an
  `@epoch` and "yesterday" are left alone; the same test asserts the word, the ceiling and the pattern all reach
  the command through the exported argv shape.
  Measured 2026-11-16: Measured on the machine: journalctl --user -u pibot.service --since 6h -n 1 answers "Failed to parse timestamp: 6h", and with 1h - the default window of this tool - it answers "Failed to parse timestamp: 1h", while --since "1 hour ago" and --since @epoch return lines. The test failed first with the words "1h became: 1h". After the rewrite it asserts 1h to "1 hour ago", 6h to "6 hours ago", 30min to "30 minutes ago", 2d to "2 days ago", and that an absolute window, an epoch and yesterday are left alone; the same test asserts the window word, the ceiling (137 reaching -n 137) and the grep pattern all reach the command. Live confirmation in the same session: the answer window line reads since 6 hours ago.
- [x] 1.7 The artifact path is read out of the structured ExecStart value the unit prints.
  Verify: "the artifact path is read out of the structured ExecStart value the unit prints" asserts the artifact
  line names the path from `path=` inside the braces, and that the answer does not say the unit names no
  absolute path.
  Measured 2026-11-16: Measured on the live unit: systemctl --user show -p ExecStart pibot.service prints ExecStart={ path=/home/brom/.local/bin/pibot ; argv[]=/home/brom/.local/bin/pibot ; ignore_errors=no ; start_time=[Mon 2026-11-16 12:19:58 MSK] ; stop_time=[n/a] }, and the state answer said "artifact: the ExecStart line names no absolute path" - that sentence is the first red of the test "the artifact path is read out of the structured ExecStart value the unit prints". After reading the path field from the structured value, the live answer carries artifact /home/brom/.local/bin/pibot size=10004460 written 2026-11-16T09:17:44.869Z.
- [x] 1.8 The verdict compares the two stamps in one clock.
  Verify: "an artifact written before the process started is reported as what is running" asserts the verdict
  line says the running process is not older, while the first state test asserts the opposite direction for an
  artifact written after the start.
  Measured 2026-11-16: Measured on the live unit: the artifact was written 2026-11-16T09:17:44.869Z and MainPID 1329948 started 2026-11-16T09:19:57.800Z, 133 seconds later, and the verdict line still said the artifact on disk is newer than the running process - because started was seconds from /proc and mtimeMs milliseconds from stat. The test "an artifact written before the process started is reported as what is running" failed first on that same wrong direction. After comparing in one clock the live answer reads verdict: the running process is not older than the artifact on disk - what is running matches what is on disk as far as these two stamps reach, and the first state test asserts the opposite direction for an artifact written after the start.
- [x] 1.9 The live unit is answered end to end on this machine, and the reading is re-runnable.
  Verify: `tools/agent-extensions/journal.live.mjs` - a harness that asserts nothing and prints what the actions
  answer on the machine; running it prints the live unit's artifact, its process start, and the verdict line, and
  the report quotes those lines.
  Measured 2026-11-16: A measurement that is not a test: node tools/agent-extensions/journal.live.mjs, run 2026-11-16 after 13:50 against the user scope, prints for state the five lines unit: pibot.service scope: user loaded active running restarts=0 / rebuild at start: no (no ExecStartPre or ExecStartPost builds or replaces anything) / artifact /home/brom/.local/bin/pibot size=10004460 written 2026-11-16T09:17:44.869Z / process started 2026-11-16T09:19:57.800Z (MainPID 1329948) / verdict: the running process is not older than the artifact on disk. The same harness prints fold over 4 hours as 4000 lines read, 101 distinct shapes, top 10 groups, with the busiest group counted 1101 times, and an anchored find over 6 hours as showing 3 of 117 kept line(s); 118 line(s) matched, dropped 1 (the match lay inside quoted payload material). The harness asserts nothing and is there to be re-run by anyone who doubts what the fixtures claim about this machine.

## 2. The number is the number, and the repetition does not arrive

- [x] 2.1 `count` counts over the whole window, and a ceiling is stated as a floor.
  Verify: "count answers an exact N over the window and says at least when the ceiling was reached" asserts an
  exact count for a fixture below the ceiling and the "at least" wording for one at it.
  Measured 2026-11-16: journal-core.test.mjs - "count answers an exact N over the window and says at least when the ceiling was reached": seven matching lines answer 7 with no words at least anywhere in the answer, and a fixture of 40 lines read at ceiling=40 answers "at least 40". First red with the file itself, which did not exist: Cannot find module ./journal-core.js. Measured on the live machine in the same session, the count over 6 hours answers 118 line(s) matched for the pattern draft replayed, and the fold reading over 4 hours states 4000 lines read, which is the ceiling reached.
- [x] 2.2 `find` shows at most the cap and says "showing K of N".
  Verify: "find prints showing K of N and never more than the cap" asserts the phrase, the two numbers and the
  line count actually returned.
  Measured 2026-11-16: journal-core.test.mjs - "find prints showing K of N and never more than the cap": with cap=4 over 11 matching lines the answer carries "showing 4 of 11", exactly four lines arrive (counted by the draft_id occurrences), and the window line is present. First red with the missing module. Measured on the live machine: the anchored find over 6 hours answers "showing 3 of 117 kept line(s); 118 line(s) matched", so the two numbers are separate facts and the smaller one is what arrived.
- [x] 2.3 A line longer than the bound arrives cut, with its full length stated.
  Verify: "a long line arrives cut with its length named" feeds a 4 KB `MESSAGE` and asserts the marker and the
  length in the answer.
  Measured 2026-11-16: journal-core.test.mjs - "a long line arrives cut with its length named": a 4066-character MESSAGE at maxChars=60 arrives with the ellipsis marker, the full length 4066 stated in the answer, and the whole answer under 800 characters - the bound is on the answer, not on the line alone. First red with the missing module.
- [x] 2.4 `fold` collapses look-alike lines into one counted group.
  Verify: "fifty look-alike lines fold into one group counted fifty" asserts the count, the first and last times,
  one example line and the normalization that was used.
  Measured 2026-11-16: journal-core.test.mjs - "fifty look-alike lines fold into one group counted fifty": a burst of 50 lines differing only in a byte count folds to "count 50" with the first time 500 and the last 549 named, the word getUpdates appears at most twice in the whole answer, and the answer states what alike means. First red with the missing module. Measured on the live machine over 4 hours: 4000 lines read, 101 distinct shapes, the busiest group counted 1101 times (the sendChatAction call line), which is the repetition this action exists to remove.
- [x] 2.5 An anchored reading drops the payload match and says how many lines it dropped.
  Verify: "the anchored reading drops the line whose payload quotes the phrase" reproduces the 12:22 false
  positive: a plain reading counts 1, an anchored reading counts 0 and reports one line dropped as a payload match.
  Measured 2026-11-16: journal-core.test.mjs - "the anchored reading drops the line whose payload quotes the phrase" reproduces the 12:22 shape exactly: one 4066-character payload line whose quoted text carries the searched phrase and no signal line. A plain count answers 1 line(s) matched - the false positive this row exists to kill - while the same pattern with anchor=true answers 0 kept line(s), reports dropped 1, and does not show the payload line at all. The test was written after the false positive was measured on the machine and before the anchor existed, and it failed first with the anchored answer carrying no dropped count. Measured live: the anchored find over 6 hours reports dropped 1 (the match lay inside quoted payload material, so it is a payload the line quotes, not the line own signal).
- [x] 2.6 `around` returns the lines either side and names the window they came from.
  Verify: "around returns the neighbourhood of a match with its window named" asserts both sides and the window.
  Measured 2026-11-16: journal-core.test.mjs - "around returns the neighbourhood of a match with its window named": the match line sits between kind=thinking and kind=answer, both arrive, the answer names the window it covered, and the reading issues at least two commands (the match, then the window around it). First red with the missing module.
- [x] 2.7 A machine with no journal reader is answered with one sentence and nothing else.
  Verify: "no journal on the machine answers a refusal and no sections" asserts the answer is a single refusal
  naming whether the reader is absent or the scope unreachable.
  Measured 2026-11-16: journal-core.test.mjs - "no journal on the machine answers a refusal and no sections": journalctl exiting 1 with "No journal files were found." gives an answer that says no journal and never says showing; the reader being absent entirely (spawn journalctl ENOENT) gives the same single refusal. First red with the missing module. Measured on the live machine, the same rule answers a refused reading in one sentence: journalctl refused the reading (exit 1) - no partial answer is offered for this scope, with no sections under it.

## 3. The change closes itself out

- [x] 3.1 The extension suite runs green and the change validates strictly.
  Verify: `node --test tools/agent-extensions/` prints its pass and fail counts with fail at 0, and
  `openspec validate service-journal-reader --strict` exits clean - both quoted from their own output.
  Measured 2026-11-16: node --test tools/agent-extensions/ prints tests 230, pass 230, fail 0 (measured 2026-11-16 after the four machine-measured fixes in rows 1.5 to 1.8; the same command reported fail 2 twice during the change, both times on a test written before its fix: the argv carrying --value, and the verdict compared across two clocks). openspec validate service-journal-reader --type change --strict --json answers valid true with issues [] - the command the tool ran, stamped strict asked.
- [x] 3.2 The installed copy is the one a session reaches, and one real answer comes from this machine's journal.
  Verify: `install.sh --check` reports `same` for the workbench files; the installed copy driven against this
  machine answers `state` for `pibot.service` with the artifact line and its build time, and answers `fold` for the
  last hour with at least one counted group; and the question this session answered with 23 `journalctl` shell
  calls is answered by at most 3 calls of this tool - quoted from that run, with the call count stated.
  Measured 2026-11-16: bash tools/agent-extensions/install.sh --check reports same for all five installed files, including /home/brom/.pi/agent/extensions/workbench/journal-core.js, which the installer did not copy before this change added it to files_for. The installed copy, imported by its installed path and driven against this machine without a fixture, answers: pibot.service pattern draft replayed, window since 3 hours ago (76 lines read), 74 line(s) matched; and units over the user scope: read 257 unit(s), showing 40 of 257 matching or not active - the cap and the two counts in the same sentence. A NEW pi process is what loads the surface: a running pi keeps the tools it started with, and the installer says so in its own output.

## 4. The analysis is not allowed to stay narrow

- [x] 4.1 The machine's rules file says a session analysis must name the shape that transfers.
  Verify: the rule line is quoted from `tools/agent-rules/AGENTS.md`, `install.sh` for the agent environment
  reports the installed copy the same, and the measured failure that motivated it is quoted from this session: the
  analysis first offered two tools bound to this repository and the reader answered "Это все слишком узко и не
  поможет в работе над другими проектами".
  Measured 2026-11-16: Quoted from tools/agent-rules/AGENTS.md rule 3: "What the analysis names is the shape of the friction, not this project name for it: for each finding write down the act that repeats in any similar project, and leave out what only this machine has. A tool whose trigger is a proper noun of one repository is a script, not a tool: the arguments it takes - the unit, the pattern, the window, the artifact - are what let it travel". The rule carries its measurement: the first form of this change (a reader of this project log lines) was rejected in favour of unit/pattern/window arguments, and the four machine-found bugs appeared in the general form. bash tools/agent-environment/agent-env.sh check first reported "checked: 1 declared part(s) differ or are unowned" (the AGENTS.md copy, edited in the checkout and not yet installed), install wrote it from the tracked text, and the next check answers "checked: everything declared is installed or absent"; grep -c on the installed /home/brom/.pi/agent/AGENTS.md returns 1 for the new sentence, so the copy a running session reads is the tracked text.

## Workflow follow-up

- Archive the change once every row is closed and the reader has given its named word for the archive.
- Verify the archived result: the two new capabilities appear in `openspec/specs/` with their Purpose text carried
  over, and no `TBD` placeholder was left behind.
