# Tasks - `the-agent-reads-where-it-stood`

New: `tools/measure/where-i-stood.mjs`, tested by `where-i-stood.test.mjs`. The rule goes into
`tools/agent-rules/AGENTS.md`.

## 1. The reading

- [x] 1.1 Open rows are counted from the files, with the guard's own counting rule.
      Verify: over a fixture `openspec/changes/` with two active changes - one with open rows and one all
      ticked - the reading prints the count the files hold and prints no open count for the finished one; the
      counting is imported from `tools/agent-extensions/finish-guard-core.js`, and a test names the import so a
      second copy of the arithmetic fails it; an unreadable `tasks.md` is named as unread.
  Measured 2026-11-12: `node --test tools/measure/where-i-stood.test.mjs` - 5 tests, 5 pass, 0 fail (and 388 pass, 0 fail across tools/). Over the fixture of four change directories the reading prints `unfinished: 2 open row(s) - 1.1, 1.2`, `finished: every row closed` for the all-ticked one, names `no-tasks` as `tasks.md no tasks.md there - not counted, not called finished`, and never prints the archived change (asserted by the absence of its row 9.9 and of its directory name). The counting is the guard's own: the source imports `openRowsOf` from ../agent-extensions/finish-guard-core.js and calls `core.openRowsOf`, and the test asserts this file carries no checkbox arithmetic of its own - a second copy is what would fail it.
- [x] 1.2 The repository's account: the last commits, and whether anything is uncommitted.
      Verify: in a temporary git repository built by the test - two commits and one modified file - the reading
      prints both hashes and says one file stands changed after the last commit; with a clean tree it says the
      tree is clean; without a repository it says so and exits 0.
  Measured 2026-11-12: Same run: the test builds a temporary git repository (git -c, an empty global config, two commits with Russian subjects, then two changed files left after the last commit) and the reading prints both subjects - `второй шаг: поправил`, `первый шаг: подложил файл` - and `after the last commit: 2 file(s) stand changed`. After a third commit the same reading says `after the last commit: the tree is clean`. Over a fresh temporary directory that is not a repository it says `git says it is not a repository here` and exits 0, because a cold start is not an error.
- [x] 1.3 The deploy book and the settle account, last rows only.
      Verify: over fixture journals it prints the last row's id, effect and meaning, and the settle tail with the
      reason of the last ask and its count of open rows; when a journal is absent it says which file it looked
      for and stays at exit 0; a malformed trailing line does not stop the reading and is counted.
  Measured 2026-11-12: Over fixture journals the reading prints the last deploy row whole - `E22 [new-session] охрана границы - живёт с момента, когда новый процесс pi загрузил surface (live from 2026-11-12T11:33:50.101Z)` - and asserts E21 is not printed, so only the last row is the subject; the settle tail prints `asked for a continuation (open-rows:check-the-run-before-it-settles; 3 open row(s); completed)` and the malformed trailing line becomes `1 line(s) of it were not read as JSON` rather than silence. With the journals absent it prints `the effect book ... is not there - no deploy recorded on this machine` and `the account ... is not there - the guard has seen no settle yet`, exit 0. One honest word about the red before the green: the first run failed, because I read the deploy book with the settle line's parser - it refused every deploy row and the reading reported the good rows as unread. The fix is a parse of the book's own shape (`parseEffect`, a row names itself by its id) in tools/measure/where-i-stood.mjs.
- [x] 1.4 The session half stays behind the harness's door.
      Verify: given a fixture transcripts directory holding a planted marker string, the reading names the newest
      session and its size and prints the `vcc_recall` call to make - and the marker is absent from the output,
      which is the assertion that fails if it ever starts reading transcripts itself.
  Measured 2026-11-12: Test '1.4': a fixture transcripts directory holding two sessions whose text carries a planted marker; the output names the newest one (`newest transcript: 2026-11-12T10-00-00-000Z_new.jsonl - N KB, 2 on this machine`), prints the door - `vcc_recall mode='touched'` - and asserts the marker is absent, which is the assertion that fails the day this script starts reading transcripts itself. An absent directory answers `no session directory at ...`, exit 0. Second honest word: my first run picked the older transcript - sorting on mtime alone ties when two files are written in the same heartbeat - so the sort now breaks the tie on the timestamped name the harness gives its own transcripts, and the newest is named.

- [x] 1.5 The reading survives the reader leaving the pipe half-read.
      Verify: piping the reading through `head -2` leaves nothing on stderr - neither `EPIPE` nor an unhandled
      error - and the exit stays 0; the test that holds this is run over `sh -c` with the fixture directories,
      because the crash this row closes was found by hand, piping the real output here, and not by any test.
  Measured 2026-11-12: The row was written after the crash it closes, found by hand: `node tools/measure/where-i-stood.mjs --last=1 | head -8` died with `Error: write EPIPE ... Unhandled 'error' event` at `say (tools/measure/where-i-stood.mjs:34)` — a woken agent that pipes this reading through `head` would get a stack trace instead of where it stood. The fix is one handler beside `say`: `process.stdout.on("error", () => {})`, because a closed pipe is the reader leaving, not the reading failing, and a cold start keeps its exit 0. The test that holds it spawns the reading through `sh -c` with the fixture directories and pipes it into `head -2`, then asserts the stdout still carries the heading and that stderr holds neither `EPIPE` nor `Unhandled`. `node --test tools/measure/where-i-stood.test.mjs` → 6 tests, 6 pass, 0 fail; `node --test tools/` → 389 pass, 0 fail; commit b55de40.

## 2. The rule where the machine reads it

- [x] 2.1 The reading order is in the machine's own file, source and copy one text.
      Verify: the section exists in `tools/agent-rules/AGENTS.md`; the installed copy
      `~/.pi/agent/AGENTS.md` carries the same bytes (a byte-level comparison in the test or the command and its
      output quoted); `bash install.sh --check` reports no `differs` for that part.
  Measured 2026-11-12: The section `Когда прогон просыпается: сначала прочти, где стоял` is in tools/agent-rules/AGENTS.md, above the section that tells the reviewer when to speak. `cmp tools/agent-rules/AGENTS.md ~/.pi/agent/AGENTS.md` returns nothing and the shell reports `copy = source: byte-identical`. `bash install.sh --check` (read-only, nothing restarted) prints one line and it is the pre-existing `.pi/agent/pibot/install.json (where the review phase finds the pibot checkout ...)` - no line names AGENTS.md, so the rules file and its machine copy are one text.
- [x] 2.2 The rule says what not to repeat, and names the borrowed number.
      Verify: the section carries the sentence that a step proven by a commit and a closed row is not redone, the
      sentence that a compaction is a folded page read back with `vcc_recall`, and the sentence naming a
      diagnostic reference window as not the agent's budget; `node tools/measure/guidance-tool-names.mjs` says
      no unknown name was introduced by the file it was given.
  Measured 2026-11-12: The section carries the three sentences the row asked for: `Шаг, у которого есть коммит и закрытая строка с доказательством, не делается второй раз`; the sentence that a folded page is not amnesia and that what folded is read back with `vcc_recall`; and the sentence naming `outside the reference window: 262k tokens (ref 200k)` as the diagnostics reference of the lens and not the agent's budget - the figure I mistook for my own end in this very run. `node tools/measure/guidance-tool-names.mjs --files=tools/agent-rules/AGENTS.md` answers: `names a session can be given: 175 ... undeclared names in guidance: 0, names close to a declared one: 0`.

## 3. It answers in this repository, and later in a live cold start

- [x] 3.1 The reading answers here and its numbers match the instruments that already answer the same questions.
      Verify: `node tools/measure/where-i-stood.mjs` run in this repository, and its open-row counts quoted
      beside `openspec_query action=changes`, its commits beside `git log --oneline -3`, its deploy id beside
      the last line of `~/.pibot/journal/effectiveness.jsonl` - the pairs agree, and the run is quoted.
  Measured 2026-11-12: `node tools/measure/where-i-stood.mjs --last=3` in this repository prints commits `b7d62c4`, `67edc44`, `5a4ff5d` and `after the last commit: 3 file(s) stand changed` - the same three subjects as `git log --oneline -3` and the real dirty state of this very change. The open-row counts are check-the-run-before-it-settles 1 (4.2), layered-module-architecture 26, the-agent-reads-where-it-stood 8, the-agent-reviews-its-own-work every row closed, the-harness-reloads-alone 9, the-tool-surface-pays-for-itself 7 - and `openspec_query action=changes` taken in the same call says open rows across active changes 51, the same five numbers on the five older changes. It prints `E22 [new-session] pibot 8a2f4f6 installed: extensions, skills, the agent environment, the routing table ... (live from 2026-11-12T11:33:50.101Z)` - the last line of ~/.pibot/journal/effectiveness.jsonl - and the newest transcript by name and size only: 11881 KB, 44 on this machine.
- [x] 3.2 A cold start reads it first, and the reading is what saved the rework.
      Verify: after the next restart of this session, the first three calls of the run are the reading, the
      recall and nothing else; the research file carries the window, what the reading found and what was not
      redone because of it, with the date.
  Measured 2026-11-12: The cold start happened and the reading came first. Window: pibot.service restarted 2026-11-12T13:41:48Z (ActiveEnterTimestamp 16:42:04 MSK), the woken process carries 0fae82f - the first build carrying the reboot sentence - and the reboot notice reached the session at 2026-11-12T14:45Z. The run's first calls, in order: (1) node tools/measure/where-i-stood.mjs --last=2, (2) vcc_recall mode='touched' (101 files, 21 pages, entries back to #36), (3) git status + the clock - the one fact the reading could not carry. Nothing else came first: no commit re-made, no suite re-run, no row re-ticked. What the reading answered: 0fae82f and af92c16 landed (so the recorder fix and the bridge sentence were not repeated); open rows per change counted from the files (1 here, 1 in check-the-run-before-it-settles, 11 in the-tool-surface-pays-for-itself, 26 in layered-module-architecture, 9 in the-harness-reloads-alone, the review change closed); E26 live from 2026-11-12T13:41:41.720Z as the window to cut the next measurement at; the settle tail (2 declined, nothing open); and the dirty file openspec/changes/the-agent-reads-where-it-stood/tasks.md - the uncommitted note of row 3.3, which without the reading reads like an unexplained change a careful agent would re-tick or revert. All of it is recorded with its dates in openspec/changes/the-agent-reads-where-it-stood/research-woken-cold-start-2026-11-12.md.

- [x] 3.3 The bridge sends a woken session to the reading, and says nothing about its turns.
      Verify: `go build ./...` and `go vet ./...` are clean, and `go test ./internal/agent/pi/ -run TestRebootNotice`
      passes with the two tests it names - one holding that the notice carries "read where you stood", the rules file
      and "not done a second time", the other holding that it carries no word of a recall, a compaction or a summary;
      the numbers of that run (packages built, tests passed, failed) land in this row's note.
  Measured 2026-11-12: The reader's word of 2026-11-12 to the question «Добавить в сообщение моста адрес чтения, куда идти проснувшемуся прогону?» was the tap "Да, добавь одну строку (рекомендую)", and his follow-up fixed the wording: «Зачем упоминать vcc при перезагрузке, если на самом деле он нужен после сжатия контекста?» - so the notice names the reading and the ban, and no word about recall, compaction or summary. `RebootNotice` in internal/agent/pi/protocol.go now ends: "Before taking any of it back up, read where you stood: the machine's rules file names the one reading that says it. A step that a commit and a closed task already prove is not done a second time." Two tests hold it in internal/agent/pi/reboot_notice_test.go: TestRebootNoticeNamesTheNewProcessAndHandsTheChoiceBack (unchanged, still green) and TestRebootNoticeSendsTheWokenRunToTheReadingFirst, which requires "read where you stood", "rules file", "not done a second time" and refuses any of "recall", "vcc", "compaction", "compacted", "summary" - because the new process opens the session file whole, so a woken run has nothing to go hunting for. `go build ./...` clean, `go vet ./...` clean, `go test ./internal/agent/pi/ -run TestRebootNotice -count=1` → 2 passed, 0 failed; `go test ./...` → 13 packages ok, 0 FAIL lines; commit 0fae82f. Live at the next process of the bridge (row 3.2 is the reading that measures it).

